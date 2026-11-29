package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/models"
)

// passwordService menetapkan operasi business yang digunakan handler HTTP.
type passwordService interface {
	ChangePassword(ctx context.Context, userID int64, currentPassword, newPassword string) error
	RequestPasswordReset(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, token, newPassword string) error
}

// PasswordHandler menerima request HTTP dan meneruskannya ke business service terkait.
type PasswordHandler struct {
	passwords passwordService
}

// NewPasswordHandler membuat password handler dan menyiapkan dependency yang dibutuhkan.
func NewPasswordHandler(passwords passwordService) *PasswordHandler {
	return &PasswordHandler{passwords: passwords}
}

// ChangePassword updates the authenticated user's password after checking the current password.
// @Summary Change password
// @Tags Passwords
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body ChangePasswordRequest true "Current and new password"
// @Success 200 {object} MessageResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// ChangePassword Memeriksa password saat ini sebelum menyimpan hash password baru.
// @Router /password/change [patch]
func (h *PasswordHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok || principal.UserID <= 0 {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Login user diperlukan untuk mengganti password"})
		return
	}

	var request struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if !decodeJSONRequest(w, r, &request) {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	if err := h.passwords.ChangePassword(ctx, principal.UserID, request.CurrentPassword, request.NewPassword); err != nil {
		switch {
		case errors.Is(err, business.ErrInvalidCredentials):
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Password sekarang salah"})
		case errors.Is(err, business.ErrWeakPassword):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Password minimal 8 karakter dan harus memiliki huruf kecil, huruf besar, angka, serta simbol"})
		case errors.Is(err, business.ErrPasswordTooLong):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Password maksimal 72 byte"})
		case errors.Is(err, business.ErrInvalidUserInput):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Password sekarang dan password baru wajib diisi"})
		case errors.Is(err, models.ErrUserNotFound):
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "User tidak ditemukan"})
		default:
			log.Printf("Gagal mengganti password: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal mengganti password"})
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Password berhasil diganti"})
}

// RequestReset requests a password reset link by email.
// @Summary Request password reset
// @Description Returns the same response whether the email exists or not, to avoid disclosing registered accounts. The email contains a one-time token that expires after one hour.
// @Tags Passwords
// @Accept json
// @Produce json
// @Param request body RequestPasswordResetRequest true "Account email"
// @Success 202 {object} MessageResponse
// @Failure 400 {object} ErrorResponse
// @Router /reset-password [post]
func (h *PasswordHandler) RequestReset(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Email string `json:"email"`
	}
	if !decodeJSONRequest(w, r, &request) {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	if err := h.passwords.RequestPasswordReset(ctx, request.Email); err != nil {
		log.Printf("Gagal memproses permintaan reset password: %v", err)
	}
	writeJSON(w, http.StatusAccepted, map[string]string{
		"message": "Jika email terdaftar, instruksi reset password akan dikirim.",
	})
}

// ConfirmReset changes a password using a valid one-time reset token.
// @Summary Reset password
// @Tags Passwords
// @Accept json
// @Produce json
// @Param request body ConfirmPasswordResetRequest true "Reset token and new password"
// @Success 200 {object} MessageResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /reset-password [patch]
func (h *PasswordHandler) ConfirmReset(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Token       string `json:"token"`
		NewPassword string `json:"new_password"`
	}
	if !decodeJSONRequest(w, r, &request) {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	if err := h.passwords.ResetPassword(ctx, request.Token, request.NewPassword); err != nil {
		switch {
		case errors.Is(err, models.ErrInvalidPasswordResetToken):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Token reset tidak valid atau sudah kedaluwarsa"})
		case errors.Is(err, business.ErrWeakPassword):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Password minimal 8 karakter dan harus memiliki huruf kecil, huruf besar, angka, serta simbol"})
		case errors.Is(err, business.ErrPasswordTooLong):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Password maksimal 72 byte"})
		case errors.Is(err, business.ErrInvalidUserInput):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Token wajib diisi"})
		default:
			log.Printf("Gagal mereset password: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal mereset password"})
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Password berhasil direset"})
}

// decodeJSONRequest mendekode jsonrequest pada lapisan HTTP API.
func decodeJSONRequest(w http.ResponseWriter, r *http.Request, destination any) bool {
	// Batasi ukuran body request agar payload besar tidak menghabiskan resource server.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	// Tolak field JSON yang tidak dikenal agar kesalahan nama field mudah diketahui.
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Body JSON tidak valid"})
		return false
	}
	// Pastikan tidak ada nilai JSON kedua setelah object utama; Decode harus berakhir dengan EOF.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Body harus berisi satu objek JSON"})
		return false
	}
	return true
}
