package models

import "time"

// AuthSession menyimpan metadata yang ditampilkan kepada pemilik sesi.
type AuthSession struct {
	ID         string    `json:"session_id"`
	UserAgent  string    `json:"user_agent"`
	SourceIP   string    `json:"source_ip"`
	CreatedAt  time.Time `json:"created_at"`
	LastSeenAt time.Time `json:"last_seen_at"`
	ExpiresAt  time.Time `json:"expires_at"`
	Current    bool      `json:"current"`
}
