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

	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/logging"
	"example.com/starter/backend/internal/models"
)

type authService interface {
	Login(ctx context.Context, username, password string) (models.User, string, error)
}

type AuthHandler struct {
	auth authService
}

func NewAuthHandler(auth authService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

// Login authenticates a user using username, email, or identifier.
// @Summary Login
// @Description Authenticate with exactly one of identifier, username, or email. Failed passwords count toward the configured account lock policy. A locked account receives HTTP 423 until lock_expires_at; after it expires, a correct password automatically opens the account during login.
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} LoginResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 423 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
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
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Body harus berisi satu objek JSON"})
		return
	}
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
		logging.SetLoginIdentifier(r.Context(), identifier)
	}
	if identifiers != 1 || request.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "isi tepat satu dari identifier, username, atau email, serta password"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	user, token, err := h.auth.Login(ctx, identifier, request.Password)
	if errors.Is(err, business.ErrAccountLocked) {
		writeJSON(w, http.StatusLocked, map[string]string{"error": "Akun terkunci setelah terlalu banyak kegagalan login; hubungi admin untuk membuka kunci"})
		return
	}
	if errors.Is(err, business.ErrInvalidCredentials) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "email/username atau password salah"})
		return
	}
	if err != nil {
		log.Printf("Gagal login: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memproses login"})
		return
	}

	logging.SetUsername(r.Context(), user.Username)
	writeJSON(w, http.StatusOK, map[string]any{
		"user":  user,
		"token": token,
	})
}
