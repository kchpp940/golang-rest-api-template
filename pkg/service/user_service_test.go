package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"golang-rest-api-template/pkg/auth"
	"golang-rest-api-template/pkg/models"
	"golang-rest-api-template/pkg/repository"

	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// optionalStringFromJSON creates an OptionalString by unmarshaling JSON.
// Use for testing: pass "\"value\"" for string value, "null" for null, omit for not set.
func optionalStringFromJSON(t *testing.T, jsonStr string) models.OptionalString {
	t.Helper()
	var s models.OptionalString
	if jsonStr != "" {
		assert.NoError(t, json.Unmarshal([]byte(jsonStr), &s))
	}
	return s
}

// optionalString creates an OptionalString with a non-null value.
func optionalString(val string) models.OptionalString {
	return models.OptionalString{Value: val, IsSet: true, IsNull: false}
}

// optionalNull creates an OptionalString set to null.
func optionalNull() models.OptionalString {
	return models.OptionalString{Value: "", IsSet: true, IsNull: true}
}

type fakeUserStore struct {
	findFn          func(username string) (*models.User, error)
	findByEmailFn   func(email string) (*models.User, error)
	findByIDFn      func(id uint) (*models.User, error)
	createFn        func(user *models.User) error
	updateProfileFn func(id uint, displayName, email *string) error
}

func (f *fakeUserStore) FindByUsername(username string) (*models.User, error) {
	if f.findFn != nil {
		return f.findFn(username)
	}
	return nil, nil
}

func (f *fakeUserStore) FindByEmail(email string) (*models.User, error) {
	if f.findByEmailFn != nil {
		return f.findByEmailFn(email)
	}
	return nil, gorm.ErrRecordNotFound
}

func (f *fakeUserStore) FindByID(id uint) (*models.User, error) {
	if f.findByIDFn != nil {
		return f.findByIDFn(id)
	}
	return nil, nil
}

func (f *fakeUserStore) Create(user *models.User) error {
	if f.createFn != nil {
		return f.createFn(user)
	}
	return nil
}

func (f *fakeUserStore) UpdateProfile(id uint, displayName, email *string) error {
	if f.updateProfileFn != nil {
		return f.updateProfileFn(id, displayName, email)
	}
	return nil
}

func TestUserServiceLoginUserNotFound(t *testing.T) {
	store := &fakeUserStore{
		findFn: func(username string) (*models.User, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}
	svc := NewUserService(store)
	_, _, err := svc.Login(context.Background(), "nobody", "pw")
	assert.ErrorIs(t, err, ErrInvalidLogin)
}

func TestUserServiceLoginWrongPassword(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("right"), bcrypt.MinCost)
	assert.NoError(t, err)
	store := &fakeUserStore{
		findFn: func(username string) (*models.User, error) {
			return &models.User{Username: "u", Password: string(hash)}, nil
		},
	}
	svc := NewUserService(store)
	_, _, err = svc.Login(context.Background(), "u", "wrong")
	assert.ErrorIs(t, err, ErrInvalidLogin)
}

func TestUserServiceLoginDBError(t *testing.T) {
	dbErr := errors.New("connection refused")
	store := &fakeUserStore{
		findFn: func(username string) (*models.User, error) {
			return nil, dbErr
		},
	}
	svc := NewUserService(store)
	_, _, err := svc.Login(context.Background(), "u", "p")
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrLoginDB)
}

func TestUserServiceLoginSuccess(t *testing.T) {
	prev := auth.JWTSigningKey()
	t.Cleanup(func() { _ = auth.SetJWTSigningKey(prev) })
	assert.NoError(t, auth.SetJWTSigningKey(bytes.Repeat([]byte("s"), auth.MinJWTSecretKeyBytes)))

	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.MinCost)
	assert.NoError(t, err)
	store := &fakeUserStore{
		findFn: func(username string) (*models.User, error) {
			return &models.User{ID: 100, Username: "alice", Password: string(hash)}, nil
		},
	}
	svc := NewUserService(store)
	tok, user, err := svc.Login(context.Background(), "alice", "secret")
	assert.NoError(t, err)
	assert.NotEmpty(t, tok)
	assert.Equal(t, uint(100), user.ID)
	assert.Equal(t, "alice", user.Username)
}

