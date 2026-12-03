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

// albumService menetapkan operasi business yang digunakan handler HTTP.
type albumService interface {
	CreateAlbum(ctx context.Context, userID int64, input business.AlbumInput) (models.Album, error)
	GetAlbumsByUserID(ctx context.Context, userID int64) ([]models.Album, error)
	GetAlbumDetail(ctx context.Context, userID, albumID int64) (models.AlbumDetail, error)
	UpdateAlbum(ctx context.Context, userID, albumID int64, input business.AlbumUpdateInput) (models.Album, error)
	DeleteAlbum(ctx context.Context, userID, albumID int64) error
}

// AlbumHandler menerima request HTTP dan meneruskannya ke business service terkait.
type AlbumHandler struct {
	albums albumService
}

// NewAlbumHandler membuat album handler dan menyiapkan dependency yang dibutuhkan.
func NewAlbumHandler(albums albumService) *AlbumHandler {
	return &AlbumHandler{albums: albums}
}

// GetAlbum returns an owned album and its registered photos.
// @Summary Get album details
// @Description Returns an album and its registered photo metadata. The album must belong to the authenticated user.
// @Tags Albums
// @Produce json
// @Security BearerAuth
// @Param album_id path int true "Album ID" example(42)
// @Success 200 {object} models.AlbumDetail
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /albums/{album_id} [get]
func (h *AlbumHandler) GetAlbum(w http.ResponseWriter, r *http.Request) {
	principal, albumID, ok := h.requestIdentity(w, r)
	if !ok {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	detail, err := h.albums.GetAlbumDetail(ctx, resourceOwnerID(ctx, principal.UserID), albumID)
	if err != nil {
		if errors.Is(err, business.ErrAlbumNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Album tidak ditemukan"})
			return
		}
		log.Printf("Gagal mengambil detail album %d: %v", albumID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengambil detail album"})
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

// UpdateAlbum updates an owned album's title and/or description.
// @Summary Update album
// @Description Updates one or both editable fields for an album owned by the authenticated user. Omitted fields remain unchanged.
// @Tags Albums
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param album_id path int true "Album ID" example(42)
// @Param request body models.UpdateAlbumRequest true "Fields to update"
// @Success 200 {object} models.Album
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /albums/{album_id} [patch]
func (h *AlbumHandler) UpdateAlbum(w http.ResponseWriter, r *http.Request) {
	principal, albumID, ok := h.requestIdentity(w, r)
	if !ok {
		return
	}
	// Batasi ukuran body request agar payload besar tidak menghabiskan resource server.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	// Tolak field JSON yang tidak dikenal agar kesalahan nama field mudah diketahui.
	decoder.DisallowUnknownFields()
	var request models.UpdateAlbumRequest
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Body JSON tidak valid"})
		return
	}
	// Pastikan tidak ada nilai JSON kedua setelah object utama; Decode harus berakhir dengan EOF.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Body harus berisi satu objek JSON"})
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	album, err := h.albums.UpdateAlbum(ctx, resourceOwnerID(ctx, principal.UserID), albumID, business.AlbumUpdateInput{Title: request.Title, Description: request.Description})
	if err != nil {
		if errors.Is(err, business.ErrInvalidAlbumInput) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Isi title dan/atau description yang valid; title maksimal 160 karakter, description maksimal 5000 karakter"})
			return
		}
		if errors.Is(err, business.ErrAlbumNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Album tidak ditemukan"})
			return
		}
		log.Printf("Gagal memperbarui album %d: %v", albumID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal memperbarui album"})
		return
	}
	writeJSON(w, http.StatusOK, album)
}

// DeleteAlbum deletes all objects under the album prefix and then deletes its database record.
// @Summary Delete album
// @Description Permanently deletes the album's MinIO objects and database record, including photo metadata. The album must belong to the authenticated user.
// @Tags Albums
// @Produce json
// @Security BearerAuth
// @Param album_id path int true "Album ID" example(42)
// @Success 204 "Album deleted"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Failure 503 {object} ErrorResponse
// @Router /albums/{album_id} [delete]
func (h *AlbumHandler) DeleteAlbum(w http.ResponseWriter, r *http.Request) {
	principal, albumID, ok := h.requestIdentity(w, r)
	if !ok {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	if err := h.albums.DeleteAlbum(ctx, resourceOwnerID(ctx, principal.UserID), albumID); err != nil {
		if errors.Is(err, business.ErrAlbumNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Album tidak ditemukan"})
			return
		}
		if errors.Is(err, business.ErrAlbumStorageUnavailable) {
			log.Printf("Storage gagal menghapus album %d: %v", albumID, err)
			writeJSON(w, http.StatusServiceUnavailable, ErrorResponse{Error: "Storage album tidak tersedia"})
			return
		}
		log.Printf("Gagal menghapus album %d: %v", albumID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal menghapus album"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// requestIdentity Memvalidasi principal dan ID album atau foto dari route.
func (h *AlbumHandler) requestIdentity(w http.ResponseWriter, r *http.Request) (models.AuthPrincipal, int64, bool) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok || principal.UserID <= 0 {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return models.AuthPrincipal{}, 0, false
	}
	albumID, err := strconv.ParseInt(r.PathValue("album_id"), 10, 64)
	if err != nil || albumID <= 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "album_id harus berupa bilangan bulat positif"})
		return models.AuthPrincipal{}, 0, false
	}
	return principal, albumID, true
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
// CreateAlbum Memvalidasi data, membuat album, dan menyiapkan prefix penyimpanannya.
// @Router /albums [post]
func (h *AlbumHandler) CreateAlbum(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok || principal.UserID <= 0 {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return
	}

	// Batasi ukuran body request agar payload besar tidak menghabiskan resource server.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	// Tolak field JSON yang tidak dikenal agar kesalahan nama field mudah diketahui.
	decoder.DisallowUnknownFields()
	var request models.CreateAlbumRequest
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Body JSON tidak valid"})
		return
	}
	// Pastikan tidak ada nilai JSON kedua setelah object utama; Decode harus berakhir dengan EOF.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Body harus berisi satu objek JSON"})
		return
	}

	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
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

	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()

	albums, err := h.albums.GetAlbumsByUserID(ctx, principal.UserID)
	if err != nil {
		log.Printf("Gagal mengambil album untuk user %d: %v", principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengambil data album"})
		return
	}

	writeJSON(w, http.StatusOK, albums)
}
