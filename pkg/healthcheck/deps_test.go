package healthcheck

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/mongo"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type fakePostgresConfig struct {
	maskedDSN string
}

func (f *fakePostgresConfig) MaskedDSN() string { return f.maskedDSN }

type fakeRedisConfig struct {
	addr string
}

func (f *fakeRedisConfig) DisplayAddr() string { return f.addr }

type fakeMongoConfig struct{}

type failingRedisPinger struct{ err error }

func (f *failingRedisPinger) Ping(ctx context.Context) *redis.StatusCmd {
	cmd := redis.NewStatusCmd(ctx)
	cmd.SetErr(f.err)
	return cmd
}

func TestCheckAllConfigs_NilConfigs(t *testing.T) {
	results := CheckAllConfigs(nil, nil, nil)
	assert.False(t, results.AllPassed())
	failed := results.Failed()
	assert.Len(t, failed, 3)
}

func TestCheckAllConfigs_AllValid(t *testing.T) {
	pgCfg := &fakePostgresConfig{maskedDSN: "postgres://u:***@host:5432/db"}
	redisCfg := &fakeRedisConfig{addr: "redis:6379"}
	mongoCfg := &fakeMongoConfig{}

	results := CheckAllConfigs(pgCfg, redisCfg, mongoCfg)
	assert.True(t, results.AllPassed())
}

func TestCheckPostgresConnection_NilDB(t *testing.T) {
	r := CheckPostgresConnection(context.Background(), nil)
	assert.False(t, r.Passed)
	assert.Equal(t, "connectivity", r.Phase)
	assert.Contains(t, r.Details, "nil")
}

func TestCheckPostgresConnection_ValidDB(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	assert.NoError(t, err)

	r := CheckPostgresConnection(context.Background(), db)
	assert.True(t, r.Passed)
	assert.Equal(t, "connectivity", r.Phase)
}

func TestCheckRedisConnection_NilClient(t *testing.T) {
	r := CheckRedisConnection(context.Background(), nil)
	assert.False(t, r.Passed)
	assert.Contains(t, r.Details, "nil")
}

func TestCheckRedisConnection_PingFails(t *testing.T) {
	client := &failingRedisPinger{err: errors.New("connection refused")}
	r := CheckRedisConnection(context.Background(), client)
	assert.False(t, r.Passed)
	assert.Contains(t, r.Details, "connection refused")
}

func TestCheckMongoConnection_NilCollection(t *testing.T) {
	r := CheckMongoConnection(context.Background(), nil)
	assert.False(t, r.Passed)
	assert.Contains(t, r.Details, "nil")
}

func TestCheckAllConnectivityWithTimeout_AllNil(t *testing.T) {
	results := CheckAllConnectivityWithTimeout(1*time.Second, nil, nil, nil)
	assert.False(t, results.AllPassed())
	assert.Len(t, results.Failed(), 3)
}

func TestFormatResults_ContainsPassAndFail(t *testing.T) {
	results := CheckResults{
		{Name: Postgres, Phase: "config", Passed: true, Details: "ok"},
		{Name: Redis, Phase: "connectivity", Passed: false, Details: "down"},
	}
	out := FormatResults(results)
	assert.Contains(t, out, "PASS")
	assert.Contains(t, out, "FAIL")
	assert.Contains(t, out, "PostgreSQL")
	assert.Contains(t, out, "Redis")
	assert.Contains(t, out, "[config]")
	assert.Contains(t, out, "[connectivity]")
}

func TestFormatFailed_OnlyFailedItems(t *testing.T) {
	results := CheckResults{
		{Name: Postgres, Phase: "config", Passed: true, Details: "ok"},
		{Name: Redis, Phase: "connectivity", Passed: false, Details: "down"},
	}
	out := FormatFailed(results)
	assert.NotContains(t, out, "PostgreSQL")
	assert.Contains(t, out, "Redis")
	assert.Contains(t, out, "down")
}

func TestFormatFailed_EmptyWhenAllPass(t *testing.T) {
	results := CheckResults{
		{Name: Postgres, Phase: "config", Passed: true, Details: "ok"},
	}
	out := FormatFailed(results)
	assert.Empty(t, out)
}

func TestCheckAllConnectivityWithTimeout_NilMongoClientThroughCollection(t *testing.T) {
	col := &mongo.Collection{}
	r := CheckMongoConnection(context.Background(), col)
	assert.False(t, r.Passed)
	assert.Contains(t, r.Details, "nil")
}
