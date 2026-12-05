package business

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/starter/backend/internal/models"
)

var ErrInvalidAuditLogFilter = errors.New("filter audit log tidak valid")

// auditLogRepository menetapkan operasi baca dan tulis yang diperlukan service audit.
type auditLogRepository interface {
	Record(context.Context, models.AuditEvent) error
	List(context.Context, models.AuditLogFilter) (models.AuditLogList, error)
}

// AuditLogService membatasi parameter pencarian dan meneruskan pencatatan ke repository.
type AuditLogService struct{ logs auditLogRepository }

// NewAuditLogService membuat service audit log.
func NewAuditLogService(logs auditLogRepository) *AuditLogService {
	return &AuditLogService{logs: logs}
}

// Record menulis event aktivitas yang telah disusun middleware.
func (s *AuditLogService) Record(ctx context.Context, event models.AuditEvent) error {
	if event.Action == "" || event.HTTPMethod == "" || event.RequestPath == "" ||
		event.ResponseStatus < 100 || event.ResponseStatus > 599 || event.SourceIP == "" {
		return ErrInvalidAuditLogFilter
	}
	if event.Outcome != "success" && event.Outcome != "failure" {
		return ErrInvalidAuditLogFilter
	}
	if err := s.logs.Record(ctx, event); err != nil {
		return fmt.Errorf("record audit event: %w", err)
	}
	return nil
}

// List mengambil aktivitas sesuai filter admin setelah memvalidasi batas pencarian.
func (s *AuditLogService) List(ctx context.Context, filter models.AuditLogFilter) (models.AuditLogList, error) {
	filter.Actor = strings.TrimSpace(filter.Actor)
	filter.SourceIP = strings.TrimSpace(filter.SourceIP)
	filter.Action = strings.TrimSpace(filter.Action)
	if filter.Limit < 1 || filter.Limit > 100 || filter.Offset < 0 || utf8.RuneCountInString(filter.Actor) > 160 || utf8.RuneCountInString(filter.SourceIP) > 45 {
		return models.AuditLogList{}, ErrInvalidAuditLogFilter
	}
	if filter.UserID != nil && *filter.UserID <= 0 {
		return models.AuditLogList{}, ErrInvalidAuditLogFilter
	}
	if filter.Action != "" && !validAuditAction(filter.Action) {
		return models.AuditLogList{}, ErrInvalidAuditLogFilter
	}
	if filter.Status != nil && (*filter.Status < 100 || *filter.Status > 599) {
		return models.AuditLogList{}, ErrInvalidAuditLogFilter
	}
	if filter.From != nil && filter.To != nil && filter.From.After(*filter.To) {
		return models.AuditLogList{}, ErrInvalidAuditLogFilter
	}
	if filter.From != nil {
		from := filter.From.UTC()
		filter.From = &from
	}
	if filter.To != nil {
		to := filter.To.UTC()
		filter.To = &to
	}
	result, err := s.logs.List(ctx, filter)
	if err != nil {
		return models.AuditLogList{}, fmt.Errorf("list audit logs: %w", err)
	}
	if result.Items == nil {
		result.Items = []models.AuditLog{}
	}
	return result, nil
}

// validAuditAction menerima aksi yang dihasilkan middleware dan dipakai filter UI.
func validAuditAction(action string) bool {
	switch action {
	case "login", "logout", "signup", "read", "create", "update", "delete", "restore",
		"change_password", "request_password_reset", "reset_password", "revoke_session", "revoke_all_sessions":
		return true
	default:
		return false
	}
}

// ParseAuditTime parses RFC3339 query values for audit date filters.
func ParseAuditTime(value string) (*time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, ErrInvalidAuditLogFilter
	}
	return &parsed, nil
}
