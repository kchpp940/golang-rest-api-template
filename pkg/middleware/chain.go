package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
	"golang.org/x/time/rate"
)

type ChainConfig struct {
	RequestTimeout  RequestTimeoutConfig
	MaxRequestBody  MaxRequestBodyConfig
	RateLimit       RateLimitConfig
	APIKeyAuth      APIKeyAuthConfig
	JWTAuth         JWTAuthConfig
	Logger          LoggerConfig
	RequestID       RequestIDConfig
	Security        SecurityConfig
	CORS            CORSConfig
	XSS             XSSConfig
}

type RequestTimeoutConfig struct {
	Enabled  bool
	Duration time.Duration
}

type MaxRequestBodyConfig struct {
	Enabled  bool
	MaxBytes int64
}

type RateLimitConfig struct {
	Enabled bool
	Rate    rate.Limit
	Burst   int
}

type APIKeyAuthConfig struct {
	Enabled bool
}

type JWTAuthConfig struct {
	Enabled bool
}

type LoggerConfig struct {
	Enabled         bool
	Logger          *zap.Logger
	MongoCollection *mongo.Collection
}

type RequestIDConfig struct {
	Enabled bool
}

type SecurityConfig struct {
	Enabled bool
}

type CORSConfig struct {
	Enabled bool
}

type XSSConfig struct {
	Enabled bool
}

type ChainBuilder struct {
	config ChainConfig
}

func NewChainBuilder() *ChainBuilder {
	return &ChainBuilder{
		config: ChainConfig{
			RequestTimeout: RequestTimeoutConfig{Enabled: true, Duration: defaultRequestContextTimeout},
			MaxRequestBody: MaxRequestBodyConfig{Enabled: true, MaxBytes: DefaultMaxRequestBodyBytes},
			RateLimit:      RateLimitConfig{Enabled: true, Rate: rate.Limit(1), Burst: 60},
			APIKeyAuth:     APIKeyAuthConfig{Enabled: true},
			JWTAuth:        JWTAuthConfig{Enabled: true},
			Logger:         LoggerConfig{Enabled: true},
			RequestID:      RequestIDConfig{Enabled: true},
			Security:       SecurityConfig{Enabled: true},
			CORS:           CORSConfig{Enabled: true},
			XSS:            XSSConfig{Enabled: true},
		},
	}
}

func (b *ChainBuilder) WithRequestTimeout(d time.Duration) *ChainBuilder {
	b.config.RequestTimeout.Enabled = true
	b.config.RequestTimeout.Duration = d
	return b
}

func (b *ChainBuilder) WithoutRequestTimeout() *ChainBuilder {
	b.config.RequestTimeout.Enabled = false
	return b
}

func (b *ChainBuilder) WithMaxRequestBody(maxBytes int64) *ChainBuilder {
	b.config.MaxRequestBody.Enabled = true
	b.config.MaxRequestBody.MaxBytes = maxBytes
	return b
}

func (b *ChainBuilder) WithoutMaxRequestBody() *ChainBuilder {
	b.config.MaxRequestBody.Enabled = false
	return b
}

func (b *ChainBuilder) WithRateLimit(r rate.Limit, burst int) *ChainBuilder {
	b.config.RateLimit.Enabled = true
	b.config.RateLimit.Rate = r
	b.config.RateLimit.Burst = burst
	return b
}

func (b *ChainBuilder) WithoutRateLimit() *ChainBuilder {
	b.config.RateLimit.Enabled = false
	return b
}

func (b *ChainBuilder) WithAPIKeyAuth() *ChainBuilder {
	b.config.APIKeyAuth.Enabled = true
	return b
}

func (b *ChainBuilder) WithoutAPIKeyAuth() *ChainBuilder {
	b.config.APIKeyAuth.Enabled = false
	return b
}

func (b *ChainBuilder) WithJWTAuth() *ChainBuilder {
	b.config.JWTAuth.Enabled = true
	return b
}

