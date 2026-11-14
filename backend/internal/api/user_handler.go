package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"example.com/starter/backend/internal/models"
)

type userService interface {
	GetAllUser(ctx context.Context) ([]models.User, error)
}

type UserHandler struct {
	users userService
}

func NewUserHandler(users userService) *UserHandler {
	return &UserHandler{users: users}
}

func (h *UserHandler) GetAllUser(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	users, err := h.users.GetAllUser(ctx)
	if err != nil {
		log.Printf("Gagal mengambil user: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Gagal mengambil data user",
		})
		return
	}

	writeJSON(w, http.StatusOK, users)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("Gagal menulis JSON response: %v", err)
	}
}