func TestUserServiceRegisterConflictDuplicatedKey(t *testing.T) {
	store := &fakeUserStore{
		createFn: func(user *models.User) error {
			return fmt.Errorf("%w: %v", repository.ErrUserUsernameConflict, gorm.ErrDuplicatedKey)
		},
	}
	svc := NewUserService(store)
	_, err := svc.Register(context.Background(), "dup", "password123")
	assert.ErrorIs(t, err, ErrRegisterConflict)
}

func TestUserServiceRegisterSaveError(t *testing.T) {
	saveErr := errors.New("disk full")
	store := &fakeUserStore{
		createFn: func(user *models.User) error {
			return saveErr
		},
	}
	svc := NewUserService(store)
	_, err := svc.Register(context.Background(), "u", "password123")
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrRegisterSave)
}

func TestUserServiceGetProfileSuccess(t *testing.T) {
	store := &fakeUserStore{
		findByIDFn: func(id uint) (*models.User, error) {
			return &models.User{ID: 1, Username: "alice", DisplayName: "Alice"}, nil
		},
	}
	svc := NewUserService(store)
	user, err := svc.GetProfile(context.Background(), 1)
	assert.NoError(t, err)
	assert.Equal(t, uint(1), user.ID)
	assert.Equal(t, "alice", user.Username)
	assert.Equal(t, "Alice", user.DisplayName)
}

