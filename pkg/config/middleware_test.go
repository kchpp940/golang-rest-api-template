package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestLoadServerConfigFromEnv(t *testing.T) {
	t.Run("empty uses default", func(t *testing.T) {
		t.Setenv("REQUEST_CONTEXT_TIMEOUT", "")
		cfg := LoadServerConfigFromEnv()
		assert.Equal(t, 60*time.Second, cfg.RequestTimeout)
	})
	t.Run("off disables timeout", func(t *testing.T) {
		t.Setenv("REQUEST_CONTEXT_TIMEOUT", "off")
		cfg := LoadServerConfigFromEnv()
		assert.Equal(t, time.Duration(0), cfg.RequestTimeout)
	})
	t.Run("parse duration", func(t *testing.T) {
		t.Setenv("REQUEST_CONTEXT_TIMEOUT", "2m")
		cfg := LoadServerConfigFromEnv()
		assert.Equal(t, 2*time.Minute, cfg.RequestTimeout)
	})
	t.Run("parse max body bytes", func(t *testing.T) {
		t.Setenv("REQUEST_MAX_BODY_BYTES", "2097152")
		cfg := LoadServerConfigFromEnv()
		assert.Equal(t, int64(2097152), cfg.MaxRequestBodyBytes)
	})
}

