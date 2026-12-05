package api

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/models"
)

// photoService menetapkan operasi business yang digunakan handler HTTP.
type photoService interface {
	UploadPhoto(ctx context.Context, userID, albumID int64, filename, notes string, data []byte) (models.Photo, error)
	GetPhoto(ctx context.Context, userID, albumID, photoID int64) (models.PhotoAccess, error)
	DeletePhoto(ctx context.Context, userID, albumID, photoID int64) error
}

// PhotoHandler menerima request HTTP dan meneruskannya ke business service terkait.
type PhotoHandler struct {
	photos photoService
}

// NewPhotoHandler membuat photo handler dan menyiapkan dependency yang dibutuhkan.
func NewPhotoHandler(photos photoService) *PhotoHandler {
	return &PhotoHandler{photos: photos}
}

// UploadPhoto uploads an image into an album owned by the authenticated user.
// @Summary Upload photo
// @Description Uploads a JPEG, PNG, GIF, WebP, or restricted static SVG image (maximum 10 MiB; SVG maximum 1 MiB) to the authenticated user's album. The filename extension must match the detected image format. Send multipart/form-data with a required "file" field and optional "notes" field (maximum 2000 characters).
// @Tags Album photos
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param album_id path int true "Album ID" example(42)
// @Param file formData file true "JPEG (.jpg/.jpeg), PNG, GIF, WebP, or safe SVG image"
// @Param notes formData string false "Notes for this photo (max 2000 characters)"
// @Success 201 {object} models.Photo
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 413 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Failure 503 {object} ErrorResponse
// UploadPhoto Memvalidasi foto, mengunggah object, lalu menyimpan metadata foto.
// @Router /albums/{album_id}/photos [post]
func (h *PhotoHandler) UploadPhoto(w http.ResponseWriter, r *http.Request) {
	principal, albumID, _, ok := h.requestIdentity(w, r, false)
	if !ok {
		return
	}
	// Batasi ukuran body request agar payload besar tidak menghabiskan resource server.
	r.Body = http.MaxBytesReader(w, r.Body, maxPhotoUploadSize+(1<<20))
	if err := r.ParseMultipartForm(maxPhotoUploadSize); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			writeJSON(w, http.StatusRequestEntityTooLarge, ErrorResponse{Error: "Ukuran upload melebihi batas 10 MiB"})
			return
		}
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Request harus menggunakan multipart/form-data"})
		return
	}
	if r.MultipartForm != nil {
		// Bersihkan file sementara yang dibuat parser multipart setelah request selesai.
		defer r.MultipartForm.RemoveAll()
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Field file wajib diisi"})
		return
	}
	// Tutup file sementara upload setelah pembacaan atau pengiriman selesai.
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxPhotoUploadSize+1))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Gagal membaca file upload"})
		return
	}
	if len(data) == 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "File foto tidak boleh kosong"})
		return
	}
	if int64(len(data)) > maxPhotoUploadSize {
		writeJSON(w, http.StatusRequestEntityTooLarge, ErrorResponse{Error: "Ukuran file maksimal 10 MiB"})
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	photo, err := h.photos.UploadPhoto(ctx, resourceOwnerID(ctx, principal.UserID), albumID, header.Filename, r.FormValue("notes"), data)
	if err != nil {
		if errors.Is(err, business.ErrInvalidPhotoInput) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Format gambar tidak didukung atau tidak valid, atau notes melebihi 2000 karakter"})
			return
		}
		if errors.Is(err, business.ErrAlbumNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Album tidak ditemukan"})
			return
		}
		if errors.Is(err, business.ErrAlbumStorageUnavailable) {
			log.Printf("Storage gagal mengunggah foto ke album %d: %v", albumID, err)
			writeJSON(w, http.StatusServiceUnavailable, ErrorResponse{Error: "Storage foto tidak tersedia"})
			return
		}
		log.Printf("Gagal mengunggah foto ke album %d: %v", albumID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengunggah foto"})
		return
	}
	writeJSON(w, http.StatusCreated, photo)
}

