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

type albumService interface {
	CreateAlbum(ctx context.Context, userID int64, input business.AlbumInput) (models.Album, error)
	GetAlbumsByUserID(ctx context.Context, userID int64) ([]models.Album, error)
}

type AlbumHandler struct {
	albums albumService
}

func NewAlbumHandler(albums albumService) *AlbumHandler {
	return &AlbumHandler{albums: albums}
}

// CreateAlbum creates an album for the authenticated user.
// @Summary Create album
// @Description Creates an album owned by the authenticated user, then creates a MinIO folder marker at {album_id}/ in the configured bucket. The owner is taken from the bearer token.
// @Tags Albums
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.CreateAlbumRequest true "Album title and optional description"
// @Success 201 {object} models.Album
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Failure 503 {object} ErrorResponse
// @Router /albums [post]
func (h *AlbumHandler) CreateAlbum(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok || principal.UserID <= 0 {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var request models.CreateAlbumRequest
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Body JSON tidak valid"})
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Body harus berisi satu objek JSON"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	album, err := h.albums.CreateAlbum(ctx, principal.UserID, business.AlbumInput{
		Title:       request.Title,
		Description: request.Description,
	})
	if err != nil {
		if errors.Is(err, business.ErrInvalidAlbumInput) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Judul wajib diisi (maksimal 160 karakter) dan deskripsi maksimal 5000 karakter"})
			return
		}
		if errors.Is(err, business.ErrAlbumStorageUnavailable) {
			log.Printf("Storage album tidak tersedia untuk user %d: %v", principal.UserID, err)
			writeJSON(w, http.StatusServiceUnavailable, ErrorResponse{Error: "Storage album tidak tersedia"})
			return
		}
		log.Printf("Gagal membuat album untuk user %d: %v", principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal membuat album"})
		return
	}

	writeJSON(w, http.StatusCreated, album)
}

// GetAlbums returns albums owned by the authenticated user.
// @Summary List my albums
// @Description Returns only albums owned by the authenticated user, ordered newest first. Each item includes its MinIO object_prefix.
// @Tags Albums
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.Album
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /albums [get]
func (h *AlbumHandler) GetAlbums(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok || principal.UserID <= 0 {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	albums, err := h.albums.GetAlbumsByUserID(ctx, principal.UserID)
	if err != nil {
		log.Printf("Gagal mengambil album untuk user %d: %v", principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengambil data album"})
		return
	}

	writeJSON(w, http.StatusOK, albums)
}
