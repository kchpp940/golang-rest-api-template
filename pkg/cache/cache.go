package cache

//go:generate go run -mod=mod go.uber.org/mock/mockgen@v0.6.0 -destination=cache_mock.go -package=cache golang-rest-api-template/pkg/cache Cache

import (
	"context"
	"fmt"
	"time"

	"golang-rest-api-template/pkg/config"

	"github.com/go-redis/redis/v8"
)

// Cache abstracts Redis operations used by the app. Book list caching invalidates
// via a monotonic generation counter (see pkg/service BooksListCacheGenKey); it
// must not use Redis KEYS (O(n) on the keyspace). Callers needing pattern deletes
// should use Del with explicit keys or extend this interface with SCAN-based APIs.
type Cache interface {
	Get(ctx context.Context, key string) *redis.StringCmd
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd
	Incr(ctx context.Context, key string) *redis.IntCmd
	Del(context.Context, ...string) *redis.IntCmd
}

// App Redis client must satisfy Cache without requiring Redis KEYS on the keyspace.
var _ Cache = (*redis.Client)(nil)

// NewRedisClient builds a go-redis client from the provided RedisConfig.
func NewRedisClient(cfg *config.RedisConfig) (*redis.Client, error) {
	if cfg == nil {
		return nil, fmt.Errorf("redis: nil config")
	}
	return redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Username:     cfg.Username,
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  cfg.DialTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		TLSConfig:    cfg.TLSConfig,
	}), nil
}
