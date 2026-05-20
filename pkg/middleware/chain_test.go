package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"golang-rest-api-template/pkg/config"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func newTestChain(t *testing.T) *Chain {
	t.Helper()
	return NewChain(NewChainConfig(
		zap.NewNop(),
		nil,
		config.ServerConfig{
			MaxBodyBytes:          1024 * 1024,
			RequestContextTimeout: 60 * time.Second,
		},
	))
}

func TestChainGlobalMiddlewareCount(t *testing.T) {
	gin.SetMode(gin.TestMode)
	chain := newTestChain(t)

	mw := chain.Global()
	assert.Equal(t, 5, len(mw), "test mode: MaxBody + RequestID + Logger + Cors + RateLimiter = 5")
}

func TestChainGlobalMiddlewareCountRelease(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	t.Cleanup(func() { gin.SetMode(gin.TestMode) })

	chain := newTestChain(t)
	mw := chain.Global()
	assert.Equal(t, 7, len(mw), "release mode: 5 + Security + Xss = 7")
}

func TestChainV1GroupMiddlewareCount(t *testing.T) {
	chain := newTestChain(t)
	mw := chain.V1Group()
	assert.Equal(t, 1, len(mw), "v1 group: RequestContextTimeout only")
}

func TestChainAPIKeyMiddlewareNotNull(t *testing.T) {
	chain := newTestChain(t)
	assert.NotNil(t, chain.APIKey())
}

func TestChainJWTAuthMiddlewareNotNull(t *testing.T) {
	chain := newTestChain(t)
	assert.NotNil(t, chain.JWTAuth())
}

func TestChainApplyGlobalExecutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	chain := newTestChain(t)

	r := gin.New()
	chain.ApplyGlobal(r)
	r.GET("/ok", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	r.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNoContent, rec.Code)
}

func TestChainApplyV1GroupExecutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	chain := newTestChain(t)

	r := gin.New()
	v1 := r.Group("/api/v1")
	chain.ApplyV1Group(v1)
	v1.GET("/ok", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ok", nil)
	r.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNoContent, rec.Code)
}

func TestChainGlobalPreservesRequestIDBeforeLogger(t *testing.T) {
	gin.SetMode(gin.TestMode)
	chain := newTestChain(t)

	r := gin.New()
	chain.ApplyGlobal(r)

	r.GET("/trace", func(c *gin.Context) {
		rid := GetRequestID(c)
		assert.NotEmpty(t, rid, "RequestID must be set when handler runs (Logger expects it)")
		c.String(http.StatusOK, rid)
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/trace", nil)
	r.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.NotEmpty(t, rec.Body.String(), "RequestID header/body should contain a non-empty ID")
}
