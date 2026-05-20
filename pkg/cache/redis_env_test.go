package cache

import (
	"testing"
	"time"

	"golang-rest-api-template/pkg/config"

	"github.com/stretchr/testify/assert"
)

func TestRedisOptionsFromConfigDefaults(t *testing.T) {
	o, err := redisOptionsFromConfig(config.RedisConfig{})
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, "127.0.0.1:6379", o.Addr)
	assert.Equal(t, 0, o.DB)
	assert.Equal(t, 5*time.Second, o.DialTimeout)
	assert.Equal(t, 3*time.Second, o.ReadTimeout)
	assert.Equal(t, 3*time.Second, o.WriteTimeout)
	assert.Nil(t, o.TLSConfig)
}

func TestRedisOptionsFromConfigAddrOverridesHostPort(t *testing.T) {
	o, err := redisOptionsFromConfig(config.RedisConfig{
		Addr: "redis.internal:6380",
		Host: "should-not-matter",
		Port: "9999",
	})
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, "redis.internal:6380", o.Addr)
}

func TestRedisOptionsFromConfigHostAndPort(t *testing.T) {
	o, err := redisOptionsFromConfig(config.RedisConfig{
		Host: "10.0.0.5",
		Port: "16379",
	})
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, "10.0.0.5:16379", o.Addr)
}

func TestRedisOptionsFromConfigPasswordAndDB(t *testing.T) {
	o, err := redisOptionsFromConfig(config.RedisConfig{
		Addr:     "127.0.0.1:6379",
		Password: "secret",
		DB:       2,
	})
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, "secret", o.Password)
	assert.Equal(t, 2, o.DB)
}

func TestRedisOptionsFromConfigNegativeDB(t *testing.T) {
	_, err := redisOptionsFromConfig(config.RedisConfig{
		Addr: "127.0.0.1:6379",
		DB:   -1,
	})
	assert.Error(t, err)
}

func TestRedisOptionsFromConfigTLSEnabled(t *testing.T) {
	o, err := redisOptionsFromConfig(config.RedisConfig{
		Addr:        "127.0.0.1:6379",
		TLS:         true,
		TLSInsecure: false,
	})
	if !assert.NoError(t, err) {
		return
	}
	if !assert.NotNil(t, o.TLSConfig) {
		return
	}
	assert.False(t, o.TLSConfig.InsecureSkipVerify)
}

func TestRedisOptionsFromConfigTLSInsecure(t *testing.T) {
	o, err := redisOptionsFromConfig(config.RedisConfig{
		Addr:        "127.0.0.1:6379",
		TLS:         true,
		TLSInsecure: true,
	})
	if !assert.NoError(t, err) {
		return
	}
	if !assert.NotNil(t, o.TLSConfig) {
		return
	}
	assert.True(t, o.TLSConfig.InsecureSkipVerify)
}
