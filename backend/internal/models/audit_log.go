package models

import "time"

// AuditEvent menyimpan metadata aman yang ditangkap middleware setelah request selesai.
type AuditEvent struct {
	OccurredAt      time.Time
	ActorUserID     *int64
	ActorUsername   string
	ActorIdentifier string
	Action          string
	HTTPMethod      string
	RequestPath     string
	EntityType      string
	EntityID        *int64
	SourceIP        string
	ResponseStatus  int
	Outcome         string
}

// AuditLog adalah satu baris riwayat aktivitas yang boleh dibaca admin.
type AuditLog struct {
	AuditLogID      int64     `json:"audit_log_id" example:"108"`
	OccurredAt      time.Time `json:"occurred_at"`
	ActorUserID     *int64    `json:"actor_user_id,omitempty" example:"7"`
	ActorUsername   string    `json:"actor_username,omitempty" example:"kevin"`
	ActorIdentifier string    `json:"actor_identifier,omitempty" example:"kevin@example.com"`
	Action          string    `json:"action" example:"update"`
	HTTPMethod      string    `json:"http_method" example:"PATCH"`
	RequestPath     string    `json:"request_path" example:"/todos/12"`
	EntityType      string    `json:"entity_type,omitempty" example:"todos"`
	EntityID        *int64    `json:"entity_id,omitempty" example:"12"`
	SourceIP        string    `json:"source_ip" example:"127.0.0.1"`
	ResponseStatus  int       `json:"response_status" example:"200"`
	Outcome         string    `json:"outcome" example:"success"`
}

// AuditLogFilter berisi filter pencarian audit log yang digunakan admin.
type AuditLogFilter struct {
	UserID   *int64
	Actor    string
	SourceIP string
	Action   string
	Status   *int
	From     *time.Time
	To       *time.Time
	Limit    int
	Offset   int
}

// AuditLogList membungkus hasil audit dengan informasi pagination.
type AuditLogList struct {
	Items  []AuditLog `json:"items"`
	Total  int64      `json:"total"`
	Limit  int        `json:"limit"`
	Offset int        `json:"offset"`
}
