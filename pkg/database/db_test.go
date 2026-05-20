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
	assert.NoError(t, ConfigureConnPool(db, config.PostgresConfig{}))
}

func TestNewDatabaseInvalidPostgresConfig(t *testing.T) {
	originalSleep := sleep
	sleep = func(time.Duration) {}
	defer func() { sleep = originalSleep }()

	cfg := config.PostgresConfig{
		Host: "127.0.0.1",
		Port: "1",
		User: "invalid_user",
		Password: "invalid_pass",
		DBName: "invalid_db",
	}

	db := NewDatabase(cfg)
	assert.Nil(t, db)
}
