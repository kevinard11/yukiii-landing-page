package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/models"
)

// notificationService menetapkan operasi business yang digunakan handler HTTP.
type notificationService interface {
	List(ctx context.Context, userID int64, unreadOnly bool, limit, offset int) (models.NotificationList, error)
	MarkRead(ctx context.Context, userID, notificationID int64) error
}

// NotificationHandler menerima request HTTP dan meneruskannya ke business service terkait.
type NotificationHandler struct{ notifications notificationService }

// NewNotificationHandler membuat notification handler dan menyiapkan dependency yang dibutuhkan.
func NewNotificationHandler(notifications notificationService) *NotificationHandler {
	return &NotificationHandler{notifications: notifications}
}

// ListNotifications returns notifications addressed to the authenticated user.
// @Summary List my notifications
// @Description Returns notifications addressed to the authenticated user, including admin events for administrators.
// @Tags Notifications
// @Produce json
// @Security BearerAuth
// @Param unread_only query bool false "Return unread notifications only"
// @Param limit query int false "Page size (1-100; default 50)" minimum(1) maximum(100) default(50)
// @Param offset query int false "Number of notifications to skip" minimum(0) default(0)
// @Success 200 {object} models.NotificationList
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// ListNotifications Mengambil notifikasi milik user sesuai filter status baca.
// @Router /notifications [get]
func (h *NotificationHandler) ListNotifications(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return
	}
	query := r.URL.Query()
	unreadOnly := false
	if value := query.Get("unread_only"); value != "" {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "unread_only harus berupa boolean"})
			return
		}
		unreadOnly = parsed
	}
	limit, offset := 50, 0
	var err error
	if value := query.Get("limit"); value != "" {
		limit, err = strconv.Atoi(value)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "limit harus berupa bilangan bulat"})
			return
		}
	}
	if value := query.Get("offset"); value != "" {
		offset, err = strconv.Atoi(value)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "offset harus berupa bilangan bulat"})
			return
		}
	}
	if limit < 1 || limit > 100 || offset < 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "limit harus 1-100 dan offset minimal 0"})
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	result, err := h.notifications.List(ctx, principal.UserID, unreadOnly, limit, offset)
	if err != nil {
		log.Printf("Gagal mengambil notifikasi user %d: %v", principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengambil notifikasi"})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// MarkNotificationRead marks one of the authenticated user's notifications as read.
// @Summary Mark my notification as read
// @Description Marks a notification addressed to the authenticated user as read. Notifications belonging to another user are not exposed.
// @Tags Notifications
// @Produce json
// @Security BearerAuth
// @Param notification_id path int true "Notification ID" example(1)
// @Success 200 {object} api.MessageResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// MarkNotificationRead Menandai notifikasi milik user sebagai sudah dibaca.
// @Router /notifications/{notification_id}/read [patch]
func (h *NotificationHandler) MarkNotificationRead(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return
	}
	notificationID, err := strconv.ParseInt(r.PathValue("notification_id"), 10, 64)
	if err != nil || notificationID <= 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "notification_id harus berupa bilangan bulat positif"})
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	if err := h.notifications.MarkRead(ctx, principal.UserID, notificationID); err != nil {
		if errors.Is(err, models.ErrNotificationNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Notifikasi tidak ditemukan"})
			return
		}
		if errors.Is(err, business.ErrInvalidNotificationRequest) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Permintaan notifikasi tidak valid"})
			return
		}
		log.Printf("Gagal menandai notifikasi %d milik user %d: %v", notificationID, principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal memperbarui notifikasi"})
		return
	}
	writeJSON(w, http.StatusOK, MessageResponse{Message: "Notifikasi ditandai sudah dibaca"})
}
