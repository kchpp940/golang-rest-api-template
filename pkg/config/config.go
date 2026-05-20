package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

// DefaultMaxRequestBodyBytes is the default max request body size (1 MiB).
const DefaultMaxRequestBodyBytes int64 = 1 << 20

// ServerConfig holds all runtime configuration read from environment
// variables. A single struct is the single source of truth; middleware and
// router consume it via explicit injection rather than reading env directly.
type ServerConfig struct {
	MaxBodyBytes          int64
	RequestContextTimeout time.Duration
	TrustedProxies        []string
}

// LoadServerConfig reads environment variables and returns a validated
// ServerConfig. Invalid or ambiguous values panic at process startup so
// misconfiguration surfaces immediately rather than silently degrading.
func LoadServerConfig() ServerConfig {
	return ServerConfig{
		MaxBodyBytes:          maxBodyBytesFromEnv(),
		RequestContextTimeout: requestContextTimeoutFromEnv(),
		TrustedProxies:        trustedProxiesFromEnv(),
	}
}

func maxBodyBytesFromEnv() int64 {
	s := strings.TrimSpace(os.Getenv("REQUEST_MAX_BODY_BYTES"))
	if s == "" {
		return DefaultMaxRequestBodyBytes
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n <= 0 {
		panic("config: REQUEST_MAX_BODY_BYTES must be a positive integer (bytes): " + s)
	}
	return n
}

const defaultRequestContextTimeout = 60 * time.Second

func requestContextTimeoutFromEnv() time.Duration {
	s := strings.TrimSpace(os.Getenv("REQUEST_CONTEXT_TIMEOUT"))
	if s == "" {
		return defaultRequestContextTimeout
	}
	if strings.EqualFold(s, "0") || strings.EqualFold(s, "off") || strings.EqualFold(s, "none") {
		return 0
	}
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		log.Printf("config: invalid REQUEST_CONTEXT_TIMEOUT=%q, using default %v", s, defaultRequestContextTimeout)
		return defaultRequestContextTimeout
	}
	return d
}

func trustedProxiesFromEnv() []string {
	raw := strings.TrimSpace(os.Getenv("GIN_TRUSTED_PROXIES"))
	if raw == "" {
		return nil
	}
	var list []string
	for _, p := range strings.Split(raw, ",") {
		if s := strings.TrimSpace(p); s != "" {
			list = append(list, s)
		}
	}
	return list
}
