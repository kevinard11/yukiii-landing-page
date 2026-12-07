package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode"

	"example.com/starter/backend/internal/audit"
	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/logging"
	"example.com/starter/backend/internal/models"
)

// authService menetapkan operasi business yang digunakan handler HTTP.
type authService interface {
	Login(ctx context.Context, username, password, userAgent, sourceIP string) (models.User, string, *models.TOTPChallenge, error)
	VerifyTOTP(context.Context, models.TOTPVerification, string, string) (models.User, string, []string, error)
	OwnTOTPStatus(context.Context, int64) (models.TOTPStatus, error)
	ChangeOwnTOTP(context.Context, int64, bool, string, string) (bool, error)
}

// AuthHandler menerima request HTTP dan meneruskannya ke business service terkait.
type AuthHandler struct {
	auth          authService
	sessionCookie AuthCookieConfig
	clientIP      func(*http.Request) string
}

// NewAuthHandler membuat auth handler dan menyiapkan dependency yang dibutuhkan.
func NewAuthHandler(auth authService, sessionCookie AuthCookieConfig, clientIP func(*http.Request) string) *AuthHandler {
	return &AuthHandler{auth: auth, sessionCookie: sessionCookie, clientIP: clientIP}
}

// Login authenticates a user using username, email, or identifier.
// @Summary Login
// @Description Authenticate with exactly one of identifier, username, or email. Accounts requiring TOTP receive HTTP 202 with a challenge and no new session cookie. Otherwise the API sets a 24-hour HttpOnly session cookie and returns the user profile. Failed passwords count toward the configured account lock policy. A locked account receives HTTP 423 until lock_expires_at; after it expires, a correct password automatically opens the account during login.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} LoginResponse
// @Success 202 {object} models.TOTPChallenge
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 423 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// Login Memeriksa lock dan kredensial, mencatat hasil login, lalu menerbitkan cookie sesi HttpOnly.
// @Router /login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	// Batasi ukuran body agar request login tidak dapat mengirim payload tak terbatas.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	// Tolak properti yang tidak dikenal agar salah nama field tidak diam-diam diabaikan.
	decoder.DisallowUnknownFields()

	var request struct {
		Identifier string `json:"identifier"`
		Username   string `json:"username"`
		Email      string `json:"email"`
		Password   string `json:"password"`
	}
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Body JSON tidak valid"})
		return
	}
	// Decode kedua harus mencapai EOF; selain satu object JSON, body dianggap tidak valid.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Body harus berisi satu objek JSON"})
		return
	}
	// Hitung field identitas yang terisi supaya request hanya memakai satu format login.
	identifiers := 0
	for _, value := range []string{request.Identifier, request.Username, request.Email} {
		if strings.TrimSpace(value) != "" {
			identifiers++
		}
	}
	identifier := strings.TrimSpace(request.Identifier)
	if identifier == "" {
		identifier = strings.TrimSpace(request.Username)
	}
	if identifier == "" {
		identifier = strings.TrimSpace(request.Email)
	}
	if identifier != "" {
		// Catat identifier sebelum autentikasi agar log login gagal tetap menyebut user yang dicoba.
		audit.SetLoginIdentifier(r.Context(), identifier)
		logging.SetLoginIdentifier(r.Context(), identifier)
	}
	if identifiers != 1 || request.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "isi tepat satu dari identifier, username, atau email, serta password"})
		return
	}

	// Turunkan context dari request dan batasi proses login maksimal lima detik.
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	// cancel membebaskan timer dan resource context, baik login sukses maupun gagal.
	defer cancel()

	user, token, challenge, err := h.auth.Login(ctx, identifier, request.Password, sessionUserAgent(r.UserAgent()), h.clientIP(r))
	// errors.Is tetap mengenali sentinel error walau business layer membungkus error tersebut.
	if errors.Is(err, business.ErrAccountLocked) {
		writeJSON(w, http.StatusLocked, map[string]string{"error": "Akun terkunci setelah terlalu banyak kegagalan login; hubungi admin untuk membuka kunci"})
		return
	}
	// Kredensial salah adalah 401, sedangkan akun yang dikunci memakai status 423 di atas.
	if errors.Is(err, business.ErrInvalidCredentials) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "email/username atau password salah"})
		return
	}
	if err != nil {
		if writeTOTPError(w, err) {
			return
		}
		log.Printf("Gagal login: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memproses login"})
		return
	}

	if challenge != nil {
		// Respons ini hanya membawa challenge singkat. Cookie sesi dibuat setelah MFA berhasil.
		audit.SetLoginIdentifier(r.Context(), user.Username)
		logging.SetLoginIdentifier(r.Context(), user.Username)
		writeJSON(w, http.StatusAccepted, challenge)
		return
	}
	h.respondLogin(w, r, user, token, nil)
}

func (h *AuthHandler) respondLogin(w http.ResponseWriter, r *http.Request, user models.User, token string, recovery []string) {
	logging.SetUsername(r.Context(), user.Username)
	audit.SetAuthenticatedActor(r.Context(), user.UserID, user.Username)
	// Simpan JWT di cookie HttpOnly agar skrip frontend tidak dapat membaca credential sesi.
	h.sessionCookie.ForRequest(r).Set(w, token)
	// Kembalikan profil user; token hanya tersedia bagi browser melalui Set-Cookie.
	writeJSON(w, http.StatusOK, models.TOTPLoginResponse{User: user, RecoveryCodes: recovery})
}

// sessionUserAgent membatasi metadata browser dan membuang karakter kontrol.
func sessionUserAgent(value string) string {
	value = strings.Map(func(character rune) rune {
		if unicode.IsControl(character) {
			return -1
		}
		return character
	}, value)
	runes := []rune(value)
	if len(runes) > 256 {
		runes = runes[:256]
	}
	return strings.TrimSpace(string(runes))
}
