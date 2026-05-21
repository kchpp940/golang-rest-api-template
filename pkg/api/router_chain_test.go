package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang-rest-api-template/pkg/cache"
	"golang-rest-api-template/pkg/middleware"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"golang.org/x/time/rate"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}
	return db
}

func setupMockCache(t *testing.T) *cache.MockCache {
	t.Helper()
	ctrl := gomock.NewController(t)
	mockCache := cache.NewMockCache(ctrl)

	mockCache.EXPECT().Get(gomock.Any(), gomock.Any()).Return(redis.NewStringResult("", nil)).AnyTimes()
	mockCache.EXPECT().Set(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(redis.NewStatusResult("", nil)).AnyTimes()
	mockCache.EXPECT().Incr(gomock.Any(), gomock.Any()).Return(redis.NewIntResult(1, nil)).AnyTimes()
	mockCache.EXPECT().Del(gomock.Any(), gomock.Any()).Return(redis.NewIntResult(0, nil)).AnyTimes()

	return mockCache
}

func newTestChain() middleware.ChainConfig {
	return middleware.NewChainBuilder().
		WithRequestTimeout(5 * time.Second).
		WithMaxRequestBody(1024).
		WithRateLimit(rate.Limit(100), 100).
		WithRequestID().
		WithCORS().
		WithAPIKeyAuth().
		WithJWTAuth().
		WithoutLogger().
		WithoutSecurity().
		WithoutXSS().
		Build()
}

func TestNewRouter_MaxRequestBodyControl(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)
	mockCache := setupMockCache(t)

	t.Run("small body allowed when limit is large", func(t *testing.T) {
		chain := middleware.NewChainBuilder().
			WithMaxRequestBody(1024 * 1024).
			WithoutLogger().
			WithoutSecurity().
			WithoutXSS().
			WithoutAPIKeyAuth().
			Build()

		r := NewRouter(chain, db, mockCache)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/books", strings.NewReader(`{"title":"test","author":"test"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)
		assert.NotEqual(t, http.StatusRequestEntityTooLarge, w.Code)
	})

	t.Run("large body rejected when limit is small", func(t *testing.T) {
		chain := middleware.NewChainBuilder().
			WithMaxRequestBody(10).
			WithoutLogger().
			WithoutSecurity().
			WithoutXSS().
			WithoutAPIKeyAuth().
			Build()

		r := NewRouter(chain, db, mockCache)
		largeBody := strings.Repeat("a", 100)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/books", strings.NewReader(largeBody))
		req.Header.Set("Content-Type", "application/json")
		req.ContentLength = 100
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusRequestEntityTooLarge, w.Code)
	})

	t.Run("body limit disabled when config sets 0", func(t *testing.T) {
		chain := middleware.NewChainBuilder().
			WithoutMaxRequestBody().
			WithoutLogger().
			WithoutSecurity().
			WithoutXSS().
			WithoutAPIKeyAuth().
			Build()

		r := NewRouter(chain, db, mockCache)
		largeBody := strings.Repeat("a", 10000)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/books", strings.NewReader(largeBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)
		assert.NotEqual(t, http.StatusRequestEntityTooLarge, w.Code)
	})
}

