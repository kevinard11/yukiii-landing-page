package models

import (
	"errors"
	"time"
)

var (
	ErrAccountLocked        = errors.New("akun terkunci")
	ErrAccountNotLocked     = errors.New("akun tidak sedang terkunci")
	ErrNotificationNotFound = errors.New("notifikasi tidak ditemukan")
)

// LoginSecurityPolicy merepresentasikan data login security kebijakan.
type LoginSecurityPolicy struct {
	MaxFailedAttempts    int       `json:"max_failed_attempts" example:"3"`
	FailureWindowMinutes int       `json:"failure_window_minutes" example:"1"`
	LockDurationMinutes  int       `json:"lock_duration_minutes" example:"5"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// AccountLoginState merepresentasikan data akun login status.
type AccountLoginState struct {
	FailedAttempts  int
	WindowStartedAt *time.Time
	IsLocked        bool
	LockedAt        *time.Time
	LockExpiresAt   *time.Time
}

// LoginFailureOutcome merepresentasikan data login failure outcome.
type LoginFailureOutcome struct {
	State                AccountLoginState
	MaxFailedAttempts    int
	FailureWindowMinutes int
}

// LockedAccount merepresentasikan data terkunci akun.
type LockedAccount struct {
	UserID         int64     `json:"user_id" example:"2"`
	Username       string    `json:"username" example:"ainaya"`
	FailedAttempts int       `json:"failed_attempts" example:"3"`
	LockedAt       time.Time `json:"locked_at"`
	LockExpiresAt  time.Time `json:"lock_expires_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Notification merepresentasikan data notifikasi.
type Notification struct {
	NotificationID  int64      `json:"notification_id" example:"1"`
	RecipientUserID int64      `json:"recipient_user_id" example:"2"`
	ActorUserID     *int64     `json:"actor_user_id,omitempty" example:"1"`
	RelatedUserID   *int64     `json:"related_user_id,omitempty" example:"4"`
	EventType       string     `json:"event_type" example:"account_locked"`
	Title           string     `json:"title" example:"Akun terkunci"`
	Message         string     `json:"message" example:"Akun Anda terkunci setelah melewati batas kegagalan login."`
	EntityType      *string    `json:"entity_type,omitempty" example:"user"`
	EntityID        *int64     `json:"entity_id,omitempty" example:"4"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	ReadAt          *time.Time `json:"read_at,omitempty"`
}

// NotificationList merepresentasikan data notifikasi list.
type NotificationList struct {
	Items  []Notification `json:"items"`
	Total  int64          `json:"total" example:"5"`
	Limit  int            `json:"limit" example:"50"`
	Offset int            `json:"offset" example:"0"`
}
