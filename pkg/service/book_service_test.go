package service

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang-rest-api-template/pkg/cache"
	"golang-rest-api-template/pkg/models"
	"golang-rest-api-template/pkg/repository"

	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type fakeBookStore struct {
	listFn   func(offset, limit int, filter repository.BookQueryFilter) ([]models.Book, error)
	createFn func(book *models.Book) error
	firstFn  func(id uint) (*models.Book, error)
	updateFn func(id uint, title, author string) (*models.Book, error)
	patchFn  func(id uint, title, author *string) (*models.Book, error)
	deleteFn func(id uint) error
}

func (f *fakeBookStore) List(offset, limit int, filter repository.BookQueryFilter) ([]models.Book, error) {
	if f.listFn != nil {
		return f.listFn(offset, limit, filter)
	}
	return nil, nil
}

func (f *fakeBookStore) Create(book *models.Book) error {
	if f.createFn != nil {
		return f.createFn(book)
	}
	return nil
}

func (f *fakeBookStore) FirstByID(id uint) (*models.Book, error) {
	if f.firstFn != nil {
		return f.firstFn(id)
	}
	return nil, nil
}

func (f *fakeBookStore) UpdateFields(id uint, title, author string) (*models.Book, error) {
	if f.updateFn != nil {
		return f.updateFn(id, title, author)
	}
	return nil, nil
}

func (f *fakeBookStore) PatchFields(id uint, title, author *string) (*models.Book, error) {
	if f.patchFn != nil {
		return f.patchFn(id, title, author)
	}
	return nil, nil
}

func (f *fakeBookStore) DeleteByID(id uint) error {
	if f.deleteFn != nil {
		return f.deleteFn(id)
	}
	return nil
}

func TestBooksListDataCacheKey(t *testing.T) {
	assert.Equal(t, "books_g2_offset_5_limit_10", BooksListDataCacheKey(2, 5, 10, repository.BookQueryFilter{}))
}

func TestNormalizeListBooksQueryEmpty(t *testing.T) {
	filter, err := NormalizeListBooksQuery(ListBooksQuery{})
	assert.NoError(t, err)
	assert.True(t, filter.IsEmpty())
}

func TestNormalizeListBooksQueryTrimsWhitespace(t *testing.T) {
	filter, err := NormalizeListBooksQuery(ListBooksQuery{
		Author:       "  Orwell  ",
		TitleKeyword: "  Go  ",
	})
	assert.NoError(t, err)
	assert.Equal(t, "Orwell", *filter.Author)
	assert.Equal(t, "go", *filter.TitleKeyword)
}

func TestNormalizeListBooksQueryEmptyStringsIgnored(t *testing.T) {
	filter, err := NormalizeListBooksQuery(ListBooksQuery{
		Author:       "",
		TitleKeyword: "   ",
	})
	assert.NoError(t, err)
	assert.True(t, filter.IsEmpty())
}

