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
	var u models.User
	if err := s.db.Where("username = ?", username).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *GormUserStore) FindByEmail(email string) (*models.User, error) {
	var u models.User
	if err := s.db.Where("email = ?", email).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *GormUserStore) FindByID(id uint) (*models.User, error) {
	var u models.User
	if err := s.db.First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *GormUserStore) Create(user *models.User) error {
	err := s.db.Create(user).Error
	if err == nil {
		return nil
	}
	if isUsernameUniqueConstraintError(err) {
		return fmt.Errorf("%w: %v", ErrUserUsernameConflict, err)
	}
	if isEmailUniqueConstraintError(err) {
		return fmt.Errorf("%w: %v", ErrUserEmailConflict, err)
	}
	return err
}

// UpdateProfile safely updates only display_name and email fields for a user.
// Nil pointer means field not provided (not modified); non-nil pointer updates the field
// (empty string clears the field). This intentionally prevents accidental overwrites
// of username, password, or timestamps.
func (s *GormUserStore) UpdateProfile(id uint, displayName, email *string) error {
	updates := make(map[string]interface{})
	if displayName != nil {
		updates["display_name"] = *displayName
	}
	if email != nil {
		updates["email"] = *email
	}
	if len(updates) == 0 {
		return nil
	}
	err := s.db.Model(&models.User{}).Where("id = ?", id).Updates(updates).Error
	if err != nil {
		if isEmailUniqueConstraintError(err) {
			return fmt.Errorf("%w: %v", ErrUserEmailConflict, err)
		}
		return err
	}
	return nil
}

func isUsernameUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	s := strings.ToLower(err.Error())
	if strings.Contains(s, "unique constraint failed") && strings.Contains(s, "username") {
		return true
	}
	return strings.Contains(s, "duplicate key") && strings.Contains(s, "unique") && strings.Contains(s, "username")
}

func isEmailUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		s := strings.ToLower(err.Error())
		return strings.Contains(s, "email")
	}
	s := strings.ToLower(err.Error())
	if strings.Contains(s, "unique constraint failed") && strings.Contains(s, "email") {
		return true
	}
	return strings.Contains(s, "duplicate key") && strings.Contains(s, "unique") && strings.Contains(s, "email")
}

// IsUserNotFound reports whether err is a missing-user lookup from GORM.
func IsUserNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
