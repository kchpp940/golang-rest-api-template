package middleware

import (
	"time"

	"golang-rest-api-template/pkg/config"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"

	"golang.org/x/time/rate"
)

// ChainConfig holds all parameters required to build the full middleware chain.
// It only stores explicit dependencies; environment-derived values come from
// config.ServerConfig which is resolved at startup.
type ChainConfig struct {
	Logger             *zap.Logger
	MongoLogCollection *mongo.Collection
	Server             config.ServerConfig
}

// NewChainConfig builds a ChainConfig from explicit dependencies and a
// pre-loaded ServerConfig. No environment variables are read here.
func NewChainConfig(logger *zap.Logger, mongoCollection *mongo.Collection, serverCfg config.ServerConfig) ChainConfig {
	return ChainConfig{
		Logger:             logger,
		MongoLogCollection: mongoCollection,
		Server:             serverCfg,
	}
}

// Chain represents an ordered, ready-to-use set of middleware handlers.
type Chain struct {
	cfg ChainConfig
}

// NewChain returns a Chain whose ordering and configuration come from cfg.
func NewChain(cfg ChainConfig) *Chain {
	return &Chain{cfg: cfg}
}

// Global returns the middleware list that must be applied to every request
// (after probe routes). Order is significant:
//  1. MaxRequestBody  – reject oversized payloads early
//  2. RequestID        – stamp identity before logging
//  3. Logger           – record request/response
//  4. Security + Xss   – harden headers (release only)
//  5. Cors             – allow cross-origin requests
//  6. RateLimiter      – throttle clients
func (c *Chain) Global() []gin.HandlerFunc {
	mw := []gin.HandlerFunc{
		MaxRequestBody(c.cfg.Server.MaxBodyBytes),
		RequestID(),
		Logger(c.cfg.Logger, c.cfg.MongoLogCollection),
	}
	if gin.Mode() == gin.ReleaseMode {
		mw = append(mw, Security(), Xss())
	}
	mw = append(mw,
		Cors(),
		RateLimiter(rate.Every(1*time.Minute), 60),
	)
	return mw
}

// V1Group returns middleware applied to the /api/v1 route group only.
// Currently this is just request-context timeout.
func (c *Chain) V1Group() []gin.HandlerFunc {
	return []gin.HandlerFunc{
		RequestContextTimeout(c.cfg.Server.RequestContextTimeout),
	}
}

// APIKey returns the API-Key authentication middleware.
// Provided for route-level composition.
func (c *Chain) APIKey() gin.HandlerFunc {
	return APIKeyAuth()
}

// JWTAuth returns the JWT authentication middleware.
// Provided for route-level composition.
func (c *Chain) JWTAuth() gin.HandlerFunc {
	return JWTAuth()
}

// ApplyGlobal registers the chain's global middleware on the engine.
// This is the single entry-point router.go calls for global setup.
func (c *Chain) ApplyGlobal(r *gin.Engine) {
	r.Use(c.Global()...)
}

// ApplyV1Group registers the chain's v1-group middleware on a RouterGroup.
func (c *Chain) ApplyV1Group(group *gin.RouterGroup) {
	group.Use(c.V1Group()...)
}
