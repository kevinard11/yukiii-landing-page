package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/models"
)

// loginSecurityService menetapkan operasi business yang digunakan handler HTTP.
type loginSecurityService interface {
	GetPolicy(ctx context.Context) (models.LoginSecurityPolicy, error)
	UpdatePolicy(ctx context.Context, input business.UpdateLoginSecurityPolicyInput) (models.LoginSecurityPolicy, error)
	ListLockedAccounts(ctx context.Context) ([]models.LockedAccount, error)
	UnlockAccount(ctx context.Context, userID int64, admin models.AuthPrincipal) error
}

// LoginSecurityHandler menerima request HTTP dan meneruskannya ke business service terkait.
type LoginSecurityHandler struct {
	security loginSecurityService
}

// NewLoginSecurityHandler membuat login security handler dan menyiapkan dependency yang dibutuhkan.
func NewLoginSecurityHandler(security loginSecurityService) *LoginSecurityHandler {
	return &LoginSecurityHandler{security: security}
}

// GetPolicy returns the current global login lock policy.
// @Summary Get login security policy
// @Description Returns the failed-login threshold, time window, and lock duration. Admin only.
// @Tags Login security
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.LoginSecurityPolicy
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /admin/login-security/config [get]
func (h *LoginSecurityHandler) GetPolicy(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	policy, err := h.security.GetPolicy(ctx)
	if err != nil {
		log.Printf("Gagal mengambil kebijakan keamanan login: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengambil kebijakan keamanan login"})
		return
	}
	writeJSON(w, http.StatusOK, policy)
}

// UpdatePolicy changes the global login lock policy.
// @Summary Update login security policy
// @Description Updates supplied policy fields for future login failures. Bounds: attempts 1-20, failure window 1-1440 minutes, lock duration 1-10080 minutes. Admin only.
// @Tags Login security
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.UpdateLoginSecurityPolicyRequest true "Policy fields"
// @Success 200 {object} models.LoginSecurityPolicy
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /admin/login-security/config [patch]
func (h *LoginSecurityHandler) UpdatePolicy(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	var request models.UpdateLoginSecurityPolicyRequest
	if !decodeLoginSecurityBody(w, r, &request) {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	policy, err := h.security.UpdatePolicy(ctx, business.UpdateLoginSecurityPolicyInput{
		MaxFailedAttempts:    request.MaxFailedAttempts,
		FailureWindowMinutes: request.FailureWindowMinutes,
		LockDurationMinutes:  request.LockDurationMinutes,
	})
	if errors.Is(err, business.ErrInvalidLoginSecurityPolicy) {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Batas percobaan harus 1-20, jendela 1-1440 menit, dan durasi kunci 1-10080 menit"})
		return
	}
	if err != nil {
		log.Printf("Gagal memperbarui kebijakan keamanan login: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal memperbarui kebijakan keamanan login"})
		return
	}
	writeJSON(w, http.StatusOK, policy)
}

// ListLockedAccounts returns accounts currently requiring manual unlock.
// @Summary List locked accounts
// @Description Lists accounts whose stored status is locked. An expired lock remains in this list until the user successfully logs in or an admin unlocks the account. Admin only.
// @Tags Login security
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.LockedAccount
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// ListLockedAccounts Mengambil daftar akun yang sedang terkunci.
// @Router /admin/login-security/locked-users [get]
func (h *LoginSecurityHandler) ListLockedAccounts(w http.ResponseWriter, r *http.Request) {
	if _, ok := requireAdmin(w, r); !ok {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	accounts, err := h.security.ListLockedAccounts(ctx)
	if err != nil {
		log.Printf("Gagal mengambil akun terkunci: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengambil akun terkunci"})
		return
	}
	writeJSON(w, http.StatusOK, accounts)
}

// UnlockAccount manually releases a locked account.
// @Summary Unlock account
// @Description Manually clears the login lock and failed-attempt counter for a user. Admin only.
// @Tags Login security
// @Produce json
// @Security BearerAuth
// @Param user_id path int true "User ID" example(2)
// @Success 200 {object} api.MessageResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// UnlockAccount Membuka lock akun dan mencatat admin yang melakukannya.
// @Router /admin/login-security/users/{user_id}/unlock [post]
func (h *LoginSecurityHandler) UnlockAccount(w http.ResponseWriter, r *http.Request) {
	admin, ok := requireAdmin(w, r)
	if !ok {
		return
	}
	userID, err := strconv.ParseInt(r.PathValue("user_id"), 10, 64)
	if err != nil || userID <= 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "user_id harus berupa bilangan bulat positif"})
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	if err := h.security.UnlockAccount(ctx, userID, admin); err != nil {
		switch {
		case errors.Is(err, models.ErrUserNotFound):
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "User tidak ditemukan"})
		case errors.Is(err, models.ErrAccountNotLocked):
			writeJSON(w, http.StatusConflict, ErrorResponse{Error: "Akun tidak sedang terkunci"})
		default:
			log.Printf("Gagal membuka kunci user %d: %v", userID, err)
			writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal membuka kunci akun"})
		}
		return
	}
	writeJSON(w, http.StatusOK, MessageResponse{Message: "Kunci akun berhasil dibuka"})
}

// requireAdmin Memastikan principal memiliki role admin sebelum mengakses operasi khusus admin.
func requireAdmin(w http.ResponseWriter, r *http.Request) (models.AuthPrincipal, bool) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return models.AuthPrincipal{}, false
	}
	if principal.Role.RoleName != "admin" {
		writeJSON(w, http.StatusForbidden, ErrorResponse{Error: "Hanya admin yang dapat mengakses layanan ini"})
		return models.AuthPrincipal{}, false
	}
	return principal, true
}

// decodeLoginSecurityBody mendekode login security body pada lapisan HTTP API.
func decodeLoginSecurityBody(w http.ResponseWriter, r *http.Request, target any) bool {
	// Batasi ukuran body request agar payload besar tidak menghabiskan resource server.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	// Tolak field JSON yang tidak dikenal agar kesalahan nama field mudah diketahui.
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Body JSON tidak valid"})
		return false
	}
	// Pastikan tidak ada nilai JSON kedua setelah object utama; Decode harus berakhir dengan EOF.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Body harus berisi satu objek JSON"})
		return false
	}
	return true
}
