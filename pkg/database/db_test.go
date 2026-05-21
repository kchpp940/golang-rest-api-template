package database

import (
	"testing"
	"time"

	"golang-rest-api-template/pkg/config"
	"golang-rest-api-template/pkg/models"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupSQLiteDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	assert.NoError(t, err)

	err = db.AutoMigrate(&models.Book{}, &models.User{})
	assert.NoError(t, err)

	return db
}

func TestConfigureConnPoolSQLite(t *testing.T) {
	db := setupSQLiteDB(t)
	cfg := &config.PostgresConfig{
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: time.Hour,
		ConnMaxIdleTime: 10 * time.Minute,
	}
	assert.NoError(t, configureConnPool(db, cfg))
}

func TestGetenvPositiveInt(t *testing.T) {
	t.Setenv("DATABASE_TEST_GETENV_INT", "42")
	assert.Equal(t, 42, getenvPositiveInt("DATABASE_TEST_GETENV_INT", 1))
	t.Setenv("DATABASE_TEST_GETENV_INT", "0")
	assert.Equal(t, 99, getenvPositiveInt("DATABASE_TEST_GETENV_INT", 99))
}

func TestGetenvPositiveDuration(t *testing.T) {
	t.Setenv("DATABASE_TEST_GETENV_DUR", "3m")
	assert.Equal(t, 3*time.Minute, getenvPositiveDuration("DATABASE_TEST_GETENV_DUR", time.Second))
	t.Setenv("DATABASE_TEST_GETENV_DUR", "not-a-duration")
	assert.Equal(t, 5*time.Second, getenvPositiveDuration("DATABASE_TEST_GETENV_DUR", 5*time.Second))
}

func TestLoadPostgresConfigMissingVars(t *testing.T) {
	t.Setenv("POSTGRES_HOST", "")
	t.Setenv("POSTGRES_DB", "")
	t.Setenv("POSTGRES_USER", "")
	t.Setenv("POSTGRES_PASSWORD", "")
	t.Setenv("POSTGRES_PORT", "")
	_, err := config.LoadPostgresConfig()
	assert.Error(t, err)
}

func TestLoadPostgresConfigSuccess(t *testing.T) {
	t.Setenv("POSTGRES_HOST", "127.0.0.1")
	t.Setenv("POSTGRES_DB", "testdb")
	t.Setenv("POSTGRES_USER", "testuser")
	t.Setenv("POSTGRES_PASSWORD", "testpass")
	t.Setenv("POSTGRES_PORT", "5432")
	cfg, err := config.LoadPostgresConfig()
	assert.NoError(t, err)
	assert.Equal(t, "127.0.0.1", cfg.Host)
	assert.Equal(t, "testdb", cfg.DBName)
	assert.Equal(t, "testuser", cfg.User)
	assert.Equal(t, "testpass", cfg.Password)
	assert.Equal(t, "5432", cfg.Port)
}

func TestNewDatabaseInvalidPostgresEnv(t *testing.T) {
	originalSleep := sleep
	sleep = func(time.Duration) {}
	defer func() { sleep = originalSleep }()

	t.Setenv("POSTGRES_HOST", "127.0.0.1")
	t.Setenv("POSTGRES_DB", "invalid_db")
	t.Setenv("POSTGRES_USER", "invalid_user")
	t.Setenv("POSTGRES_PASSWORD", "invalid_pass")
	t.Setenv("POSTGRES_PORT", "1")

	cfg, err := config.LoadPostgresConfig()
	assert.NoError(t, err)
	db := NewDatabase(cfg)
	assert.Nil(t, db)
}
