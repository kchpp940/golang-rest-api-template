package models

import (
	"bytes"
	"encoding/json"
	"time"
)

// OptionalString represents a string field that can distinguish between:
// - Field not provided (IsSet = false)
// - Field provided as null (IsSet = true, IsNull = true)
// - Field provided as empty string (IsSet = true, IsNull = false, Value = "")
// - Field provided with a value (IsSet = true, IsNull = false, Value = "...")
type OptionalString struct {
	Value  string
	IsSet  bool
	IsNull bool
}

// UnmarshalJSON implements json.Unmarshaler to track field presence and null values.
func (o *OptionalString) UnmarshalJSON(data []byte) error {
	o.IsSet = true
	if bytes.Equal(data, []byte("null")) {
		o.IsNull = true
		o.Value = ""
		return nil
	}
	o.IsNull = false
	return json.Unmarshal(data, &o.Value)
}

// IsPresent returns true if the field was explicitly provided in the JSON (not omitted).
func (o OptionalString) IsPresent() bool {
	return o.IsSet
}

// ShouldUpdate returns true if the field was provided and should trigger a database update.
// Both null and non-null values trigger an update; only omitted fields are skipped.
func (o OptionalString) ShouldUpdate() bool {
	return o.IsSet
}

// GetUpdateValue returns the value to use for database updates.
// Null values map to empty string (clear the field), non-null values return the actual value.
func (o OptionalString) GetUpdateValue() string {
	if o.IsNull {
		return ""
	}
	return o.Value
}

type LoginUser struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// UserResponse is the unified user information structure returned by
// login, registration, and profile endpoints.
type UserResponse struct {
	ID          uint      `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	Email       string    `json:"email"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// LoginResponse is the "data" object returned by POST /login on success.
type LoginResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

// RegisterResponse is the "data" object returned by POST /register on success.
type RegisterResponse struct {
	Message string       `json:"message"`
	User    UserResponse `json:"user"`
}

// UpdateProfileRequest is the request body for updating user profile.
// - Field omitted: not modified
// - Field set to null: clears the field (sets to empty string)
// - Field set to "": clears the field
// - Field set to value: updates to the value
type UpdateProfileRequest struct {
	DisplayName OptionalString `json:"display_name"`
	Email       OptionalString `json:"email"`
}

type User struct {
	ID          uint      `json:"id" gorm:"primary_key"`
	Username    string    `json:"username" gorm:"unique"`
	DisplayName string    `json:"display_name"`
	Email       string    `json:"email"`
	Password    string    `json:"-"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// ToUserResponse converts a User model to a UserResponse DTO.
func (u *User) ToUserResponse() UserResponse {
	return UserResponse{
		ID:          u.ID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		Email:       u.Email,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
	}
}