func TestNormalizeListBooksQueryInvalidCreatedAfter(t *testing.T) {
	_, err := NormalizeListBooksQuery(ListBooksQuery{CreatedAfter: "not-a-date"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "created_after format")
}

func TestNormalizeListBooksQueryInvalidCreatedBefore(t *testing.T) {
	_, err := NormalizeListBooksQuery(ListBooksQuery{CreatedBefore: "not-a-date"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "created_before format")
}

func TestNormalizeListBooksQueryInvalidTimeRange(t *testing.T) {
	_, err := NormalizeListBooksQuery(ListBooksQuery{
		CreatedAfter:  "2024-12-31T23:59:59Z",
		CreatedBefore: "2024-01-01T00:00:00Z",
	})
	assert.ErrorIs(t, err, ErrInvalidTimeRange)
}

func TestNormalizeListBooksQueryValidTimeRange(t *testing.T) {
	filter, err := NormalizeListBooksQuery(ListBooksQuery{
		CreatedAfter:  "2024-01-01T00:00:00Z",
		CreatedBefore: "2024-12-31T23:59:59Z",
	})
	assert.NoError(t, err)
	assert.NotNil(t, filter.CreatedAfter)
	assert.NotNil(t, filter.CreatedBefore)
}

func TestNormalizeListBooksQueryTitleCaseInsensitive(t *testing.T) {
	filter1, err := NormalizeListBooksQuery(ListBooksQuery{TitleKeyword: "Go"})
	assert.NoError(t, err)
	filter2, err := NormalizeListBooksQuery(ListBooksQuery{TitleKeyword: "go"})
	assert.NoError(t, err)
	filter3, err := NormalizeListBooksQuery(ListBooksQuery{TitleKeyword: "GO"})
	assert.NoError(t, err)
	assert.Equal(t, *filter1.TitleKeyword, *filter2.TitleKeyword)
	assert.Equal(t, *filter2.TitleKeyword, *filter3.TitleKeyword)
	assert.Equal(t, "go", *filter1.TitleKeyword)
}

func TestCacheKeySameForEquivalentQueries(t *testing.T) {
	filter1, err := NormalizeListBooksQuery(ListBooksQuery{
		TitleKeyword: "Go",
		CreatedAfter: "2024-01-01T00:00:00Z",
	})
	assert.NoError(t, err)
	filter2, err := NormalizeListBooksQuery(ListBooksQuery{
		TitleKeyword: "  GO  ",
		CreatedAfter: "2024-01-01T08:00:00+08:00",
	})
	assert.NoError(t, err)
	key1 := BooksListDataCacheKey(0, 0, 10, filter1)
	key2 := BooksListDataCacheKey(0, 0, 10, filter2)
	assert.Equal(t, key1, key2, "semantically equivalent queries should produce the same cache key")
}

func TestListBooksNilRedisUsesStore(t *testing.T) {
	want := []models.Book{{ID: 1, Title: "a", Author: "b"}}
	store := &fakeBookStore{
		listFn: func(offset, limit int, filter repository.BookQueryFilter) ([]models.Book, error) {
			assert.Equal(t, 3, offset)
			assert.Equal(t, 7, limit)
			assert.True(t, filter.IsEmpty())
			return want, nil
		},
	}
	svc := NewBookService(store, nil)
	got, err := svc.ListBooks(context.Background(), 3, 7, ListBooksQuery{})
	assert.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestListBooksCacheHit(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockRedis := cache.NewMockCache(ctrl)

	want := []models.Book{{ID: 9, Title: "cached", Author: "x"}}
	payload, err := json.Marshal(want)
	assert.NoError(t, err)
	emptyFilter := repository.BookQueryFilter{}
	dataKey := BooksListDataCacheKey(0, 0, 10, emptyFilter)

	gomock.InOrder(
		mockRedis.EXPECT().Get(gomock.Any(), BooksListCacheGenKey).Return(redis.NewStringResult("", redis.Nil)),
		mockRedis.EXPECT().Get(gomock.Any(), dataKey).Return(redis.NewStringResult(string(payload), nil)),
	)

	store := &fakeBookStore{
		listFn: func(offset, limit int, filter repository.BookQueryFilter) ([]models.Book, error) {
			t.Fatal("store.List should not run on cache hit")
			return nil, nil
		},
	}
	svc := NewBookService(store, mockRedis)
	got, err := svc.ListBooks(context.Background(), 0, 10, ListBooksQuery{})
	assert.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestListBooksCacheUnmarshalError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockRedis := cache.NewMockCache(ctrl)
	emptyFilter := repository.BookQueryFilter{}
	dataKey := BooksListDataCacheKey(0, 1, 5, emptyFilter)

	gomock.InOrder(
		mockRedis.EXPECT().Get(gomock.Any(), BooksListCacheGenKey).Return(redis.NewStringResult("0", nil)),
		mockRedis.EXPECT().Get(gomock.Any(), dataKey).Return(redis.NewStringResult("not-json", nil)),
	)

	svc := NewBookService(&fakeBookStore{}, mockRedis)
	_, err := svc.ListBooks(context.Background(), 1, 5, ListBooksQuery{})
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrListBooksUnmarshal)
}

func TestListBooksStoreError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockRedis := cache.NewMockCache(ctrl)
	emptyFilter := repository.BookQueryFilter{}
	dataKey := BooksListDataCacheKey(0, 0, 10, emptyFilter)
	dbErr := errors.New("db down")

	gomock.InOrder(
		mockRedis.EXPECT().Get(gomock.Any(), BooksListCacheGenKey).Return(redis.NewStringResult("", redis.Nil)),
		mockRedis.EXPECT().Get(gomock.Any(), dataKey).Return(redis.NewStringResult("", redis.Nil)),
	)

	store := &fakeBookStore{
		listFn: func(offset, limit int, filter repository.BookQueryFilter) ([]models.Book, error) {
			return nil, dbErr
		},
	}
	svc := NewBookService(store, mockRedis)
	_, err := svc.ListBooks(context.Background(), 0, 10, ListBooksQuery{})
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrListBooksDB)
}

