package api

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/models"
)

// auditLogService menetapkan use case audit log untuk middleware dan endpoint pembaca.
type auditLogService interface {
	Record(context.Context, models.AuditEvent) error
	List(context.Context, models.AuditLogFilter) (models.AuditLogList, error)
}

// AuditLogHandler menyediakan endpoint baca audit yang hanya dapat dipakai admin.
type AuditLogHandler struct{ logs auditLogService }

// NewAuditLogHandler membuat handler audit log.
func NewAuditLogHandler(logs auditLogService) *AuditLogHandler {
	return &AuditLogHandler{logs: logs}
}

// List menampilkan metadata aktivitas dengan filter dan pagination untuk admin.
// @Summary List audit activity (admin only)
// @Description Shows request metadata such as actor, action, route, source IP, status, and related resource. Request bodies, passwords, tokens, and cookies are never included.
// @Tags Audit
// @Produce json
// @Security BearerAuth
// @Param user_id query int false "Filter by actor user ID"
// @Param actor query string false "Filter by username or failed-login identifier"
// @Param ip query string false "Filter by exact source IP address"
// @Param action query string false "Filter by action: login, logout, signup, read, create, update, delete, restore, change_password, request_password_reset, reset_password"
// @Param status query int false "Filter by HTTP status code"
// @Param from query string false "Start time in RFC3339 format"
// @Param to query string false "End time in RFC3339 format"
// @Param limit query int false "Page size (1-100; default 50)"
// @Param offset query int false "Number of records to skip"
// @Success 200 {object} models.AuditLogList
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /audit-logs [get]
func (h *AuditLogHandler) List(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return
	}
	if principal.Role.RoleName != "admin" {
		writeJSON(w, http.StatusForbidden, ErrorResponse{Error: "Hanya admin yang dapat melihat audit log"})
		return
	}
	filter, err := parseAuditLogFilter(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Filter audit log tidak valid"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	result, err := h.logs.List(ctx, filter)
	if err != nil {
		if errors.Is(err, business.ErrInvalidAuditLogFilter) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Filter audit log tidak valid"})
			return
		}
		log.Printf("Gagal mengambil audit log admin %d: %v", principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengambil audit log"})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// parseAuditLogFilter mengurai parameter query dan meneruskan batas bisnis ke service.
func parseAuditLogFilter(r *http.Request) (models.AuditLogFilter, error) {
	query := r.URL.Query()
	filter := models.AuditLogFilter{Actor: strings.TrimSpace(query.Get("actor")), SourceIP: strings.TrimSpace(query.Get("ip")), Action: strings.TrimSpace(query.Get("action")), Limit: 50}
	if filter.SourceIP != "" && net.ParseIP(filter.SourceIP) == nil {
		return models.AuditLogFilter{}, errors.New("alamat IP tidak valid")
	}
	if value := strings.TrimSpace(query.Get("user_id")); value != "" {
		userID, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return models.AuditLogFilter{}, err
		}
		filter.UserID = &userID
	}
	if value := strings.TrimSpace(query.Get("status")); value != "" {
		status, err := strconv.Atoi(value)
		if err != nil {
			return models.AuditLogFilter{}, err
		}
		filter.Status = &status
	}
	var err error
	if filter.From, err = business.ParseAuditTime(query.Get("from")); err != nil {
		return models.AuditLogFilter{}, err
	}
	if filter.To, err = business.ParseAuditTime(query.Get("to")); err != nil {
		return models.AuditLogFilter{}, err
	}
	if value := strings.TrimSpace(query.Get("limit")); value != "" {
		filter.Limit, err = strconv.Atoi(value)
		if err != nil {
			return models.AuditLogFilter{}, err
		}
	}
	if value := strings.TrimSpace(query.Get("offset")); value != "" {
		filter.Offset, err = strconv.Atoi(value)
		if err != nil {
			return models.AuditLogFilter{}, err
		}
	}
	return filter, nil
}
