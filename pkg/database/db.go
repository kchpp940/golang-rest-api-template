package database

import (
	"fmt"
	"log"
	"time"

	"golang-rest-api-template/pkg/config"
	"golang-rest-api-template/pkg/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var sleep = time.Sleep

// ConfigureConnPool applies sql.DB pool settings from the supplied
// PostgresConfig. Max idle connections is capped at max open connections.
func ConfigureConnPool(db *gorm.DB, cfg config.PostgresConfig) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	maxOpen := cfg.MaxOpenConns
	if maxOpen <= 0 {
		maxOpen = 25
	}
	maxIdle := cfg.MaxIdleConns
	if maxIdle <= 0 {
		maxIdle = 5
	}
	if maxIdle > maxOpen {
		maxIdle = maxOpen
	}
	lifetime := cfg.ConnMaxLifetime
	if lifetime <= 0 {
		lifetime = time.Hour
	}
	idleTime := cfg.ConnMaxIdleTime
	if idleTime <= 0 {
		idleTime = 10 * time.Minute
	}

	sqlDB.SetMaxOpenConns(maxOpen)
	sqlDB.SetMaxIdleConns(maxIdle)
	sqlDB.SetConnMaxLifetime(lifetime)
	sqlDB.SetConnMaxIdleTime(idleTime)
	return nil
}

// NewDatabase opens PostgreSQL using the supplied PostgresConfig, retries on
// failure, runs AutoMigrate for application models, and configures the
// underlying sql.DB pool. It returns nil if the database cannot be opened or
// configured.
func NewDatabase(cfg config.PostgresConfig) *gorm.DB {
	var database *gorm.DB
	var err error

	dbURl := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)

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

	if err := ConfigureConnPool(database, cfg); err != nil {
		log.Printf("Failed to configure SQL connection pool: %v", err)
		return nil
	}

	return database
}