func (b *ChainBuilder) WithoutJWTAuth() *ChainBuilder {
	b.config.JWTAuth.Enabled = false
	return b
}

func (b *ChainBuilder) WithLogger(logger *zap.Logger, collection *mongo.Collection) *ChainBuilder {
	b.config.Logger.Enabled = true
	b.config.Logger.Logger = logger
	b.config.Logger.MongoCollection = collection
	return b
}

func (b *ChainBuilder) WithoutLogger() *ChainBuilder {
	b.config.Logger.Enabled = false
	return b
}

func (b *ChainBuilder) WithRequestID() *ChainBuilder {
	b.config.RequestID.Enabled = true
	return b
}

func (b *ChainBuilder) WithoutRequestID() *ChainBuilder {
	b.config.RequestID.Enabled = false
	return b
}

func (b *ChainBuilder) WithSecurity() *ChainBuilder {
	b.config.Security.Enabled = true
	return b
}

func (b *ChainBuilder) WithoutSecurity() *ChainBuilder {
	b.config.Security.Enabled = false
	return b
}

func (b *ChainBuilder) WithCORS() *ChainBuilder {
	b.config.CORS.Enabled = true
	return b
}

func (b *ChainBuilder) WithoutCORS() *ChainBuilder {
	b.config.CORS.Enabled = false
	return b
}

func (b *ChainBuilder) WithXSS() *ChainBuilder {
	b.config.XSS.Enabled = true
	return b
}

func (b *ChainBuilder) WithoutXSS() *ChainBuilder {
	b.config.XSS.Enabled = false
	return b
}

func (b *ChainBuilder) Build() ChainConfig {
	return b.config
}

func (c ChainConfig) GlobalHandlers() []gin.HandlerFunc {
	var handlers []gin.HandlerFunc

	if c.MaxRequestBody.Enabled {
		handlers = append(handlers, MaxRequestBody(c.MaxRequestBody.MaxBytes))
	}

	if c.RequestID.Enabled {
		handlers = append(handlers, RequestID())
	}

	if c.Logger.Enabled && c.Logger.Logger != nil {
		handlers = append(handlers, Logger(c.Logger.Logger, c.Logger.MongoCollection))
	}

	if c.Security.Enabled && gin.Mode() == gin.ReleaseMode {
		handlers = append(handlers, Security())
	}

	if c.XSS.Enabled && gin.Mode() == gin.ReleaseMode {
		handlers = append(handlers, Xss())
	}

	if c.CORS.Enabled {
		handlers = append(handlers, Cors())
	}

	if c.RateLimit.Enabled {
		handlers = append(handlers, RateLimiter(c.RateLimit.Rate, c.RateLimit.Burst))
	}

	return handlers
}

func (c ChainConfig) RouteHandlers() []gin.HandlerFunc {
	var handlers []gin.HandlerFunc

	if c.RequestTimeout.Enabled {
		handlers = append(handlers, RequestContextTimeout(c.RequestTimeout.Duration))
	}

	if c.APIKeyAuth.Enabled {
		handlers = append(handlers, APIKeyAuth())
	}

	if c.JWTAuth.Enabled {
		handlers = append(handlers, JWTAuth())
	}

	return handlers
}

func (c ChainConfig) AuthHandlers() []gin.HandlerFunc {
	var handlers []gin.HandlerFunc

	if c.APIKeyAuth.Enabled {
		handlers = append(handlers, APIKeyAuth())
	}

	return handlers
}

func (c ChainConfig) FullAuthHandlers() []gin.HandlerFunc {
	var handlers []gin.HandlerFunc

	if c.APIKeyAuth.Enabled {
		handlers = append(handlers, APIKeyAuth())
	}

	if c.JWTAuth.Enabled {
		handlers = append(handlers, JWTAuth())
	}

	return handlers
}
