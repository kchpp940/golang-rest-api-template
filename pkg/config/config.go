// Package config centralises runtime configuration for the service. It reads
// all parameters from environment variables (or provider-supplied sources),
// applies sane defaults, validates required fields, and returns a single
// structured Config object for consumption by cmd/server and subsystem
// initialisers (database, cache, auth, middleware).
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config aggregates every runtime-loaded configuration value for the service.
// Subsystems receive only the sub-struct(s) they need.
type Config struct {
	Postgres PostgresConfig
	Redis    RedisConfig
	Mongo    MongoConfig
	JWT      JWTConfig
	APIKey   APIKeyConfig
	Server   ServerConfig
}

// PostgresConfig holds connection parameters and sql.DB pool settings for
// PostgreSQL (used via GORM).
type PostgresConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	DBName          string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

// DSN returns the postgres:// connection string for the configured values.
func (p PostgresConfig) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s", p.User, p.Password, p.Host, p.Port, p.DBName)
}

// RedisConfig holds parameters used to construct a go-redis Options value.
type RedisConfig struct {
	Addr         string
	Host         string
	Port         string
	Password     string
	Username     string
	DB           int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	TLS          bool
	TLSInsecure  bool
}

// MongoConfig holds parameters used to connect to MongoDB.
type MongoConfig struct {
	URI string
}

// JWTConfig holds the symmetric HMAC secret used to sign and verify JWTs,
// plus the bcrypt work factor for new password hashes.
type JWTConfig struct {
	SecretKey  string
	BcryptCost int
}

// APIKeyConfig holds the shared secret accepted via the X-API-Key header.
type APIKeyConfig struct {
	SecretKey string
}

// ServerConfig holds HTTP server runtime parameters.
type ServerConfig struct {
	Port             int
	TrustedProxies   []string
	MaxBodyBytes     int64
	RequestTimeout   time.Duration
}

// Provider abstracts the source of configuration values. An os.Getenv backed
// provider (OSProvider) is supplied by default; tests can supply in-memory
// maps.
type Provider interface {
	Getenv(key string) string
}

// OSProvider reads values from the process environment.
type OSProvider struct{}

// Getenv returns os.Getenv(key).
func (OSProvider) Getenv(key string) string { return os.Getenv(key) }

// MapProvider returns values from a literal map; useful in tests.
type MapProvider map[string]string

// Getenv returns the value for key, or "" if unset.
func (m MapProvider) Getenv(key string) string { return m[key] }

