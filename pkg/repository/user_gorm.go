package repository

import (
	"errors"
	"fmt"
	"strings"

	"golang-rest-api-template/pkg/models"

	"gorm.io/gorm"
)

// GormUserStore implements UserPersistence using GORM.
type GormUserStore struct {
	db *gorm.DB
}

// NewGormUserStore returns a UserPersistence backed by db.
func NewGormUserStore(db *gorm.DB) *GormUserStore {
	return &GormUserStore{db: db}
}

func (s *GormUserStore) FindByUsername(username string) (*models.User, error) {
	normalized := models.NormalizeUsername(username)
	var u models.User
	if err := s.db.Where("normalized_username = ?", normalized).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *GormUserStore) Create(user *models.User) error {
	if user.NormalizedUsername == "" {
		return fmt.Errorf("%w: normalized_username must be set before save", ErrUserUsernameInvalid)
	}
	if user.NormalizedUsername != models.NormalizeUsername(user.NormalizedUsername) {
		return fmt.Errorf("%w: normalized_username must be properly normalized, got %q", ErrUserUsernameInvalid, user.NormalizedUsername)
	}
	err := s.db.Create(user).Error
	if err == nil {
		return nil
	}
	if isUsernameUniqueConstraintError(err) {
		return fmt.Errorf("%w: %v", ErrUserUsernameConflict, err)
	}
	return err
}

func isUsernameUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	s := strings.ToLower(err.Error())
	if strings.Contains(s, "unique constraint failed") {
		return true
	}
	return strings.Contains(s, "duplicate key") && strings.Contains(s, "unique")
}

// IsUserNotFound reports whether err is a missing-user lookup from GORM.
func IsUserNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
