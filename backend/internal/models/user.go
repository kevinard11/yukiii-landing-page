package models

import (
	"errors"
	"time"
)

var ErrUserNotFound = errors.New("user tidak ditemukan")

type User struct {
	UserID    int64     `json:"user_id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	IsActive  bool      `json:"is_active"`
}

type UserCredentials struct {
	User         User
	PasswordHash string
}