// Load reads configuration from the given provider, applies defaults, and
// validates required fields. A non-nil error indicates the service should not
// start.
func Load(p Provider) (*Config, error) {
	if p == nil {
		p = OSProvider{}
	}
	cfg := &Config{
		Postgres: PostgresConfig{
			Host:            required(p, "POSTGRES_HOST"),
			Port:            required(p, "POSTGRES_PORT"),
			User:            required(p, "POSTGRES_USER"),
			Password:        required(p, "POSTGRES_PASSWORD"),
			DBName:          required(p, "POSTGRES_DB"),
			MaxOpenConns:    getenvPositiveInt(p, "POSTGRES_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getenvPositiveInt(p, "POSTGRES_MAX_IDLE_CONNS", 5),
			ConnMaxLifetime: getenvPositiveDuration(p, "POSTGRES_CONN_MAX_LIFETIME", time.Hour),
			ConnMaxIdleTime: getenvPositiveDuration(p, "POSTGRES_CONN_MAX_IDLE_TIME", 10*time.Minute),
		},
		Redis: RedisConfig{
			Addr:         strings.TrimSpace(p.Getenv("REDIS_ADDR")),
			Host:         strings.TrimSpace(p.Getenv("REDIS_HOST")),
			Port:         strings.TrimSpace(p.Getenv("REDIS_PORT")),
			Password:     strings.TrimSpace(p.Getenv("REDIS_PASSWORD")),
			Username:     strings.TrimSpace(p.Getenv("REDIS_USERNAME")),
			DB:           getenvIntNonNegative(p, "REDIS_DB", 0),
			DialTimeout:  getenvPositiveDuration(p, "REDIS_DIAL_TIMEOUT", 5*time.Second),
			ReadTimeout:  getenvPositiveDuration(p, "REDIS_READ_TIMEOUT", 3*time.Second),
			WriteTimeout: getenvPositiveDuration(p, "REDIS_WRITE_TIMEOUT", 3*time.Second),
			TLS:          envTruthy(p, "REDIS_TLS"),
			TLSInsecure:  envTruthy(p, "REDIS_TLS_INSECURE"),
		},
		Mongo: MongoConfig{
			URI: getenvOrDefault(p, "MONGODB_URI", "mongodb://localhost:27017"),
		},
		JWT: JWTConfig{
			SecretKey:  required(p, "JWT_SECRET_KEY"),
			BcryptCost: getenvBcryptCost(p, "BCRYPT_COST", 12),
		},
		APIKey: APIKeyConfig{
			SecretKey: required(p, "API_SECRET_KEY"),
		},
		Server: ServerConfig{
			Port:           getenvPositiveInt(p, "SERVER_PORT", 8001),
			TrustedProxies: getenvStringList(p, "GIN_TRUSTED_PROXIES", nil),
			MaxBodyBytes:   getenvPositiveInt64(p, "REQUEST_MAX_BODY_BYTES", 1048576),
			RequestTimeout: getenvDurationWithOff(p, "REQUEST_CONTEXT_TIMEOUT", 60*time.Second),
		},
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Validate checks that required fields are present and numeric fields are in
// valid ranges. It returns the first error encountered (so the operator can fix
// one configuration problem at a time).
func (c *Config) Validate() error {
	if c == nil {
		return errors.New("config: nil config")
	}
	if c.Postgres.Host == "" {
		return errors.New("config: POSTGRES_HOST is required")
	}
	if c.Postgres.Port == "" {
		return errors.New("config: POSTGRES_PORT is required")
	}
	if c.Postgres.User == "" {
		return errors.New("config: POSTGRES_USER is required")
	}
	if c.Postgres.Password == "" {
		return errors.New("config: POSTGRES_PASSWORD is required")
	}
	if c.Postgres.DBName == "" {
		return errors.New("config: POSTGRES_DB is required")
	}
	if c.Postgres.MaxIdleConns > c.Postgres.MaxOpenConns {
		c.Postgres.MaxIdleConns = c.Postgres.MaxOpenConns
	}
	if c.Redis.DB < 0 {
		return fmt.Errorf("config: REDIS_DB must be >= 0, got %d", c.Redis.DB)
	}
	if c.Redis.DialTimeout <= 0 {
		return fmt.Errorf("config: REDIS_DIAL_TIMEOUT must be positive, got %v", c.Redis.DialTimeout)
	}
	if c.Redis.ReadTimeout <= 0 {
		return fmt.Errorf("config: REDIS_READ_TIMEOUT must be positive, got %v", c.Redis.ReadTimeout)
	}
	if c.Redis.WriteTimeout <= 0 {
		return fmt.Errorf("config: REDIS_WRITE_TIMEOUT must be positive, got %v", c.Redis.WriteTimeout)
	}
	if c.Mongo.URI == "" {
		return errors.New("config: MONGODB_URI must not be empty")
	}
	if c.JWT.SecretKey == "" {
		return errors.New("config: JWT_SECRET_KEY is required")
	}
	if c.APIKey.SecretKey == "" {
		return errors.New("config: API_SECRET_KEY is required")
	}
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("config: SERVER_PORT must be in (0, 65535], got %d", c.Server.Port)
	}
	if c.Server.MaxBodyBytes <= 0 {
		return fmt.Errorf("config: REQUEST_MAX_BODY_BYTES must be positive, got %d", c.Server.MaxBodyBytes)
	}
	return nil
}

// getenvOrDefault returns the provider value for key trimmed, or fallback if
// empty.
func getenvOrDefault(p Provider, key, fallback string) string {
	v := strings.TrimSpace(p.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}

// required returns the provider value for key trimmed; callers should validate
// the result is non-empty.
func required(p Provider, key string) string {
	return strings.TrimSpace(p.Getenv(key))
}

// getenvPositiveInt returns a positive integer for key, or def if unset,
// malformed, or non-positive.
func getenvPositiveInt(p Provider, key string, def int) int {
	s := strings.TrimSpace(p.Getenv(key))
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

// getenvIntNonNegative returns an integer >= 0 for key, or def if unset,
// malformed, or negative.
func getenvIntNonNegative(p Provider, key string, def int) int {
	s := strings.TrimSpace(p.Getenv(key))
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return def
	}
	return n
}

// getenvPositiveDuration returns a positive time.Duration for key, or def if
// unset, malformed, or non-positive.
func getenvPositiveDuration(p Provider, key string, def time.Duration) time.Duration {
	s := strings.TrimSpace(p.Getenv(key))
	if s == "" {
		return def
	}
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		return def
	}
	return d
}

// envTruthy reports whether key is set to a conventional affirmative value
// (1, true, yes, on), case-insensitive.
func envTruthy(p Provider, key string) bool {
	switch strings.ToLower(strings.TrimSpace(p.Getenv(key))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// getenvBcryptCost returns a bcrypt cost in [bcryptMinCost, bcryptMaxCost] for
// key, or def if unset or malformed. Values below bcryptMinCost are clamped up
// to bcryptMinCost.
func getenvBcryptCost(p Provider, key string, def int) int {
	s := strings.TrimSpace(p.Getenv(key))
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	const bcryptMinCost = 10
	const bcryptMaxCost = 31
	if n < bcryptMinCost {
		return bcryptMinCost
	}
	if n > bcryptMaxCost {
		return bcryptMaxCost
	}
	return n
}

// getenvStringList parses a comma-separated list from key, trimming each
// element and dropping empty entries. Returns def if the env var is empty.
func getenvStringList(p Provider, key string, def []string) []string {
	s := strings.TrimSpace(p.Getenv(key))
	if s == "" {
		return def
	}
	var out []string
	for _, part := range strings.Split(s, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// getenvPositiveInt64 returns a positive int64 for key, or def if unset,
// malformed, or non-positive.
func getenvPositiveInt64(p Provider, key string, def int64) int64 {
	s := strings.TrimSpace(p.Getenv(key))
	if s == "" {
		return def
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

// getenvDurationWithOff returns a positive time.Duration for key, or def if
// unset. Special values "0", "off", "none" (case-insensitive) return 0 to
// disable the feature. Invalid values log a warning and fall back to def.
func getenvDurationWithOff(p Provider, key string, def time.Duration) time.Duration {
	s := strings.TrimSpace(p.Getenv(key))
	if s == "" {
		return def
	}
	if strings.EqualFold(s, "0") || strings.EqualFold(s, "off") || strings.EqualFold(s, "none") {
		return 0
	}
	d, err := time.ParseDuration(s)
	if err != nil || d < 0 {
		return def
	}
	return d
}
