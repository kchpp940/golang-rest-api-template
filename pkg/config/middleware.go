package config

import (
	"golang-rest-api-template/pkg/middleware"

	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
)

func NewChainConfig(cfg ServerConfig, logger *zap.Logger, mongoCollection *mongo.Collection) middleware.ChainConfig {
	builder := middleware.NewChainBuilder()

	if cfg.RequestTimeout > 0 {
		builder.WithRequestTimeout(cfg.RequestTimeout)
	} else {
		builder.WithoutRequestTimeout()
	}

	if cfg.MaxRequestBodyBytes > 0 {
		builder.WithMaxRequestBody(cfg.MaxRequestBodyBytes)
	} else {
		builder.WithoutMaxRequestBody()
	}

	builder.WithRateLimit(cfg.RateLimit, cfg.RateBurst)

	if cfg.EnableLogging && logger != nil {
		builder.WithLogger(logger, mongoCollection)
	} else {
		builder.WithoutLogger()
	}

	if cfg.EnableRequestID {
		builder.WithRequestID()
	} else {
		builder.WithoutRequestID()
	}

	if cfg.EnableSecurity {
		builder.WithSecurity()
	} else {
		builder.WithoutSecurity()
	}

	if cfg.EnableCORS {
		builder.WithCORS()
	} else {
		builder.WithoutCORS()
	}

	if cfg.EnableXSS {
		builder.WithXSS()
	} else {
		builder.WithoutXSS()
	}

	if cfg.EnableAPIKeyAuth {
		builder.WithAPIKeyAuth()
	} else {
		builder.WithoutAPIKeyAuth()
	}

	if cfg.EnableJWTAuth {
		builder.WithJWTAuth()
	} else {
		builder.WithoutJWTAuth()
	}

	return builder.Build()
}
