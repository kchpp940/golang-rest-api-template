package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/time/rate"
)

type ServerConfig struct {
	RequestTimeout      time.Duration
	MaxRequestBodyBytes int64
	RateLimit           rate.Limit
	RateBurst           int
	EnableSecurity      bool
	EnableCORS          bool
	EnableXSS           bool
	EnableRequestID     bool
	EnableLogging       bool
	EnableAPIKeyAuth    bool
	EnableJWTAuth       bool
}

func NewServerConfig() ServerConfig {
	return ServerConfig{
		RequestTimeout:      60 * time.Second,
		MaxRequestBodyBytes: 1 << 20,
		RateLimit:           rate.Every(1 * time.Minute),
		RateBurst:           60,
		EnableSecurity:      true,
		EnableCORS:          true,
		EnableXSS:           true,
		EnableRequestID:     true,
		EnableLogging:       true,
		EnableAPIKeyAuth:    true,
		EnableJWTAuth:       true,
	}
}

func LoadServerConfigFromEnv() ServerConfig {
	cfg := NewServerConfig()

	cfg.RequestTimeout = parseRequestTimeoutFromEnv(cfg.RequestTimeout)
	cfg.MaxRequestBodyBytes = parseMaxRequestBodyFromEnv(cfg.MaxRequestBodyBytes)
	cfg.RateLimit, cfg.RateBurst = parseRateLimitFromEnv(cfg.RateLimit, cfg.RateBurst)

	cfg.EnableSecurity = parseBoolEnv("ENABLE_SECURITY", cfg.EnableSecurity)
	cfg.EnableCORS = parseBoolEnv("ENABLE_CORS", cfg.EnableCORS)
	cfg.EnableXSS = parseBoolEnv("ENABLE_XSS", cfg.EnableXSS)
	cfg.EnableRequestID = parseBoolEnv("ENABLE_REQUEST_ID", cfg.EnableRequestID)
	cfg.EnableLogging = parseBoolEnv("ENABLE_LOGGING", cfg.EnableLogging)
	cfg.EnableAPIKeyAuth = parseBoolEnv("ENABLE_API_KEY_AUTH", cfg.EnableAPIKeyAuth)
	cfg.EnableJWTAuth = parseBoolEnv("ENABLE_JWT_AUTH", cfg.EnableJWTAuth)

	return cfg
}

func parseBoolEnv(key string, defaultVal bool) bool {
	s := strings.TrimSpace(os.Getenv(key))
	if s == "" {
		return defaultVal
	}
	switch strings.ToLower(s) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		log.Printf("config: invalid %s=%q, using default %v", key, s, defaultVal)
		return defaultVal
	}
}

func parseRequestTimeoutFromEnv(defaultVal time.Duration) time.Duration {
	s := strings.TrimSpace(os.Getenv("REQUEST_CONTEXT_TIMEOUT"))
	if s == "" {
		return defaultVal
	}
	if strings.EqualFold(s, "0") || strings.EqualFold(s, "off") || strings.EqualFold(s, "none") {
		return 0
	}
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		log.Printf("config: invalid REQUEST_CONTEXT_TIMEOUT=%q, using default %v", s, defaultVal)
		return defaultVal
	}
	return d
}

func parseMaxRequestBodyFromEnv(defaultVal int64) int64 {
	s := strings.TrimSpace(os.Getenv("REQUEST_MAX_BODY_BYTES"))
	if s == "" {
		return defaultVal
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n <= 0 {
		log.Printf("config: invalid REQUEST_MAX_BODY_BYTES=%q, using default %v", s, defaultVal)
		return defaultVal
	}
	return n
}

func parseRateLimitFromEnv(defaultRate rate.Limit, defaultBurst int) (rate.Limit, int) {
	rateStr := strings.TrimSpace(os.Getenv("RATE_LIMIT"))
	burstStr := strings.TrimSpace(os.Getenv("RATE_BURST"))

	r := defaultRate
	b := defaultBurst

	if rateStr != "" {
		d, err := time.ParseDuration(rateStr)
		if err == nil && d > 0 {
			r = rate.Every(d)
		}
	}

	if burstStr != "" {
		n, err := strconv.Atoi(burstStr)
		if err == nil && n > 0 {
			b = n
		}
	}

	return r, b
}
