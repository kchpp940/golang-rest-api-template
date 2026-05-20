package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"golang-rest-api-template/pkg/auth"
	"golang-rest-api-template/pkg/models"
	"golang-rest-api-template/pkg/repository"

	"golang.org/x/crypto/bcrypt"
)

// Sentinel errors for login / registration / profile.
var (
	ErrInvalidLogin     = errors.New("service: invalid username or password")
	ErrLoginDB          = errors.New("service: login database error")
	ErrTokenGenerate    = errors.New("service: token generation failed")
	ErrRegisterConflict = errors.New("service: username already taken")
	ErrRegisterHash     = errors.New("service: password hash failed")
	ErrRegisterSave     = errors.New("service: could not save user")
	ErrUserNotFound     = errors.New("service: user not found")
	ErrProfileDB        = errors.New("service: profile database error")
	ErrProfileUpdate    = errors.New("service: profile update failed")
	ErrEmailConflict    = errors.New("service: email already taken")
	ErrEmptyUpdate      = errors.New("service: no fields provided for update")
)

// UserService handles authentication use-cases without Gin.
type UserService struct {
	users repository.UserPersistence
}

// NewUserService constructs a UserService.
func NewUserService(users repository.UserPersistence) *UserService {
	return &UserService{users: users}
}

// Login validates credentials and returns a JWT token string and user info.
func (s *UserService) Login(_ context.Context, username, password string) (token string, user models.UserResponse, err error) {
	dbUser, err := s.users.FindByUsername(username)
	if err != nil {
		if repository.IsUserNotFound(err) {
			return "", models.UserResponse{}, ErrInvalidLogin
		}
		return "", models.UserResponse{}, fmtError(ErrLoginDB, err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(dbUser.Password), []byte(password)); err != nil {
		return "", models.UserResponse{}, ErrInvalidLogin
	}
	tok, err := auth.GenerateToken(dbUser.Username, dbUser.ID)
	if err != nil {
		return "", models.UserResponse{}, fmtError(ErrTokenGenerate, err)
	}
	return tok, dbUser.ToUserResponse(), nil
}

// Register creates a new user account and returns the created user.
func (s *UserService) Register(_ context.Context, username, password string) (models.UserResponse, error) {
	hashedPassword, err := auth.HashPassword(password)
	if err != nil {
		return models.UserResponse{}, fmtError(ErrRegisterHash, err)
	}
	newUser := &models.User{Username: username, DisplayName: username, Password: hashedPassword}
	if err := s.users.Create(newUser); err != nil {
		if errors.Is(err, repository.ErrUserUsernameConflict) {
			return models.UserResponse{}, ErrRegisterConflict
		}
		return models.UserResponse{}, fmtError(ErrRegisterSave, err)
	}
	return newUser.ToUserResponse(), nil
}

// GetProfile retrieves a user's profile by ID.
func (s *UserService) GetProfile(_ context.Context, userID uint) (models.UserResponse, error) {
	dbUser, err := s.users.FindByID(userID)
	if err != nil {
		if repository.IsUserNotFound(err) {
			return models.UserResponse{}, ErrUserNotFound
		}
		return models.UserResponse{}, fmtError(ErrProfileDB, err)
	}
	return dbUser.ToUserResponse(), nil
}

// UpdateProfile updates a user's display name and email.
// Uses OptionalString to distinguish between:
// - Field not provided (IsSet = false): not modified
// - Field set to null (IsSet = true, IsNull = true): clears the field
// - Field set to empty string (IsSet = true, Value = ""): clears the field
// - Field set to value (IsSet = true, Value = "..."): updates to the value
// If neither field is provided (both not set), returns ErrEmptyUpdate.
// Email is normalized (trim + lowercase) before saving.
// Email uniqueness is enforced against other users.
func (s *UserService) UpdateProfile(_ context.Context, userID uint, displayName, email models.OptionalString) (models.UserResponse, error) {
	if !displayName.IsSet && !email.IsSet {
		return models.UserResponse{}, ErrEmptyUpdate
	}

	_, err := s.users.FindByID(userID)
	if err != nil {
		if repository.IsUserNotFound(err) {
			return models.UserResponse{}, ErrUserNotFound
		}
		return models.UserResponse{}, fmtError(ErrProfileDB, err)
	}

	var updateDisplayName *string
	if displayName.IsSet {
		val := displayName.GetUpdateValue()
		updateDisplayName = &val
	}

	var updateEmail *string
	if email.IsSet {
		normalized := normalizeEmail(email.GetUpdateValue())
		updateEmail = &normalized

		if normalized != "" {
			existing, err := s.users.FindByEmail(normalized)
			if err != nil && !repository.IsUserNotFound(err) {
				return models.UserResponse{}, fmtError(ErrProfileDB, err)
			}
			if existing != nil && existing.ID != userID {
				return models.UserResponse{}, ErrEmailConflict
			}
		}
	}

	if err := s.users.UpdateProfile(userID, updateDisplayName, updateEmail); err != nil {
		if errors.Is(err, repository.ErrUserEmailConflict) {
			return models.UserResponse{}, ErrEmailConflict
		}
		return models.UserResponse{}, fmtError(ErrProfileUpdate, err)
	}

	updated, err := s.users.FindByID(userID)
	if err != nil {
		return models.UserResponse{}, fmtError(ErrProfileDB, err)
	}
	return updated.ToUserResponse(), nil
}

// normalizeEmail trims whitespace and converts email.
// Empty string after trimming returns empty string (clear email).
func normalizeEmail(email string) string {
	trimmed := strings.TrimSpace(email)
	if trimmed == "" {
		return ""
	}
	return strings.ToLower(trimmed)
}

func fmtError(sentinel error, cause error) error {
	return fmt.Errorf("%w: %v", sentinel, cause)
}
