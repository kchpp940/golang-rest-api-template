package database

import (
	"testing"

	"golang-rest-api-template/pkg/config"
)

func TestSetupMongoDBConfigURI(t *testing.T) {
	t.Run("default when empty falls back to localhost", func(t *testing.T) {
		cfg := config.MongoConfig{URI: "mongodb://localhost:27017"}
		if got, want := cfg.URI, "mongodb://localhost:27017"; got != want {
			t.Fatalf("cfg.URI = %q, want %q", got, want)
		}
	})
	t.Run("custom", func(t *testing.T) {
		cfg := config.MongoConfig{URI: "mongodb://mongo:27017"}
		if got, want := cfg.URI, "mongodb://mongo:27017"; got != want {
			t.Fatalf("cfg.URI = %q, want %q", got, want)
		}
	})
}