func TestNewRouter_RequestTimeoutControl(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)
	mockCache := setupMockCache(t)

	t.Run("timeout deadline is set in request context", func(t *testing.T) {
		chain := middleware.NewChainBuilder().
			WithRequestTimeout(5 * time.Second).
			WithoutLogger().
			WithoutSecurity().
			WithoutXSS().
			WithoutAPIKeyAuth().
			Build()

		var deadline time.Time
		var hasDeadline bool

		r := gin.New()
		r.Use(middleware.RequestContextTimeout(chain.RequestTimeout.Duration))
		r.GET("/test", func(c *gin.Context) {
			deadline, hasDeadline = c.Request.Context().Deadline()
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.True(t, hasDeadline)
		assert.WithinDuration(t, time.Now().Add(5*time.Second), deadline, 100*time.Millisecond)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("no deadline when timeout is zero", func(t *testing.T) {
		chain := middleware.NewChainBuilder().
			WithRequestTimeout(0).
			WithoutLogger().
			WithoutSecurity().
			WithoutXSS().
			WithoutAPIKeyAuth().
			Build()

		var hasDeadline bool

		r := gin.New()
		r.Use(middleware.RequestContextTimeout(chain.RequestTimeout.Duration))
		r.GET("/test", func(c *gin.Context) {
			_, hasDeadline = c.Request.Context().Deadline()
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.False(t, hasDeadline)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("v1 routes have timeout applied", func(t *testing.T) {
		chain := middleware.NewChainBuilder().
			WithRequestTimeout(3 * time.Second).
			WithoutLogger().
			WithoutSecurity().
			WithoutXSS().
			WithoutAPIKeyAuth().
			Build()

		r := NewRouter(chain, db, mockCache)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/", nil)
		w := httptest.NewRecorder()

		r.ServeHTTP(w, req)
		body, _ := io.ReadAll(w.Result().Body)
		t.Logf("Status: %d, Body: %s", w.Code, string(body))
		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestNewRouter_AuthenticationChainControl(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)
	mockCache := setupMockCache(t)

	t.Run("API Key required when enabled", func(t *testing.T) {
		chain := middleware.NewChainBuilder().
			WithAPIKeyAuth().
			WithoutJWTAuth().
			WithoutLogger().
			WithoutSecurity().
			WithoutXSS().
			Build()

		r := NewRouter(chain, db, mockCache)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/books", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)

		reqWithKey := httptest.NewRequest(http.MethodGet, "/api/v1/books", nil)
		reqWithKey.Header.Set("X-API-Key", testAPISecretKey)
		w2 := httptest.NewRecorder()
		r.ServeHTTP(w2, reqWithKey)
		assert.NotEqual(t, http.StatusUnauthorized, w2.Code)
	})

	t.Run("API Key not required when disabled", func(t *testing.T) {
		chain := middleware.NewChainBuilder().
			WithoutAPIKeyAuth().
			WithoutJWTAuth().
			WithoutLogger().
			WithoutSecurity().
			WithoutXSS().
			Build()

		r := NewRouter(chain, db, mockCache)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/books", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.NotEqual(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("JWT required for write operations when enabled", func(t *testing.T) {
		chain := newTestChain()
		r := NewRouter(chain, db, mockCache)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/books", strings.NewReader(`{"title":"test","author":"test"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-API-Key", testAPISecretKey)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestNewRouter_RequestIDControl(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)
	mockCache := setupMockCache(t)

	t.Run("Request ID header present when enabled", func(t *testing.T) {
		chain := middleware.NewChainBuilder().
			WithRequestID().
			WithoutLogger().
			WithoutSecurity().
			WithoutXSS().
			WithoutAPIKeyAuth().
			Build()

		r := NewRouter(chain, db, mockCache)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.NotEmpty(t, w.Header().Get("X-Request-Id"))
	})
}

func TestNewRouter_ConfigurationIsPure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB(t)
	mockCache := setupMockCache(t)

	t.Setenv("REQUEST_MAX_BODY_BYTES", "999999")
	t.Setenv("REQUEST_CONTEXT_TIMEOUT", "99h")

	chain := middleware.NewChainBuilder().
		WithMaxRequestBody(100).
		WithRequestTimeout(100 * time.Millisecond).
		WithoutLogger().
		WithoutSecurity().
		WithoutXSS().
		WithoutAPIKeyAuth().
		Build()

	assert.Equal(t, int64(100), chain.MaxRequestBody.MaxBytes)
	assert.Equal(t, 100*time.Millisecond, chain.RequestTimeout.Duration)

	r := NewRouter(chain, db, mockCache)
	assert.NotNil(t, r)
}
