package models

import (
	"strings"
	"time"
)

func NormalizeUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

type LoginUser struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginTokenBody is the "data" object returned by POST /login on success.
type LoginTokenBody struct {
	Token string `json:"token"`
}

// RegisterSuccessBody is the "data" object returned by POST /register on success.
type RegisterSuccessBody struct {
	Message string `json:"message"`
}

type User struct {
	ID                uint      `json:"id" gorm:"primary_key"`
	Username          string    `json:"username"`
	NormalizedUsername string   `json:"-" gorm:"column:normalized_username;uniqueIndex"`
	Password          string    `json:"-"`
	CreatedAt         time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt         time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