func TestUserServiceGetProfileNotFound(t *testing.T) {
	store := &fakeUserStore{
		findByIDFn: func(id uint) (*models.User, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}
	svc := NewUserService(store)
	_, err := svc.GetProfile(context.Background(), 999)
	assert.ErrorIs(t, err, ErrUserNotFound)
}

func TestUserServiceUpdateProfileSuccess(t *testing.T) {
	existingUser := &models.User{ID: 1, Username: "alice", DisplayName: "Old Name", Email: "old@example.com"}
	updatedUser := &models.User{ID: 1, Username: "alice", DisplayName: "New Name", Email: "new@example.com"}
	store := &fakeUserStore{
		findByIDFn: func(id uint) (*models.User, error) {
			return existingUser, nil
		},
		updateProfileFn: func(id uint, displayName, email *string) error {
			assert.Equal(t, uint(1), id)
			assert.NotNil(t, displayName)
			assert.Equal(t, "New Name", *displayName)
			assert.NotNil(t, email)
			assert.Equal(t, "new@example.com", *email)
			return nil
		},
	}
	store.findByIDFn = func(id uint) (*models.User, error) {
		return updatedUser, nil
	}
	svc := NewUserService(store)
	updated, err := svc.UpdateProfile(context.Background(), 1, optionalString("New Name"), optionalString("new@example.com"))
	assert.NoError(t, err)
	assert.Equal(t, "New Name", updated.DisplayName)
	assert.Equal(t, "new@example.com", updated.Email)
	assert.Equal(t, "alice", updated.Username)
}

func TestUserServiceUpdateProfileNotFound(t *testing.T) {
	store := &fakeUserStore{
		findByIDFn: func(id uint) (*models.User, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}
	svc := NewUserService(store)
	_, err := svc.UpdateProfile(context.Background(), 999, optionalString("Name"), optionalString("email@example.com"))
	assert.ErrorIs(t, err, ErrUserNotFound)
}

func TestUserServiceUpdateProfileEmailNormalization(t *testing.T) {
	existingUser := &models.User{ID: 1, Username: "alice", DisplayName: "Alice", Email: ""}
	updatedUser := &models.User{ID: 1, Username: "alice", DisplayName: "Alice", Email: "test@example.com"}
	store := &fakeUserStore{
		findByIDFn: func(id uint) (*models.User, error) {
			return existingUser, nil
		},
		updateProfileFn: func(id uint, displayName, email *string) error {
			assert.NotNil(t, email)
			assert.Equal(t, "test@example.com", *email)
			return nil
		},
	}
	store.findByIDFn = func(id uint) (*models.User, error) {
		return updatedUser, nil
	}
	svc := NewUserService(store)
	updated, err := svc.UpdateProfile(context.Background(), 1, models.OptionalString{}, optionalString("  Test@Example.COM  "))
	assert.NoError(t, err)
	assert.Equal(t, "test@example.com", updated.Email)
}

func TestUserServiceUpdateProfileEmailConflict(t *testing.T) {
	existingUser := &models.User{ID: 1, Username: "alice", DisplayName: "Alice", Email: ""}
	otherUser := &models.User{ID: 2, Username: "bob", DisplayName: "Bob", Email: "taken@example.com"}
	store := &fakeUserStore{
		findByIDFn: func(id uint) (*models.User, error) {
			return existingUser, nil
		},
		findByEmailFn: func(email string) (*models.User, error) {
			if email == "taken@example.com" {
				return otherUser, nil
			}
			return nil, gorm.ErrRecordNotFound
		},
	}
	svc := NewUserService(store)
	_, err := svc.UpdateProfile(context.Background(), 1, models.OptionalString{}, optionalString("taken@example.com"))
	assert.ErrorIs(t, err, ErrEmailConflict)
}

func TestUserServiceUpdateProfileEmailSameUser(t *testing.T) {
	existingUser := &models.User{ID: 1, Username: "alice", DisplayName: "Alice", Email: "alice@example.com"}
	store := &fakeUserStore{
		findByIDFn: func(id uint) (*models.User, error) {
			return existingUser, nil
		},
		findByEmailFn: func(email string) (*models.User, error) {
			if email == "alice@example.com" {
				return existingUser, nil
			}
			return nil, gorm.ErrRecordNotFound
		},
		updateProfileFn: func(id uint, displayName, email *string) error {
			return nil
		},
	}
	svc := NewUserService(store)
	_, err := svc.UpdateProfile(context.Background(), 1, optionalString("Alice Updated"), optionalString("alice@example.com"))
	assert.NoError(t, err)
}

func TestUserServiceUpdateProfileEmptyStringClearsEmail(t *testing.T) {
	existingUser := &models.User{ID: 1, Username: "alice", DisplayName: "Alice", Email: "old@example.com"}
	updatedUser := &models.User{ID: 1, Username: "alice", DisplayName: "Alice", Email: ""}
	store := &fakeUserStore{
		findByIDFn: func(id uint) (*models.User, error) {
			return existingUser, nil
		},
		updateProfileFn: func(id uint, displayName, email *string) error {
			assert.NotNil(t, email)
			assert.Equal(t, "", *email)
			return nil
		},
	}
	store.findByIDFn = func(id uint) (*models.User, error) {
		return updatedUser, nil
	}
	svc := NewUserService(store)
	updated, err := svc.UpdateProfile(context.Background(), 1, models.OptionalString{}, optionalString(""))
	assert.NoError(t, err)
	assert.Equal(t, "", updated.Email)
}

func TestUserServiceUpdateProfileNullClearsEmail(t *testing.T) {
	existingUser := &models.User{ID: 1, Username: "alice", DisplayName: "Alice", Email: "old@example.com"}
	updatedUser := &models.User{ID: 1, Username: "alice", DisplayName: "Alice", Email: ""}
	store := &fakeUserStore{
		findByIDFn: func(id uint) (*models.User, error) {
			return existingUser, nil
		},
		updateProfileFn: func(id uint, displayName, email *string) error {
			assert.NotNil(t, email)
			assert.Equal(t, "", *email)
			return nil
		},
	}
	store.findByIDFn = func(id uint) (*models.User, error) {
		return updatedUser, nil
	}
	svc := NewUserService(store)
	updated, err := svc.UpdateProfile(context.Background(), 1, models.OptionalString{}, optionalNull())
	assert.NoError(t, err)
	assert.Equal(t, "", updated.Email)
}

func TestUserServiceUpdateProfileNullClearsDisplayName(t *testing.T) {
	existingUser := &models.User{ID: 1, Username: "alice", DisplayName: "Old Name", Email: "old@example.com"}
	updatedUser := &models.User{ID: 1, Username: "alice", DisplayName: "", Email: "old@example.com"}
	store := &fakeUserStore{
		findByIDFn: func(id uint) (*models.User, error) {
			return existingUser, nil
		},
		updateProfileFn: func(id uint, displayName, email *string) error {
			assert.NotNil(t, displayName)
			assert.Equal(t, "", *displayName)
			assert.Nil(t, email)
			return nil
		},
	}
	store.findByIDFn = func(id uint) (*models.User, error) {
		return updatedUser, nil
	}
	svc := NewUserService(store)
	updated, err := svc.UpdateProfile(context.Background(), 1, optionalNull(), models.OptionalString{})
	assert.NoError(t, err)
	assert.Equal(t, "", updated.DisplayName)
	assert.Equal(t, "old@example.com", updated.Email)
}

func TestUserServiceUpdateProfileEmptyUpdateRejected(t *testing.T) {
	store := &fakeUserStore{}
	svc := NewUserService(store)
	_, err := svc.UpdateProfile(context.Background(), 1, models.OptionalString{}, models.OptionalString{})
	assert.ErrorIs(t, err, ErrEmptyUpdate)
}

func TestUserServiceUpdateProfileOnlyDisplayName(t *testing.T) {
	existingUser := &models.User{ID: 1, Username: "alice", DisplayName: "Old", Email: "old@example.com"}
	updatedUser := &models.User{ID: 1, Username: "alice", DisplayName: "New Display", Email: "old@example.com"}
	store := &fakeUserStore{
		findByIDFn: func(id uint) (*models.User, error) {
			return existingUser, nil
		},
		updateProfileFn: func(id uint, displayName, email *string) error {
			assert.NotNil(t, displayName)
			assert.Equal(t, "New Display", *displayName)
			assert.Nil(t, email, "email should be nil (not modified)")
			return nil
		},
	}
	store.findByIDFn = func(id uint) (*models.User, error) {
		return updatedUser, nil
	}
	svc := NewUserService(store)
	updated, err := svc.UpdateProfile(context.Background(), 1, optionalString("New Display"), models.OptionalString{})
	assert.NoError(t, err)
	assert.Equal(t, "New Display", updated.DisplayName)
	assert.Equal(t, "old@example.com", updated.Email)
}

func TestUserServiceUpdateProfileOnlyEmail(t *testing.T) {
	existingUser := &models.User{ID: 1, Username: "alice", DisplayName: "Alice", Email: "old@example.com"}
	updatedUser := &models.User{ID: 1, Username: "alice", DisplayName: "Alice", Email: "new@example.com"}
	store := &fakeUserStore{
		findByIDFn: func(id uint) (*models.User, error) {
			return existingUser, nil
		},
		updateProfileFn: func(id uint, displayName, email *string) error {
			assert.Nil(t, displayName, "displayName should be nil (not modified)")
			assert.NotNil(t, email)
			assert.Equal(t, "new@example.com", *email)
			return nil
		},
	}
	store.findByIDFn = func(id uint) (*models.User, error) {
		return updatedUser, nil
	}
	svc := NewUserService(store)
	updated, err := svc.UpdateProfile(context.Background(), 1, models.OptionalString{}, optionalString("new@example.com"))
	assert.NoError(t, err)
	assert.Equal(t, "Alice", updated.DisplayName)
	assert.Equal(t, "new@example.com", updated.Email)
}

func TestOptionalStringUnmarshal(t *testing.T) {
	tests := []struct {
		name     string
		json     string
		wantSet  bool
		wantNull bool
		wantVal  string
	}{
		{"string value", `"hello"`, true, false, "hello"},
		{"empty string", `""`, true, false, ""},
		{"null", `null`, true, true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var s models.OptionalString
			err := json.Unmarshal([]byte(tt.json), &s)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantSet, s.IsSet)
			assert.Equal(t, tt.wantNull, s.IsNull)
			assert.Equal(t, tt.wantVal, s.Value)
			assert.Equal(t, tt.wantSet, s.IsPresent())
			assert.Equal(t, tt.wantSet, s.ShouldUpdate())
		})
	}
}

func TestOptionalStringNotSet(t *testing.T) {
	var s models.OptionalString
	assert.False(t, s.IsSet)
	assert.False(t, s.IsNull)
	assert.Equal(t, "", s.Value)
	assert.False(t, s.IsPresent())
	assert.False(t, s.ShouldUpdate())
}

func TestOptionalStringGetUpdateValue(t *testing.T) {
	tests := []struct {
		name     string
		input    models.OptionalString
		expected string
	}{
		{"value", optionalString("hello"), "hello"},
		{"empty string", optionalString(""), ""},
		{"null", optionalNull(), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.input.GetUpdateValue())
		})
	}
}

func TestNormalizeEmail(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"  Test@Example.COM  ", "test@example.com"},
		{"TEST@EXAMPLE.COM", "test@example.com"},
		{"test@example.com", "test@example.com"},
		{"  ", ""},
		{"", ""},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := normalizeEmail(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}
