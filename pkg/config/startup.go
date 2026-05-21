package config

import (
	"crypto/tls"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type PostgresConfig struct {
	Host     string
	DBName   string
	User     string
	Password string
	Port     string

	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

func (c *PostgresConfig) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s", c.User, c.Password, c.Host, c.Port, c.DBName)
}

func (c *PostgresConfig) MaskedDSN() string {
	return fmt.Sprintf("postgres://%s:***@%s:%s/%s", c.User, c.Host, c.Port, c.DBName)
}

type RedisConfig struct {
	Addr         string
	Username     string
	Password     string
	DB           int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	TLSConfig    *tls.Config
}

func (c *RedisConfig) DisplayAddr() string {
	return c.Addr
}

type MongoConfig struct {
	URI string
}

type StartupConfigs struct {
	Postgres *PostgresConfig
	Redis    *RedisConfig
	Mongo    *MongoConfig
}

const (
	defaultPostgresMaxOpenConns    = 25
	defaultPostgresMaxIdleConns    = 5
	defaultPostgresConnMaxLifetime = time.Hour
	defaultPostgresConnMaxIdleTime = 10 * time.Minute
)

func LoadPostgresConfig() (*PostgresConfig, error) {
	cfg := &PostgresConfig{
		Host:            strings.TrimSpace(os.Getenv("POSTGRES_HOST")),
		DBName:          strings.TrimSpace(os.Getenv("POSTGRES_DB")),
		User:            strings.TrimSpace(os.Getenv("POSTGRES_USER")),
		Password:        strings.TrimSpace(os.Getenv("POSTGRES_PASSWORD")),
		Port:            strings.TrimSpace(os.Getenv("POSTGRES_PORT")),
		MaxOpenConns:    getenvPositiveInt("POSTGRES_MAX_OPEN_CONNS", defaultPostgresMaxOpenConns),
		MaxIdleConns:    getenvPositiveInt("POSTGRES_MAX_IDLE_CONNS", defaultPostgresMaxIdleConns),
		ConnMaxLifetime: getenvPositiveDuration("POSTGRES_CONN_MAX_LIFETIME", defaultPostgresConnMaxLifetime),
		ConnMaxIdleTime: getenvPositiveDuration("POSTGRES_CONN_MAX_IDLE_TIME", defaultPostgresConnMaxIdleTime),
	}

	var missing []string
	if cfg.Host == "" {
		missing = append(missing, "POSTGRES_HOST")
	}
	if cfg.DBName == "" {
		missing = append(missing, "POSTGRES_DB")
	}
	if cfg.User == "" {
		missing = append(missing, "POSTGRES_USER")
	}
	if cfg.Password == "" {
		missing = append(missing, "POSTGRES_PASSWORD")
	}
	if cfg.Port == "" {
		missing = append(missing, "POSTGRES_PORT")
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}

	return cfg, nil
}

func LoadRedisConfig() (*RedisConfig, error) {
	cfg := &RedisConfig{
		Password: strings.TrimSpace(os.Getenv("REDIS_PASSWORD")),
	}

	if u := strings.TrimSpace(os.Getenv("REDIS_USERNAME")); u != "" {
		cfg.Username = u
	}

	addr := strings.TrimSpace(os.Getenv("REDIS_ADDR"))
	if addr != "" {
		cfg.Addr = addr
	} else {
		host := strings.TrimSpace(os.Getenv("REDIS_HOST"))
		if host == "" {
			host = "127.0.0.1"
		}
		port := strings.TrimSpace(os.Getenv("REDIS_PORT"))
		if port == "" {
			port = "6379"
		}
		cfg.Addr = host + ":" + port
	}

	if s := strings.TrimSpace(os.Getenv("REDIS_DB")); s != "" {
		db, err := strconv.Atoi(s)
		if err != nil {
			return nil, fmt.Errorf("REDIS_DB: %w", err)
		}
		if db < 0 {
			return nil, fmt.Errorf("REDIS_DB must be >= 0, got %d", db)
		}
		cfg.DB = db
	}

	dial, err := durationFromEnv("REDIS_DIAL_TIMEOUT", 5*time.Second)
	if err != nil {
		return nil, err
	}
	read, err := durationFromEnv("REDIS_READ_TIMEOUT", 3*time.Second)
	if err != nil {
		return nil, err
	}
	write, err := durationFromEnv("REDIS_WRITE_TIMEOUT", 3*time.Second)
	if err != nil {
		return nil, err
	}
	cfg.DialTimeout = dial
	cfg.ReadTimeout = read
	cfg.WriteTimeout = write

	if envTruthy("REDIS_TLS") {
		tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}
		if envTruthy("REDIS_TLS_INSECURE") {
			tlsCfg.InsecureSkipVerify = true
		}
		cfg.TLSConfig = tlsCfg
	}

	return cfg, nil
}

func LoadMongoConfig() (*MongoConfig, error) {
	uri := strings.TrimSpace(os.Getenv("MONGODB_URI"))
	if uri == "" {
		return nil, fmt.Errorf("missing required environment variable: MONGODB_URI")
	}
	return &MongoConfig{URI: uri}, nil
}

func LoadAllStartupConfigs() (*StartupConfigs, error) {
	var errs []error

	pgCfg, err := LoadPostgresConfig()
	if err != nil {
		errs = append(errs, fmt.Errorf("postgres: %w", err))
	}

	redisCfg, err := LoadRedisConfig()
	if err != nil {
		errs = append(errs, fmt.Errorf("redis: %w", err))
	}

	mongoCfg, err := LoadMongoConfig()
	if err != nil {
		errs = append(errs, fmt.Errorf("mongo: %w", err))
	}

	if len(errs) > 0 {
		var msg strings.Builder
		for i, e := range errs {
			if i > 0 {
				msg.WriteString("; ")
			}
			msg.WriteString(e.Error())
		}
		return nil, fmt.Errorf("config load failed: %s", msg.String())
	}

	return &StartupConfigs{
		Postgres: pgCfg,
		Redis:    redisCfg,
		Mongo:    mongoCfg,
	}, nil
}

func getenvPositiveInt(key string, def int) int {
	s := strings.TrimSpace(os.Getenv(key))
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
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
		return def
	}
	return d
}

func envTruthy(key string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func durationFromEnv(key string, defaultVal time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return defaultVal, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%s must be a Go duration (e.g. 5s): %w", key, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("%s must be positive, got %s", key, v)
	}
	return d, nil
}
