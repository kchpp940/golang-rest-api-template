package database

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"golang-rest-api-template/pkg/config"
	"golang-rest-api-template/pkg/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var sleep = time.Sleep

func getenvPositiveInt(key string, def int) int {
	s := strings.TrimSpace(os.Getenv(key))
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		log.Printf("database: invalid %s=%q, using default %d", key, s, def)
		return def
	}
	return n
}

func getenvPositiveDuration(key string, def time.Duration) time.Duration {
	s := strings.TrimSpace(os.Getenv(key))
	if s == "" {
		return def
	}
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		log.Printf("database: invalid %s=%q, using default %v", key, s, def)
		return def
	}
	return d
}

// configureConnPool applies *sql.DB pool settings from PostgresConfig.
// max idle connections is capped at max open.
func configureConnPool(db *gorm.DB, cfg *config.PostgresConfig) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	maxOpen := cfg.MaxOpenConns
	maxIdle := cfg.MaxIdleConns
	if maxIdle > maxOpen {
		maxIdle = maxOpen
	}

	sqlDB.SetMaxOpenConns(maxOpen)
	sqlDB.SetMaxIdleConns(maxIdle)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)
	return nil
}

// NewDatabase opens PostgreSQL using the provided PostgresConfig, retries on
// failure, runs AutoMigrate for application models, and configures the underlying
// sql.DB pool. It returns nil if the database cannot be opened or configured.
func NewDatabase(cfg *config.PostgresConfig) *gorm.DB {
	if cfg == nil {
		log.Printf("database: nil config")
		return nil
	}

	var database *gorm.DB
	var err error

	dbURl := cfg.DSN()

	for i := 1; i <= 3; i++ {
		database, err = gorm.Open(postgres.Open(dbURl), &gorm.Config{})
		if err == nil {
			break
		}
		log.Printf("Attempt %d: Failed to initialize database. Retrying...", i)
		sleep(3 * time.Second)
	}

	if database == nil {
		log.Printf("Failed to initialize database after retries: %v", err)
		return nil
	}

	if err := database.AutoMigrate(&models.Book{}); err != nil {
		log.Printf("Failed to migrate Book model: %v", err)
		return nil
	}

	if err := database.AutoMigrate(&models.User{}); err != nil {
		log.Printf("Failed to migrate User model: %v", err)
		return nil
	}

	if err := configureConnPool(database, cfg); err != nil {
		log.Printf("Failed to configure SQL connection pool: %v", err)
		return nil
	}

	return database
}
