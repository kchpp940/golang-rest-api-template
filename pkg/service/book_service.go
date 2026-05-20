package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"golang-rest-api-template/pkg/cache"
	"golang-rest-api-template/pkg/models"
	"golang-rest-api-template/pkg/repository"

	"golang.org/x/sync/singleflight"
)

const BooksListCacheGenKey = "v1:books:list_cache_gen"

var (
	ErrListBooksDB        = errors.New("service: list books database")
	ErrListBooksMarshal   = errors.New("service: list books marshal")
	ErrListBooksRedis     = errors.New("service: list books redis set")
	ErrListBooksUnmarshal = errors.New("service: list books cache unmarshal")
	ErrBookForbidden      = errors.New("service: book forbidden")
	ErrBookNotFound       = errors.New("service: book not found")
)

func BooksListDataCacheKey(gen int64, offset, limit int) string {
	return fmt.Sprintf("books_g%d_offset_%d_limit_%d", gen, offset, limit)
}

type BookService struct {
	store  repository.BookPersistence
	redis  cache.Cache
	listSF singleflight.Group
}

func NewBookService(store repository.BookPersistence, redis cache.Cache) *BookService {
	return &BookService{store: store, redis: redis}
}

func (s *BookService) cacheGeneration(ctx context.Context) int64 {
	if s == nil || s.redis == nil {
		return 0
	}
	n, err := s.redis.Get(ctx, BooksListCacheGenKey).Int64()
	if err != nil {
		return 0
	}
	if n < 0 {
		return 0
	}
	return n
}

func (s *BookService) bumpListCacheGeneration(ctx context.Context) error {
	if s == nil || s.redis == nil {
		return nil
	}
	_, err := s.redis.Incr(ctx, BooksListCacheGenKey).Result()
	return err
}

// handleCacheBumpFailure is the single degradation path for cache bump
// failures after a successful database write. It emits a structured log
// record carrying the request context, operation name, book id, and
// the underlying error. The database write has already committed; this
// failure is non-fatal and must not propagate to callers.
func (s *BookService) handleCacheBumpFailure(ctx context.Context, operation string, bookID uint, err error) {
	slog.WarnContext(ctx, "book write: cache bump failed",
		"operation", operation,
		"book_id", bookID,
		"key", BooksListCacheGenKey,
		"error", err,
	)
}

func cleanField(s string) string {
	return strings.TrimSpace(s)
}

func cleanOptionalField(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	return &v
}

// executeWrite is the single entry point for all book write operations.
// It runs validate (ownership/legality checks), then write (repository call),
// then bumps the list cache generation on success. If the cache bump fails,
// handleCacheBumpFailure records it (structured log) but the write result
// is still returned successfully — callers never see cache-level degradation.
func (s *BookService) executeWrite(ctx context.Context, operation string, bookID uint, validate func() error, write func() error) error {
	if err := validate(); err != nil {
		return err
	}
	if err := write(); err != nil {
		return err
	}
	if err := s.bumpListCacheGeneration(ctx); err != nil {
		s.handleCacheBumpFailure(ctx, operation, bookID, err)
	}
	return nil
}

// writeWithExistingBook loads the book by id, verifies actorID is the owner,
// then delegates to executeWrite. Used by ReplaceBook, PatchBook, DeleteBook.
func (s *BookService) writeWithExistingBook(ctx context.Context, operation string, actorID, id uint, write func() error) error {
	return s.executeWrite(ctx, operation, id, func() error {
		b, err := s.store.FirstByID(id)
		if err != nil {
			if repository.IsBookNotFound(err) {
				return fmt.Errorf("%w: %v", ErrBookNotFound, err)
			}
			return err
		}
		if b.OwnerID != actorID {
			return ErrBookForbidden
		}
		return nil
	}, write)
}

func (s *BookService) ListBooks(ctx context.Context, offset, limit int) ([]models.Book, error) {
	if s.redis == nil {
		return s.store.List(offset, limit)
	}

	gen := s.cacheGeneration(ctx)
	cacheKey := BooksListDataCacheKey(gen, offset, limit)

	cachedBooks, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var books []models.Book
		if err := json.Unmarshal([]byte(cachedBooks), &books); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrListBooksUnmarshal, err)
		}
		return books, nil
	}

	out, err, _ := s.listSF.Do(cacheKey, func() (interface{}, error) {
		loaded, err := s.store.List(offset, limit)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrListBooksDB, err)
		}
		serializedBooks, err := json.Marshal(loaded)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrListBooksMarshal, err)
		}
		if err := s.redis.Set(ctx, cacheKey, serializedBooks, time.Minute).Err(); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrListBooksRedis, err)
		}
		return loaded, nil
	})
	if err != nil {
		return nil, err
	}
	return out.([]models.Book), nil
}

func (s *BookService) CreateBook(ctx context.Context, ownerID uint, title, author string) (*models.Book, error) {
	var book *models.Book
	err := s.executeWrite(ctx, "create", 0, func() error {
		if ownerID == 0 {
			return ErrBookForbidden
		}
		return nil
	}, func() error {
		book = &models.Book{OwnerID: ownerID, Title: cleanField(title), Author: cleanField(author)}
		return s.store.Create(book)
	})
	return book, err
}

func (s *BookService) GetBook(_ context.Context, id uint) (*models.Book, error) {
	b, err := s.store.FirstByID(id)
	if err != nil {
		if repository.IsBookNotFound(err) {
			return nil, fmt.Errorf("%w: %v", ErrBookNotFound, err)
		}
		return nil, err
	}
	return b, nil
}

func (s *BookService) ReplaceBook(ctx context.Context, actorID, id uint, title, author string) (*models.Book, error) {
	var book *models.Book
	err := s.writeWithExistingBook(ctx, "replace", actorID, id, func() error {
		var err error
		book, err = s.store.UpdateFields(id, cleanField(title), cleanField(author))
		return err
	})
	return book, err
}

func (s *BookService) PatchBook(ctx context.Context, actorID, id uint, title, author *string) (*models.Book, error) {
	var book *models.Book
	err := s.writeWithExistingBook(ctx, "patch", actorID, id, func() error {
		var err error
		book, err = s.store.PatchFields(id, cleanOptionalField(title), cleanOptionalField(author))
		return err
	})
	return book, err
}

func (s *BookService) DeleteBook(ctx context.Context, actorID, id uint) error {
	return s.writeWithExistingBook(ctx, "delete", actorID, id, func() error {
		return s.store.DeleteByID(id)
	})
}
