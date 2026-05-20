package cache

//go:generate go run -mod=mod go.uber.org/mock/mockgen@v0.6.0 -destination=cache_mock.go -package=cache golang-rest-api-template/pkg/cache Cache

import (
	"context"
	"crypto/tls"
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

// NewRedisClient builds a go-redis client from the supplied RedisConfig.
func NewRedisClient(cfg config.RedisConfig) (*redis.Client, error) {
	opts, err := redisOptionsFromConfig(cfg)
	if err != nil {
		return nil, err
	}
	return redis.NewClient(opts), nil
}

func redisOptionsFromConfig(cfg config.RedisConfig) (*redis.Options, error) {
	opts := &redis.Options{
		Password: cfg.Password,
	}
	if cfg.Username != "" {
		opts.Username = cfg.Username
	}

	if cfg.Addr != "" {
		opts.Addr = cfg.Addr
	} else {
		host := cfg.Host
		if host == "" {
			host = "127.0.0.1"
		}
		port := cfg.Port
		if port == "" {
			port = "6379"
		}
		opts.Addr = host + ":" + port
	}

	if cfg.DB < 0 {
		return nil, fmt.Errorf("REDIS_DB must be >= 0, got %d", cfg.DB)
	}
	opts.DB = cfg.DB

	if cfg.DialTimeout <= 0 {
		cfg.DialTimeout = 5 * time.Second
	}
	if cfg.ReadTimeout <= 0 {
		cfg.ReadTimeout = 3 * time.Second
	}
	if cfg.WriteTimeout <= 0 {
		cfg.WriteTimeout = 3 * time.Second
	}
	opts.DialTimeout = cfg.DialTimeout
	opts.ReadTimeout = cfg.ReadTimeout
	opts.WriteTimeout = cfg.WriteTimeout

	if cfg.TLS {
		tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}
		if cfg.TLSInsecure {
			tlsCfg.InsecureSkipVerify = true // #nosec G402 -- explicit opt-in for non-prod TLS
		}
		opts.TLSConfig = tlsCfg
	}

	return opts, nil
}
