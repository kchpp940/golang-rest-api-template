package repository

import (
	"errors"
	"path/filepath"
	"testing"

	"golang-rest-api-template/pkg/auth"
	"golang-rest-api-template/pkg/models"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func testUserDB(t *testing.T) *gorm.DB {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.sqlite")
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	if !assert.NoError(t, db.AutoMigrate(&models.User{})) {
		t.FailNow()
	}
	return db
}

func TestGormUserStoreFindByUsername(t *testing.T) {
	db := testUserDB(t)
	s := NewGormUserStore(db)

	hash, err := auth.HashPassword("secret")
	if !assert.NoError(t, err) {
		return
	}
	assert.NoError(t, s.Create(&models.User{Username: "alice", NormalizedUsername: "alice", Password: hash}))

	u, err := s.FindByUsername("alice")
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, "alice", u.Username)
}

func TestGormUserStoreFindByUsernameCaseAndWhitespaceInsensitive(t *testing.T) {
	db := testUserDB(t)
	s := NewGormUserStore(db)

	hash, err := auth.HashPassword("secret")
	if !assert.NoError(t, err) {
		return
	}
	assert.NoError(t, s.Create(&models.User{Username: "alice", NormalizedUsername: "alice", Password: hash}))

	findInputs := []string{"Alice", "ALICE", " alice", "alice ", " Alice "}
	for _, input := range findInputs {
		t.Run("find by '"+input+"'", func(t *testing.T) {
			u, err := s.FindByUsername(input)
			if !assert.NoError(t, err) {
				return
			}
			assert.Equal(t, "alice", u.Username)
		})
	}
}

func TestGormUserStoreCreateRejectsMissingNormalizedUsername(t *testing.T) {
	db := testUserDB(t)
	s := NewGormUserStore(db)

	hash, err := auth.HashPassword("secret")
	if !assert.NoError(t, err) {
		return
	}

	err = s.Create(&models.User{Username: "alice", Password: hash})
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrUserUsernameInvalid)

	err = s.Create(&models.User{Username: "alice", NormalizedUsername: "", Password: hash})
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrUserUsernameInvalid)

	assert.NoError(t, s.Create(&models.User{Username: "alice", NormalizedUsername: "alice", Password: hash}))
}

func TestGormUserStoreCreateRejectsUnnormalizedNormalizedUsername(t *testing.T) {
	db := testUserDB(t)
	s := NewGormUserStore(db)

	hash, err := auth.HashPassword("secret")
	if !assert.NoError(t, err) {
		return
	}

	badInputs := []string{"Alice", " alice", "alice ", " Alice "}
	for _, input := range badInputs {
		t.Run("reject normalized_username='"+input+"'", func(t *testing.T) {
			err := s.Create(&models.User{Username: "alice", NormalizedUsername: input, Password: hash})
			assert.Error(t, err)
			assert.ErrorIs(t, err, ErrUserUsernameInvalid)
		})
	}
}

func TestGormUserStoreFindByUsernameNotFound(t *testing.T) {
	db := testUserDB(t)
	s := NewGormUserStore(db)

	_, err := s.FindByUsername("nobody")
	assert.Error(t, err)
	assert.True(t, IsUserNotFound(err))
}

func TestGormUserStoreCreateDuplicateUsername(t *testing.T) {
	db := testUserDB(t)
	s := NewGormUserStore(db)

	hash, err := auth.HashPassword("p")
	if !assert.NoError(t, err) {
		return
	}
	assert.NoError(t, s.Create(&models.User{Username: "dup", NormalizedUsername: "dup", Password: hash}))

	err = s.Create(&models.User{Username: "dup", NormalizedUsername: "dup", Password: hash})
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrUserUsernameConflict)
}

func TestIsUsernameUniqueConstraintError(t *testing.T) {
	t.Parallel()
	assert.True(t, isUsernameUniqueConstraintError(gorm.ErrDuplicatedKey))
	assert.True(t, isUsernameUniqueConstraintError(errors.New("UNIQUE constraint failed: users.username")))
	assert.True(t, isUsernameUniqueConstraintError(errors.New(`duplicate key value violates unique constraint "users_username_key"`)))
	assert.False(t, isUsernameUniqueConstraintError(nil))
	assert.False(t, isUsernameUniqueConstraintError(errors.New("connection reset")))
}
