package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"golang-rest-api-template/pkg/cache"
	"golang-rest-api-template/pkg/models"
	"golang-rest-api-template/pkg/repository"

	"golang.org/x/sync/singleflight"
)

// BooksListCacheGenKey is the Redis key for the books list cache generation counter.
const BooksListCacheGenKey = "v1:books:list_cache_gen"

// BooksListCacheStalePrefix is the Redis key prefix for marking a generation as stale
// when cache invalidation fails. Keys are of the form "v1:books:list_cache_stale:{gen}".
const BooksListCacheStalePrefix = "v1:books:list_cache_stale:"

// Sentinel errors for ListBooks singleflight and callers (e.g. HTTP handlers).
var (
	ErrListBooksDB        = errors.New("service: list books database")
	ErrListBooksMarshal   = errors.New("service: list books marshal")
	ErrListBooksRedis     = errors.New("service: list books redis set")
	ErrListBooksUnmarshal = errors.New("service: list books cache unmarshal")
	ErrBookForbidden      = errors.New("service: book forbidden")
)

// BooksListDataCacheKey is the Redis key for a cached books list page (tests and docs).
func BooksListDataCacheKey(gen int64, offset, limit int) string {
	return fmt.Sprintf("books_g%d_offset_%d_limit_%d", gen, offset, limit)
}

// BookService coordinates book reads/writes, list caching, and cache generation bumps.
type BookService struct {
	store  repository.BookPersistence
	redis  cache.Cache
	listSF singleflight.Group
}

// NewBookService constructs a BookService.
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

// bumpListCacheGeneration invalidates all cached list pages by incrementing a
// global generation counter (BooksListCacheGenKey). All cached list keys embed
// the generation, so bumping it causes every offset/limit page to miss on the
// next read without requiring Redis KEYS or SCAN (#123).
func (s *BookService) bumpListCacheGeneration(ctx context.Context) error {
	if s == nil || s.redis == nil {
		return nil
	}
	_, err := s.redis.Incr(ctx, BooksListCacheGenKey).Result()
	if err != nil {
		return fmt.Errorf("bump list cache generation: %w", err)
	}
	return nil
}

// afterBookListChanged is the single entry point for invalidating the list cache
// after any write that changes the list content or ordering.
//
// ALL write operations that modify the list MUST call this after a successful database
// write:
//   - CreateBook (adds a new entry)
//   - ReplaceBook / PatchBook (changes entry fields visible in list)
//   - DeleteBook (removes an entry)
//
// Call ONLY after the database write succeeds; never call on error paths.
//
// If cache invalidation fails, a stale marker is written to prevent new cache entries
// from being written under the now-invalid generation. The write result is never rolled
// back; callers should log the error but still return success to the user.
//
// Future cache invalidation changes (e.g. clearing individual keys) are added here.
func (s *BookService) afterBookListChanged(ctx context.Context) error {
	if err := s.bumpListCacheGeneration(ctx); err != nil {
		gen := s.cacheGeneration(ctx)
		staleKey := BooksListCacheStalePrefix + fmt.Sprintf("%d", gen)
		if markErr := s.redis.Set(ctx, staleKey, "1", time.Hour).Err(); markErr != nil {
			log.Printf("WARNING: failed to set stale marker after cache invalidation failure: %v (original err: %v)", markErr, err)
		}
		return fmt.Errorf("afterBookListChanged: %w", err)
	}
	return nil
}

// ListBooks returns books for offset/limit using Redis list cache and singleflight on miss.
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

		staleKey := BooksListCacheStalePrefix + fmt.Sprintf("%d", gen)
		staleVal, staleErr := s.redis.Get(ctx, staleKey).Result()
		if staleErr == nil && staleVal == "1" {
			log.Printf("WARNING: skipping cache write for stale generation %d (cache invalidation failed earlier)", gen)
			return loaded, nil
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

// CreateBook persists a new book owned by ownerID.
// The list cache is invalidated after a successful create so new entries
// become visible on the next list read (see afterBookListChanged).
func (s *BookService) CreateBook(ctx context.Context, ownerID uint, title, author string) (*models.Book, error) {
	book := &models.Book{OwnerID: ownerID, Title: title, Author: author}
	if err := s.store.Create(book); err != nil {
		return nil, err
	}
	if err := s.afterBookListChanged(ctx); err != nil {
		log.Printf("WARNING: cache invalidation failed after CreateBook (book_id=%d): %v", book.ID, err)
	}
	return book, nil
}

// GetBook returns a book by id or gorm.ErrRecordNotFound-compatible error from the store.
func (s *BookService) GetBook(_ context.Context, id uint) (*models.Book, error) {
	return s.store.FirstByID(id)
}

// ReplaceBook replaces title and author when actorID owns the book (PUT semantics).
// The list cache is invalidated after a successful update so the changed
// fields are reflected in subsequent list reads (see afterBookListChanged).
func (s *BookService) ReplaceBook(ctx context.Context, actorID, id uint, title, author string) (*models.Book, error) {
	b, err := s.store.FirstByID(id)
	if err != nil {
		return nil, err
	}
	if b.OwnerID != actorID {
		return nil, ErrBookForbidden
	}
	book, err := s.store.UpdateFields(id, title, author)
	if err != nil {
		return nil, err
	}
	if err := s.afterBookListChanged(ctx); err != nil {
		log.Printf("WARNING: cache invalidation failed after ReplaceBook (book_id=%d): %v", id, err)
	}
	return book, nil
}

// PatchBook applies a partial update for any non-nil title/author pointers (PATCH semantics).
// The list cache is invalidated after a successful update so the changed
// fields are reflected in subsequent list reads (see afterBookListChanged).
func (s *BookService) PatchBook(ctx context.Context, actorID, id uint, title, author *string) (*models.Book, error) {
	b, err := s.store.FirstByID(id)
	if err != nil {
		return nil, err
	}
	if b.OwnerID != actorID {
		return nil, ErrBookForbidden
	}
	book, err := s.store.PatchFields(id, title, author)
	if err != nil {
		return nil, err
	}
	if err := s.afterBookListChanged(ctx); err != nil {
		log.Printf("WARNING: cache invalidation failed after PatchBook (book_id=%d): %v", id, err)
	}
	return book, nil
}

// DeleteBook removes a book when actorID owns it.
// The list cache is invalidated after a successful delete so the removed
// entry no longer appears in list reads (see afterBookListChanged).
func (s *BookService) DeleteBook(ctx context.Context, actorID, id uint) error {
	b, err := s.store.FirstByID(id)
	if err != nil {
		return err
	}
	if b.OwnerID != actorID {
		return ErrBookForbidden
	}
	if err := s.store.DeleteByID(id); err != nil {
		return err
	}
	if err := s.afterBookListChanged(ctx); err != nil {
		log.Printf("WARNING: cache invalidation failed after DeleteBook (book_id=%d): %v", id, err)
	}
	return nil
}
