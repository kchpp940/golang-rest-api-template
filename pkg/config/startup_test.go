package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadPostgresConfigSuccess(t *testing.T) {
	t.Setenv("POSTGRES_HOST", "pg-host")
	t.Setenv("POSTGRES_DB", "testdb")
	t.Setenv("POSTGRES_USER", "user1")
	t.Setenv("POSTGRES_PASSWORD", "pass1")
	t.Setenv("POSTGRES_PORT", "5432")

	cfg, err := LoadPostgresConfig()
	assert.NoError(t, err)
	assert.Equal(t, "pg-host", cfg.Host)
	assert.Equal(t, "testdb", cfg.DBName)
	assert.Equal(t, "user1", cfg.User)
	assert.Equal(t, "pass1", cfg.Password)
	assert.Equal(t, "5432", cfg.Port)
	assert.Contains(t, cfg.MaskedDSN(), "user1:***")
}

func TestLoadPostgresConfigMissingHost(t *testing.T) {
	t.Setenv("POSTGRES_HOST", "")
	t.Setenv("POSTGRES_DB", "db")
	t.Setenv("POSTGRES_USER", "u")
	t.Setenv("POSTGRES_PASSWORD", "p")
	t.Setenv("POSTGRES_PORT", "5432")

	_, err := LoadPostgresConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "POSTGRES_HOST")
}

func TestLoadMongoConfigMissingURI(t *testing.T) {
	t.Setenv("MONGODB_URI", "")
	_, err := LoadMongoConfig()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "MONGODB_URI")
}

func TestLoadMongoConfigSuccess(t *testing.T) {
	t.Setenv("MONGODB_URI", "mongodb://mongo:27017/test")
	cfg, err := LoadMongoConfig()
	assert.NoError(t, err)
	assert.Equal(t, "mongodb://mongo:27017/test", cfg.URI)
}

func TestLoadRedisConfigDefaults(t *testing.T) {
	t.Setenv("REDIS_ADDR", "")
	t.Setenv("REDIS_HOST", "")
	t.Setenv("REDIS_PORT", "")

	cfg, err := LoadRedisConfig()
	assert.NoError(t, err)
	assert.Equal(t, "127.0.0.1:6379", cfg.Addr)
	assert.Equal(t, "127.0.0.1:6379", cfg.DisplayAddr())
}

func TestLoadAllStartupConfigsSuccess(t *testing.T) {
	t.Setenv("POSTGRES_HOST", "127.0.0.1")
	t.Setenv("POSTGRES_DB", "db")
	t.Setenv("POSTGRES_USER", "u")
	t.Setenv("POSTGRES_PASSWORD", "p")
	t.Setenv("POSTGRES_PORT", "5432")
	t.Setenv("REDIS_ADDR", "redis:6379")
	t.Setenv("MONGODB_URI", "mongodb://mongo:27017")

	cfg, err := LoadAllStartupConfigs()
	assert.NoError(t, err)
	assert.NotNil(t, cfg.Postgres)
	assert.NotNil(t, cfg.Redis)
	assert.NotNil(t, cfg.Mongo)
	assert.Equal(t, "127.0.0.1", cfg.Postgres.Host)
	assert.Equal(t, "redis:6379", cfg.Redis.Addr)
	assert.Equal(t, "mongodb://mongo:27017", cfg.Mongo.URI)
}

func TestLoadAllStartupConfigsAggregatesMissingVars(t *testing.T) {
	t.Setenv("POSTGRES_HOST", "")
	t.Setenv("POSTGRES_DB", "")
	t.Setenv("POSTGRES_USER", "")
	t.Setenv("POSTGRES_PASSWORD", "")
	t.Setenv("POSTGRES_PORT", "")
	t.Setenv("MONGODB_URI", "")

	_, err := LoadAllStartupConfigs()
	assert.Error(t, err)
	errStr := err.Error()
	assert.Contains(t, errStr, "postgres")
	assert.Contains(t, errStr, "mongo")
}