// GetPhoto returns photo metadata and a temporary download URL.
// @Summary Get photo
// @Description Returns photo metadata and a presigned MinIO URL valid for 15 minutes. The album must belong to the authenticated user.
// @Tags Album photos
// @Produce json
// @Security BearerAuth
// @Param album_id path int true "Album ID" example(42)
// @Param photo_id path int true "Photo ID" example(7)
// @Success 200 {object} models.PhotoAccess
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Failure 503 {object} ErrorResponse
// GetPhoto Mengambil metadata foto dan URL akses sementara dari MinIO.
// @Router /albums/{album_id}/photos/{photo_id} [get]
func (h *PhotoHandler) GetPhoto(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	principal, albumID, photoID, ok := h.requestIdentity(w, r, true)
	if !ok {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	photo, err := h.photos.GetPhoto(ctx, resourceOwnerID(ctx, principal.UserID), albumID, photoID)
	if err != nil {
		if errors.Is(err, business.ErrPhotoNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Foto tidak ditemukan"})
			return
		}
		if errors.Is(err, business.ErrAlbumStorageUnavailable) {
			log.Printf("Storage gagal membuat URL foto %d: %v", photoID, err)
			writeJSON(w, http.StatusServiceUnavailable, ErrorResponse{Error: "Storage foto tidak tersedia"})
			return
		}
		log.Printf("Gagal mengambil foto %d: %v", photoID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengambil foto"})
		return
	}
	writeJSON(w, http.StatusOK, photo)
}

// DeletePhoto deletes an image object and its metadata from an owned album.
// @Summary Delete photo
// @Description Permanently deletes the photo object from MinIO and its metadata from PostgreSQL. The album must belong to the authenticated user.
// @Tags Album photos
// @Produce json
// @Security BearerAuth
// @Param album_id path int true "Album ID" example(42)
// @Param photo_id path int true "Photo ID" example(7)
// @Success 204 "Photo deleted"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Failure 503 {object} ErrorResponse
// DeletePhoto Menghapus metadata foto dan object terkait dari storage.
// @Router /albums/{album_id}/photos/{photo_id} [delete]
func (h *PhotoHandler) DeletePhoto(w http.ResponseWriter, r *http.Request) {
	principal, albumID, photoID, ok := h.requestIdentity(w, r, true)
	if !ok {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	if err := h.photos.DeletePhoto(ctx, resourceOwnerID(ctx, principal.UserID), albumID, photoID); err != nil {
		if errors.Is(err, business.ErrPhotoNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Foto tidak ditemukan"})
			return
		}
		if errors.Is(err, business.ErrAlbumStorageUnavailable) {
			log.Printf("Storage gagal menghapus foto %d: %v", photoID, err)
			writeJSON(w, http.StatusServiceUnavailable, ErrorResponse{Error: "Storage foto tidak tersedia"})
			return
		}
		log.Printf("Gagal menghapus foto %d: %v", photoID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal menghapus foto"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// requestIdentity Memvalidasi principal dan ID album atau foto dari route.
func (h *PhotoHandler) requestIdentity(w http.ResponseWriter, r *http.Request, requirePhotoID bool) (models.AuthPrincipal, int64, int64, bool) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok || principal.UserID <= 0 {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return models.AuthPrincipal{}, 0, 0, false
	}
	albumID, err := strconv.ParseInt(r.PathValue("album_id"), 10, 64)
	if err != nil || albumID <= 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "album_id harus berupa bilangan bulat positif"})
		return models.AuthPrincipal{}, 0, 0, false
	}
	if !requirePhotoID {
		return principal, albumID, 0, true
	}
	photoID, err := strconv.ParseInt(r.PathValue("photo_id"), 10, 64)
	if err != nil || photoID <= 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "photo_id harus berupa bilangan bulat positif"})
		return models.AuthPrincipal{}, 0, 0, false
	}
	return principal, albumID, photoID, true
}

const maxPhotoUploadSize int64 = 10 << 20
