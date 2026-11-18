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
	if identifiers != 1 || request.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "isi tepat satu dari identifier, username, atau email, serta password"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	user, token, err := h.auth.Login(ctx, identifier, request.Password)
	if errors.Is(err, business.ErrInvalidCredentials) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "email/username atau password salah"})
		return
	}
	if err != nil {
		log.Printf("Gagal login: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memproses login"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"user":  user,
		"token": token,
	})
}
