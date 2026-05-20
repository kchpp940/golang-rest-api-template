package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMaxBodyBytesFromEnv(t *testing.T) {
	t.Run("empty uses default", func(t *testing.T) {
		t.Setenv("REQUEST_MAX_BODY_BYTES", "")
		cfg := LoadServerConfig()
		assert.Equal(t, int64(1<<20), cfg.MaxBodyBytes)
	})
	t.Run("custom value", func(t *testing.T) {
		t.Setenv("REQUEST_MAX_BODY_BYTES", "2097152")
		cfg := LoadServerConfig()
		assert.Equal(t, int64(2097152), cfg.MaxBodyBytes)
	})
}

func TestRequestContextTimeoutFromEnv(t *testing.T) {
	t.Run("empty uses default", func(t *testing.T) {
		t.Setenv("REQUEST_CONTEXT_TIMEOUT", "")
		cfg := LoadServerConfig()
		assert.Equal(t, 60*time.Second, cfg.RequestContextTimeout)
	})
	t.Run("off disables", func(t *testing.T) {
		t.Setenv("REQUEST_CONTEXT_TIMEOUT", "off")
		cfg := LoadServerConfig()
		assert.Equal(t, time.Duration(0), cfg.RequestContextTimeout)
	})
	t.Run("parse duration", func(t *testing.T) {
		t.Setenv("REQUEST_CONTEXT_TIMEOUT", "2m")
		cfg := LoadServerConfig()
		assert.Equal(t, 2*time.Minute, cfg.RequestContextTimeout)
	})
}

func TestTrustedProxiesFromEnv(t *testing.T) {
	t.Run("empty returns nil", func(t *testing.T) {
		t.Setenv("GIN_TRUSTED_PROXIES", "")
		cfg := LoadServerConfig()
		assert.Nil(t, cfg.TrustedProxies)
	})
	t.Run("comma separated", func(t *testing.T) {
		t.Setenv("GIN_TRUSTED_PROXIES", "127.0.0.0/8, ::1/128")
		cfg := LoadServerConfig()
		assert.Equal(t, []string{"127.0.0.0/8", "::1/128"}, cfg.TrustedProxies)
	})
}
