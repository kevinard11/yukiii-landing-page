package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/models"
	"github.com/google/uuid"
)

type sessionStore interface {
	List(context.Context, int64) ([]models.AuthSession, error)
	Revoke(context.Context, int64, string) error
}

// AuthSessionHandler melayani pemulihan sesi dan pencabutan melalui browser atau API.
type AuthSessionHandler struct {
	sessionCookie AuthCookieConfig
	sessions      sessionStore
	users         activeUserReader
}

func NewAuthSessionHandler(cookie AuthCookieConfig, sessions sessionStore, users activeUserReader) *AuthSessionHandler {
	return &AuthSessionHandler{sessionCookie: cookie, sessions: sessions, users: users}
}

// Session mengembalikan identitas browser beserta token CSRF sesi aktif.
// @Summary Get current session
// @Description Cookie clients receive their session-bound CSRF token. Bearer clients receive only their identity.
// @Tags Authentication
// @Produce json
// @Success 200 {object} AuthSessionResponse
// @Failure 401 {object} ErrorResponse
// @Router /session [get]
func (h *AuthSessionHandler) Session(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok {
		writeUnauthorized(w)
		return
	}
	result := AuthSessionResponse{User: principal}
	if r.Header.Get("Authorization") == "" {
		result.CSRFToken = h.sessionCookie.csrfToken(principal.SessionID)
	}
	writeJSON(w, http.StatusOK, result)
}

// Logout mencabut sesi aktif sebelum menghapus cookie.
// @Summary Log out
// @Security BearerAuth
// @Param X-CSRF-Token header string false "Required when using a browser session cookie"
// @Tags Authentication
// @Success 204 "Session revoked"
// @Router /logout [post]
func (h *AuthSessionHandler) Logout(w http.ResponseWriter, r *http.Request) {
	principal, _ := AuthenticatedPrincipal(r.Context())
	if principal.SessionID != "" {
		h.revoke(w, r, principal.UserID, principal.SessionID, true)
		return
	}
	h.sessionCookie.ForRequest(r).Clear(w)
	w.WriteHeader(http.StatusNoContent)
}

// List menampilkan metadata semua sesi aktif milik pengguna.
// @Summary List active sessions
// @Security BearerAuth
// @Tags Authentication
// @Success 200 {object} SessionListResponse
// @Router /sessions [get]
func (h *AuthSessionHandler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	principal, _ := AuthenticatedPrincipal(ctx)
	sessions, err := h.sessions.List(ctx, principal.UserID)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, ErrorResponse{Error: "Daftar sesi tidak tersedia"})
		return
	}
	for index := range sessions {
		sessions[index].Current = sessions[index].ID == principal.SessionID
	}
	writeJSON(w, http.StatusOK, SessionListResponse{Sessions: sessions})
}

// RevokeAll mencabut semua sesi milik pengguna, termasuk sesi saat ini.
// @Summary Revoke all own sessions
// @Security BearerAuth
// @Param X-CSRF-Token header string false "Required when using a browser session cookie"
// @Tags Authentication
// @Success 204 "Sessions revoked"
// @Router /sessions [delete]
func (h *AuthSessionHandler) RevokeAll(w http.ResponseWriter, r *http.Request) {
	principal, _ := AuthenticatedPrincipal(r.Context())
	h.revoke(w, r, principal.UserID, "", true)
}

// RevokeOne mencabut satu sesi yang dimiliki pengguna.
// @Summary Revoke one own session
// @Security BearerAuth
// @Param X-CSRF-Token header string false "Required when using a browser session cookie"
// @Tags Authentication
// @Param session_id path string true "Session UUID"
// @Success 204 "Session revoked"
// @Router /sessions/{session_id} [delete]
func (h *AuthSessionHandler) RevokeOne(w http.ResponseWriter, r *http.Request) {
	principal, _ := AuthenticatedPrincipal(r.Context())
	id, err := uuid.Parse(r.PathValue("session_id"))
	if err != nil || id.Version() != 4 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "ID sesi tidak valid"})
		return
	}
	h.revoke(w, r, principal.UserID, id.String(), id.String() == principal.SessionID)
}

// RevokeForUser memeriksa cakupan izin terhadap role pengguna yang sesinya dicabut.
// @Summary Revoke sessions for a user
// @Description Requires the sessions:revoke permission and access to the target user.
// @Security BearerAuth
// @Param X-CSRF-Token header string false "Required when using a browser session cookie"
// @Tags Authentication
// @Param user_id path int true "User ID"
// @Success 204 "Sessions revoked"
// @Router /api/admin/users/{user_id}/sessions [delete]
func (h *AuthSessionHandler) RevokeForUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("user_id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "ID user tidak valid"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	user, err := h.users.GetUserByID(ctx, id)
	principal, _ := AuthenticatedPrincipal(ctx)
	scope := models.RequestAccessScope(ctx)
	if err != nil && !errors.Is(err, models.ErrUserNotFound) {
		writeJSON(w, http.StatusServiceUnavailable, ErrorResponse{Error: "Pengguna tidak dapat diperiksa"})
		return
	}
	if err != nil || !business.Allowed(scope.Permissions, "sessions", "revoke", principal.UserID, id, user.Role.RoleID) {
		writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Pengguna tidak ditemukan"})
		return
	}
	h.revoke(w, r.WithContext(ctx), id, "", id == principal.UserID)
}

func (h *AuthSessionHandler) revoke(w http.ResponseWriter, r *http.Request, userID int64, id string, clearCookie bool) {
	w.Header().Set("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := h.sessions.Revoke(ctx, userID, id); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, ErrorResponse{Error: "Sesi tidak dapat dicabut"})
		return
	}
	if clearCookie && r.Header.Get("Authorization") == "" {
		h.sessionCookie.ForRequest(r).Clear(w)
	}
	w.WriteHeader(http.StatusNoContent)
}

type AuthSessionResponse struct {
	User      models.AuthPrincipal `json:"user"`
	CSRFToken string               `json:"csrf_token,omitempty"`
}

type SessionListResponse struct {
	Sessions []models.AuthSession `json:"sessions"`
}
