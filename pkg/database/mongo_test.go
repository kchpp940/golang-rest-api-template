package database

import (
	"testing"

	"golang-rest-api-template/pkg/config"
)

func TestLoadMongoConfigMissingURI(t *testing.T) {
	t.Setenv("MONGODB_URI", "")
	_, err := config.LoadMongoConfig()
	if err == nil {
		t.Fatalf("expected error for missing MONGODB_URI")
	}
}

func TestLoadMongoConfigCustomURI(t *testing.T) {
	t.Setenv("MONGODB_URI", "mongodb://mongo:27017")
	cfg, err := config.LoadMongoConfig()
	if err != nil {
		t.Fatalf("LoadMongoConfig() unexpected error: %v", err)
	}
	if got, want := cfg.URI, "mongodb://mongo:27017"; got != want {
		t.Fatalf("cfg.URI = %q, want %q", got, want)
	}
}
