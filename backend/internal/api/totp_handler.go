package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"example.com/starter/backend/internal/audit"
	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/logging"
	"example.com/starter/backend/internal/models"
)

func writeTOTPError(w http.ResponseWriter, err error) bool {
	var status int
	switch {
	case errors.Is(err, business.ErrTOTPChallenge), errors.Is(err, business.ErrTOTPCode), errors.Is(err, business.ErrInvalidCredentials), errors.Is(err, models.ErrUserNotFound), errors.Is(err, business.ErrTOTPPassword):
		status = http.StatusUnauthorized
	case errors.Is(err, business.ErrTOTPAdminPolicy):
		status = http.StatusForbidden
	case errors.Is(err, business.ErrAccountLocked):
		status = http.StatusLocked
	case errors.Is(err, business.ErrTOTPLimit):
		status = http.StatusTooManyRequests
	case errors.Is(err, business.ErrTOTPUnavailable):
		status = http.StatusServiceUnavailable
	default:
		return false
	}
	writeJSON(w, status, ErrorResponse{Error: err.Error()})
	return true
}

// @Summary Verify the second factor and open a session
// @Tags Authentication
// @Accept json
// @Param request body models.TOTPVerification true "Login challenge and authenticator or recovery code"
// @Success 200 {object} models.TOTPLoginResponse
// @Failure 401 {object} ErrorResponse
// @Failure 423 {object} ErrorResponse
// @Failure 429 {object} ErrorResponse
// @Router /login/totp [post]
func (h *AuthHandler) VerifyTOTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var input models.TOTPVerification
	if !decodeJSONBody(w, r, &input) {
		return
	}
	input.Code = strings.ReplaceAll(strings.TrimSpace(input.Code), "-", "")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	user, token, recovery, err := h.auth.VerifyTOTP(ctx, input, sessionUserAgent(r.UserAgent()), h.clientIP(r))
	if user.Username != "" {
		logging.SetLoginIdentifier(r.Context(), user.Username)
		audit.SetLoginIdentifier(r.Context(), user.Username)
	}
	if errors.Is(err, business.ErrAccountLocked) {
		writeJSON(w, http.StatusLocked, ErrorResponse{Error: "Akun terkunci"})
		return
	}
	if err != nil {
		if !writeTOTPError(w, err) {
			log.Printf("Gagal memverifikasi TOTP: %v", err)
			writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Verifikasi tidak dapat diproses"})
		}
		return
	}
	h.respondLogin(w, r, user, token, recovery)
}

type TOTPAdminHandler struct{ service *business.TOTPService }

func NewTOTPAdminHandler(service *business.TOTPService) *TOTPAdminHandler {
	return &TOTPAdminHandler{service}
}

// Pemilik role admin dengan sesi nyata dapat mengubah kebijakan MFA, termasuk untuk admin lain.
func requireTOTPAdmin(w http.ResponseWriter, r *http.Request) bool {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if ok && principal.Role.RoleName == "admin" && principal.SessionID != "" {
		w.Header().Set("Cache-Control", "no-store")
		return true
	}
	writeJSON(w, http.StatusForbidden, ErrorResponse{Error: "Masuk sebagai administrator untuk mengelola TOTP"})
	return false
}

// @Summary List TOTP status for accounts
// @Tags RBAC
// @Security BearerAuth
// @Success 200 {array} models.TOTPUser
// @Failure 403 {object} ErrorResponse
// @Router /api/rbac/totp [get]
func (h *TOTPAdminHandler) Users(w http.ResponseWriter, r *http.Request) {
	if !requireTOTPAdmin(w, r) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	items, err := h.service.Users(ctx)
	if err != nil {
		log.Printf("Gagal memuat status TOTP: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Status TOTP tidak dapat dimuat"})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

// @Summary Require or disable TOTP for an account
// @Tags RBAC
// @Security BearerAuth
// @Param user_id path int true "Account ID"
// @Param request body models.TOTPPolicyRequest true "TOTP policy"
// @Success 204
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 503 {object} ErrorResponse
// @Router /api/rbac/users/{user_id}/totp [patch]
func (h *TOTPAdminHandler) SetPolicy(w http.ResponseWriter, r *http.Request) {
	if !requireTOTPAdmin(w, r) {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("user_id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "ID pengguna tidak valid"})
		return
	}
	var input models.TOTPPolicyRequest
	if !decodeJSONBody(w, r, &input) {
		return
	}
	if input.Required == nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Field required wajib diisi"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	err = h.service.SetPolicy(ctx, id, *input.Required)
	if errors.Is(err, models.ErrUserNotFound) {
		writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Pengguna tidak ditemukan"})
		return
	}
	if err != nil {
		if !writeTOTPError(w, err) {
			log.Printf("Gagal mengubah TOTP akun %d: %v", id, err)
			writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Kebijakan TOTP tidak dapat disimpan"})
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func totpProfileID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok || principal.SessionID == "" {
		writeJSON(w, http.StatusForbidden, ErrorResponse{Error: "Masuk dengan sesi akun untuk mengelola TOTP"})
		return 0, false
	}
	w.Header().Set("Cache-Control", "no-store")
	return principal.UserID, true
}

// @Summary Read your TOTP status
// @Tags Authentication
// @Security BearerAuth
// @Success 200 {object} models.TOTPStatus
// @Router /api/profile/totp [get]
func (h *AuthHandler) OwnTOTPStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := totpProfileID(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	status, err := h.auth.OwnTOTPStatus(ctx, id)
	if err != nil {
		if !writeTOTPError(w, err) {
			log.Printf("Gagal membaca status TOTP akun %d: %v", id, err)
			writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Status TOTP tidak dapat dimuat"})
		}
		return
	}
	writeJSON(w, http.StatusOK, status)
}

// @Summary Enable or disable TOTP on your own account
// @Description Disabling a registered factor also requires an authenticator or recovery code. Account policy set by administrators may restrict self-service disabling.
// @Tags Authentication
// @Security BearerAuth
// @Param input body models.TOTPSelfRequest true "New setting and current credentials"
// @Success 200 {object} models.TOTPSelfResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 429 {object} ErrorResponse
// @Router /api/profile/totp [patch]
func (h *AuthHandler) ChangeOwnTOTP(w http.ResponseWriter, r *http.Request) {
	id, ok := totpProfileID(w, r)
	if !ok {
		return
	}
	var input models.TOTPSelfRequest
	if !decodeJSONBody(w, r, &input) {
		return
	}
	if input.Required == nil || input.CurrentPassword == "" {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Pilihan TOTP dan password saat ini wajib diisi"})
		return
	}
	input.Code = strings.ReplaceAll(strings.TrimSpace(input.Code), "-", "")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	changed, err := h.auth.ChangeOwnTOTP(ctx, id, *input.Required, input.CurrentPassword, input.Code)
	if err != nil {
		if !writeTOTPError(w, err) {
			log.Printf("Gagal menyimpan kebijakan TOTP sendiri untuk akun %d: %v", id, err)
			writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Pengaturan TOTP tidak dapat disimpan"})
		}
		return
	}
	if changed {
		h.sessionCookie.ForRequest(r).Clear(w)
	}
	writeJSON(w, http.StatusOK, models.TOTPSelfResponse{Changed: changed})
}
