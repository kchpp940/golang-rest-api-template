package healthcheck

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"gorm.io/gorm"
)

type DependencyName string

const (
	Postgres DependencyName = "PostgreSQL"
	Redis    DependencyName = "Redis"
	MongoDB  DependencyName = "MongoDB"
)

type CheckResult struct {
	Name    DependencyName
	Phase   string
	Passed  bool
	Details string
}

type CheckResults []CheckResult

func (r CheckResults) AllPassed() bool {
	for _, result := range r {
		if !result.Passed {
			return false
		}
	}
	return true
}

func (r CheckResults) Failed() CheckResults {
	var failed CheckResults
	for _, result := range r {
		if !result.Passed {
			failed = append(failed, result)
		}
	}
	return failed
}

type PostgresConfig interface {
	MaskedDSN() string
}

func CheckPostgresConfig(cfg PostgresConfig) CheckResult {
	if cfg == nil {
		return CheckResult{
			Name:    Postgres,
			Phase:   "config",
			Passed:  false,
			Details: "config is nil",
		}
	}
	return CheckResult{
		Name:    Postgres,
		Phase:   "config",
		Passed:  true,
		Details: fmt.Sprintf("config OK (%s)", cfg.MaskedDSN()),
	}
}

func CheckPostgresConnection(ctx context.Context, db *gorm.DB) CheckResult {
	if db == nil {
		return CheckResult{
			Name:    Postgres,
			Phase:   "connectivity",
			Passed:  false,
			Details: "database instance is nil",
		}
	}
	sqlDB, err := db.DB()
	if err != nil {
		return CheckResult{
			Name:    Postgres,
			Phase:   "connectivity",
			Passed:  false,
			Details: fmt.Sprintf("failed to get underlying sql.DB: %v", err),
		}
	}
	if err := sqlDB.PingContext(ctx); err != nil {
		return CheckResult{
			Name:    Postgres,
			Phase:   "connectivity",
			Passed:  false,
			Details: fmt.Sprintf("ping failed: %v", err),
		}
	}
	return CheckResult{
		Name:    Postgres,
		Phase:   "connectivity",
		Passed:  true,
		Details: "connection OK",
	}
}

type RedisConfig interface {
	DisplayAddr() string
}

type RedisPinger interface {
	Ping(ctx context.Context) *redis.StatusCmd
}

func CheckRedisConfig(cfg RedisConfig) CheckResult {
	if cfg == nil {
		return CheckResult{
			Name:    Redis,
			Phase:   "config",
			Passed:  false,
			Details: "config is nil",
		}
	}
	return CheckResult{
		Name:    Redis,
		Phase:   "config",
		Passed:  true,
		Details: fmt.Sprintf("config OK (addr=%s)", cfg.DisplayAddr()),
	}
}

func CheckRedisConnection(ctx context.Context, client RedisPinger) CheckResult {
	if client == nil {
		return CheckResult{
			Name:    Redis,
			Phase:   "connectivity",
			Passed:  false,
			Details: "redis client is nil",
		}
	}
	if err := client.Ping(ctx).Err(); err != nil {
		return CheckResult{
			Name:    Redis,
			Phase:   "connectivity",
			Passed:  false,
			Details: fmt.Sprintf("ping failed: %v", err),
		}
	}
	return CheckResult{
		Name:    Redis,
		Phase:   "connectivity",
		Passed:  true,
		Details: "connection OK",
	}
}

type MongoConfig interface {
}

func CheckMongoConfig(cfg MongoConfig) CheckResult {
	if cfg == nil {
		return CheckResult{
			Name:    MongoDB,
			Phase:   "config",
			Passed:  false,
			Details: "config is nil",
		}
	}
	return CheckResult{
		Name:    MongoDB,
		Phase:   "config",
		Passed:  true,
		Details: "config OK",
	}
}

func CheckMongoConnection(ctx context.Context, col *mongo.Collection) CheckResult {
	if col == nil {
		return CheckResult{
			Name:    MongoDB,
			Phase:   "connectivity",
			Passed:  false,
			Details: "mongo collection is nil",
		}
	}
	var client *mongo.Client
	func() {
		defer func() {
			if r := recover(); r != nil {
				client = nil
			}
		}()
		db := col.Database()
		if db != nil {
			client = db.Client()
		}
	}()
	if client == nil {
		return CheckResult{
			Name:    MongoDB,
			Phase:   "connectivity",
			Passed:  false,
			Details: "mongo client is nil",
		}
	}
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		return CheckResult{
			Name:    MongoDB,
			Phase:   "connectivity",
			Passed:  false,
			Details: fmt.Sprintf("ping failed: %v", err),
		}
	}
	return CheckResult{
		Name:    MongoDB,
		Phase:   "connectivity",
		Passed:  true,
		Details: "connection OK",
	}
}

func CheckAllConfigs(pgCfg PostgresConfig, redisCfg RedisConfig, mongoCfg MongoConfig) CheckResults {
	return CheckResults{
		CheckPostgresConfig(pgCfg),
		CheckRedisConfig(redisCfg),
		CheckMongoConfig(mongoCfg),
	}
}

func CheckAllConnectivity(ctx context.Context, db *gorm.DB, redisClient RedisPinger, mongoCol *mongo.Collection) CheckResults {
	return CheckResults{
		CheckPostgresConnection(ctx, db),
		CheckRedisConnection(ctx, redisClient),
		CheckMongoConnection(ctx, mongoCol),
	}
}

func CheckAllConnectivityWithTimeout(timeout time.Duration, db *gorm.DB, redisClient RedisPinger, mongoCol *mongo.Collection) CheckResults {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return CheckAllConnectivity(ctx, db, redisClient, mongoCol)
}

func FormatResults(results CheckResults) string {
	var b strings.Builder
	b.WriteString("\n=== Dependency Check Results ===\n")
	for _, r := range results {
		status := "PASS"
		if !r.Passed {
			status = "FAIL"
		}
		phase := ""
		if r.Phase != "" {
			phase = fmt.Sprintf(" [%s]", r.Phase)
		}
		b.WriteString(fmt.Sprintf("[%s] %s%s: %s\n", status, r.Name, phase, r.Details))
	}
	b.WriteString("=== End Dependency Check ===\n")
	return b.String()
}

func FormatFailed(results CheckResults) string {
	failed := results.Failed()
	if len(failed) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n*** Dependency Check Failed ***\n")
	for _, r := range failed {
		phase := ""
		if r.Phase != "" {
			phase = fmt.Sprintf(" [%s]", r.Phase)
		}
		b.WriteString(fmt.Sprintf("  - %s%s: %s\n", r.Name, phase, r.Details))
	}
	b.WriteString("*******************************\n")
	return b.String()
}