func TestListBooksSingleflightCoalescesConcurrentMiss(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockRedis := cache.NewMockCache(ctrl)

	emptyFilter := repository.BookQueryFilter{}
	var listCalls atomic.Int32
	store := &fakeBookStore{
		listFn: func(offset, limit int, filter repository.BookQueryFilter) ([]models.Book, error) {
			listCalls.Add(1)
			time.Sleep(25 * time.Millisecond)
			return []models.Book{{ID: 1, Title: "t", Author: "a"}}, nil
		},
	}

	dataKey := BooksListDataCacheKey(0, 0, 10, emptyFilter)
	var mu sync.Mutex
	cached := ""

	mockRedis.EXPECT().Get(gomock.Any(), BooksListCacheGenKey).Return(redis.NewStringResult("", redis.Nil)).AnyTimes()
	mockRedis.EXPECT().Get(gomock.Any(), dataKey).DoAndReturn(func(_ context.Context, key string) *redis.StringCmd {
		if key != dataKey {
			return redis.NewStringResult("", errors.New("unexpected key"))
		}
		mu.Lock()
		s := cached
		mu.Unlock()
		if s == "" {
			return redis.NewStringResult("", redis.Nil)
		}
		return redis.NewStringResult(s, nil)
	}).MinTimes(40)
	mockRedis.EXPECT().Set(gomock.Any(), dataKey, gomock.Any(), time.Minute).DoAndReturn(func(_ context.Context, _ string, v interface{}, _ time.Duration) *redis.StatusCmd {
		var b []byte
		switch x := v.(type) {
		case []byte:
			b = x
		case string:
			b = []byte(x)
		default:
			var err error
			b, err = json.Marshal(x)
			if err != nil {
				return redis.NewStatusResult("", err)
			}
		}
		mu.Lock()
		cached = string(b)
		mu.Unlock()
		return redis.NewStatusResult("OK", nil)
	}).Times(1)

	svc := NewBookService(store, mockRedis)
	const n = 40
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			_, _ = svc.ListBooks(context.Background(), 0, 10, ListBooksQuery{})
		}()
	}
	wg.Wait()

	assert.Equal(t, int32(1), listCalls.Load(), "store.List must run once for coalesced cache misses (#124)")
}

func TestListBooksRedisSetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockRedis := cache.NewMockCache(ctrl)
	emptyFilter := repository.BookQueryFilter{}
	dataKey := BooksListDataCacheKey(0, 0, 10, emptyFilter)
	want := []models.Book{{Title: "t", Author: "a"}}

	gomock.InOrder(
		mockRedis.EXPECT().Get(gomock.Any(), BooksListCacheGenKey).Return(redis.NewStringResult("", redis.Nil)),
		mockRedis.EXPECT().Get(gomock.Any(), dataKey).Return(redis.NewStringResult("", redis.Nil)),
	)
	mockRedis.EXPECT().Set(gomock.Any(), dataKey, gomock.Any(), time.Minute).Return(redis.NewStatusResult("", errors.New("set failed")))

	store := &fakeBookStore{
		listFn: func(offset, limit int, filter repository.BookQueryFilter) ([]models.Book, error) {
			return want, nil
		},
	}
	svc := NewBookService(store, mockRedis)
	_, err := svc.ListBooks(context.Background(), 0, 10, ListBooksQuery{})
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrListBooksRedis)
}

func TestCreateBookBumpsGenerationWhenRedis(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockRedis := cache.NewMockCache(ctrl)
	mockRedis.EXPECT().Incr(gomock.Any(), BooksListCacheGenKey).Return(redis.NewIntResult(1, nil)).Times(1)

	store := &fakeBookStore{
		createFn: func(book *models.Book) error {
			book.ID = 42
			return nil
		},
	}
	svc := NewBookService(store, mockRedis)
	book, err := svc.CreateBook(context.Background(), 1, "t", "a")
	assert.NoError(t, err)
	assert.NotNil(t, book)
	assert.Equal(t, uint(42), book.ID)
	assert.Equal(t, uint(1), book.OwnerID)
}

func TestCreateBookNoIncrWhenNilRedis(t *testing.T) {
	store := &fakeBookStore{
		createFn: func(book *models.Book) error {
			return nil
		},
	}
	svc := NewBookService(store, nil)
	_, err := svc.CreateBook(context.Background(), 1, "t", "a")
	assert.NoError(t, err)
}

