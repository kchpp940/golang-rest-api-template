package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang-rest-api-template/pkg/cache"
	"golang-rest-api-template/pkg/models"
	"golang-rest-api-template/pkg/repository"

	"golang.org/x/sync/singleflight"
)

// BooksListCacheGenKey is the Redis key for the books list cache generation counter.
const BooksListCacheGenKey = "v1:books:list_cache_gen"

// Sentinel errors for ListBooks singleflight and callers (e.g. HTTP handlers).
var (
	ErrListBooksDB        = errors.New("service: list books database")
	ErrListBooksMarshal   = errors.New("service: list books marshal")
	ErrListBooksRedis     = errors.New("service: list books redis set")
	ErrListBooksUnmarshal = errors.New("service: list books cache unmarshal")
	ErrBookForbidden      = errors.New("service: book forbidden")
	ErrInvalidTimeRange   = errors.New("service: created_after must not be later than created_before")
)

// ListBooksQuery represents the raw query parameters from the API layer before
// normalization. Handlers populate this from HTTP query params without
// importing repository types, keeping API and persistence layers decoupled.
type ListBooksQuery struct {
	Author        string
	TitleKeyword  string
	CreatedAfter  string
	CreatedBefore string
}

// NormalizeListBooksQuery validates and normalizes a ListBooksQuery into a
// repository.BookQueryFilter. It trims whitespace, parses time strings, and
// validates time range ordering. Empty/whitespace-only fields are treated as
// unset.
func NormalizeListBooksQuery(q ListBooksQuery) (repository.BookQueryFilter, error) {
	var filter repository.BookQueryFilter

	if author := strings.TrimSpace(q.Author); author != "" {
		filter.Author = &author
	}
	if title := strings.TrimSpace(q.TitleKeyword); title != "" {
		normalized := strings.ToLower(title)
		filter.TitleKeyword = &normalized
	}
	if afterStr := strings.TrimSpace(q.CreatedAfter); afterStr != "" {
		t, err := time.Parse(time.RFC3339, afterStr)
		if err != nil {
			return filter, fmt.Errorf("invalid created_after format: %w", err)
		}
		filter.CreatedAfter = &t
	}
	if beforeStr := strings.TrimSpace(q.CreatedBefore); beforeStr != "" {
		t, err := time.Parse(time.RFC3339, beforeStr)
		if err != nil {
			return filter, fmt.Errorf("invalid created_before format: %w", err)
		}
		filter.CreatedBefore = &t
	}
	if filter.CreatedAfter != nil && filter.CreatedBefore != nil && filter.CreatedAfter.After(*filter.CreatedBefore) {
		return filter, ErrInvalidTimeRange
	}
	return filter, nil
}

// BooksListDataCacheKey is the Redis key for a cached books list page (tests and docs).
// It encodes filter conditions into a stable hash so different query combinations
// produce distinct cache keys without leaking raw user input into key names.
func BooksListDataCacheKey(gen int64, offset, limit int, filter repository.BookQueryFilter) string {
	base := fmt.Sprintf("books_g%d_offset_%d_limit_%d", gen, offset, limit)
	if filter.IsEmpty() {
		return base
	}
	h := sha256.New()
	if filter.Author != nil {
		fmt.Fprintf(h, "a:%s|", *filter.Author)
	}
	if filter.TitleKeyword != nil {
		fmt.Fprintf(h, "t:%s|", *filter.TitleKeyword)
	}
	if filter.CreatedAfter != nil {
		fmt.Fprintf(h, "ca:%d|", filter.CreatedAfter.Unix())
	}
	if filter.CreatedBefore != nil {
		fmt.Fprintf(h, "cb:%d|", filter.CreatedBefore.Unix())
	}
	sum := hex.EncodeToString(h.Sum(nil))[:16]
	return fmt.Sprintf("%s_%s", base, sum)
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

// bumpListCacheGeneration invalidates cached list pages by incrementing a global
// generation counter (BooksListCacheGenKey). Cached keys embed the generation, so
// readers miss without scanning or KEYS on Redis (#123).
func (s *BookService) bumpListCacheGeneration(ctx context.Context) {
	if s == nil || s.redis == nil {
		return
	}
	_, _ = s.redis.Incr(ctx, BooksListCacheGenKey).Result()
}

// ListBooks returns books for offset/limit using Redis list cache and singleflight on miss.
// The query is first normalized and validated, then filter conditions are encoded
// into the cache key so different queries get independent entries.
func (s *BookService) ListBooks(ctx context.Context, offset, limit int, q ListBooksQuery) ([]models.Book, error) {
	filter, err := NormalizeListBooksQuery(q)
	if err != nil {
		return nil, err
	}

	if s.redis == nil {
		return s.store.List(offset, limit, filter)
	}

	gen := s.cacheGeneration(ctx)
	cacheKey := BooksListDataCacheKey(gen, offset, limit, filter)

	cachedBooks, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var books []models.Book
		if err := json.Unmarshal([]byte(cachedBooks), &books); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrListBooksUnmarshal, err)
		}
		return books, nil
	}

	out, err, _ := s.listSF.Do(cacheKey, func() (interface{}, error) {
		loaded, err := s.store.List(offset, limit, filter)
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

// CreateBook persists a new book owned by ownerID and bumps the list cache generation.
func (s *BookService) CreateBook(ctx context.Context, ownerID uint, title, author string) (*models.Book, error) {
	book := &models.Book{OwnerID: ownerID, Title: title, Author: author}
	if err := s.store.Create(book); err != nil {
		return nil, err
	}
	s.bumpListCacheGeneration(ctx)
	return book, nil
}

// GetBook returns a book by id or gorm.ErrRecordNotFound-compatible error from the store.
func (s *BookService) GetBook(_ context.Context, id uint) (*models.Book, error) {
	return s.store.FirstByID(id)
}

// ReplaceBook replaces title and author when actorID owns the book (PUT semantics).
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
	s.bumpListCacheGeneration(ctx)
	return book, nil
}

// PatchBook applies a partial update for any non-nil title/author pointers (PATCH semantics).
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
	s.bumpListCacheGeneration(ctx)
	return book, nil
}

// DeleteBook removes a book when actorID owns it, then bumps list cache generation.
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
	s.bumpListCacheGeneration(ctx)
	return nil
}