func TestGetBookDelegates(t *testing.T) {
	want := &models.Book{ID: 3, Title: "x", Author: "y"}
	store := &fakeBookStore{
		firstFn: func(id uint) (*models.Book, error) {
			assert.Equal(t, uint(3), id)
			return want, nil
		},
	}
	svc := NewBookService(store, nil)
	got, err := svc.GetBook(context.Background(), 3)
	assert.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestReplaceBookBumpsGeneration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockRedis := cache.NewMockCache(ctrl)
	mockRedis.EXPECT().Incr(gomock.Any(), BooksListCacheGenKey).Return(redis.NewIntResult(2, nil)).Times(1)

	updated := &models.Book{ID: 1, OwnerID: 5, Title: "n", Author: "m"}
	store := &fakeBookStore{
		firstFn: func(id uint) (*models.Book, error) {
			return &models.Book{ID: 1, OwnerID: 5, Title: "o", Author: "o"}, nil
		},
		updateFn: func(id uint, title, author string) (*models.Book, error) {
			assert.Equal(t, uint(1), id)
			assert.Equal(t, "n", title)
			assert.Equal(t, "m", author)
			return updated, nil
		},
	}
	svc := NewBookService(store, mockRedis)
	got, err := svc.ReplaceBook(context.Background(), 5, 1, "n", "m")
	assert.NoError(t, err)
	assert.Equal(t, updated, got)
}

func TestPatchBookBumpsGenerationTitleOnly(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockRedis := cache.NewMockCache(ctrl)
	mockRedis.EXPECT().Incr(gomock.Any(), BooksListCacheGenKey).Return(redis.NewIntResult(3, nil)).Times(1)

	newTitle := "patched"
	out := &models.Book{ID: 2, OwnerID: 7, Title: newTitle, Author: "kept"}
	store := &fakeBookStore{
		firstFn: func(id uint) (*models.Book, error) {
			return &models.Book{ID: 2, OwnerID: 7, Title: "old", Author: "kept"}, nil
		},
		patchFn: func(id uint, title, author *string) (*models.Book, error) {
			assert.Equal(t, uint(2), id)
			assert.NotNil(t, title)
			assert.Nil(t, author)
			assert.Equal(t, newTitle, *title)
			return out, nil
		},
	}
	svc := NewBookService(store, mockRedis)
	got, err := svc.PatchBook(context.Background(), 7, 2, &newTitle, nil)
	assert.NoError(t, err)
	assert.Equal(t, out, got)
}

func TestDeleteBookBumpsGeneration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockRedis := cache.NewMockCache(ctrl)
	mockRedis.EXPECT().Incr(gomock.Any(), BooksListCacheGenKey).Return(redis.NewIntResult(1, nil)).Times(1)

	store := &fakeBookStore{
		firstFn: func(id uint) (*models.Book, error) {
			return &models.Book{ID: 9, OwnerID: 3}, nil
		},
		deleteFn: func(id uint) error {
			assert.Equal(t, uint(9), id)
			return nil
		},
	}
	svc := NewBookService(store, mockRedis)
	assert.NoError(t, svc.DeleteBook(context.Background(), 3, 9))
}

func TestReplaceBookWrongOwner(t *testing.T) {
	store := &fakeBookStore{
		firstFn: func(id uint) (*models.Book, error) {
			return &models.Book{ID: 1, OwnerID: 1}, nil
		},
	}
	svc := NewBookService(store, nil)
	_, err := svc.ReplaceBook(context.Background(), 2, 1, "x", "y")
	assert.ErrorIs(t, err, ErrBookForbidden)
}

func TestPatchBookWrongOwner(t *testing.T) {
	x := "t"
	store := &fakeBookStore{
		firstFn: func(id uint) (*models.Book, error) {
			return &models.Book{ID: 1, OwnerID: 1}, nil
		},
	}
	svc := NewBookService(store, nil)
	_, err := svc.PatchBook(context.Background(), 2, 1, &x, nil)
	assert.ErrorIs(t, err, ErrBookForbidden)
}

func TestDeleteBookWrongOwner(t *testing.T) {
	store := &fakeBookStore{
		firstFn: func(id uint) (*models.Book, error) {
			return &models.Book{ID: 1, OwnerID: 1}, nil
		},
	}
	svc := NewBookService(store, nil)
	assert.ErrorIs(t, svc.DeleteBook(context.Background(), 9, 1), ErrBookForbidden)
}
