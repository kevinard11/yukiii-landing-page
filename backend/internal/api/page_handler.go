package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/config"
	"example.com/starter/backend/internal/models"
)

// pageService menetapkan operasi business yang digunakan handler HTTP.
type pageService interface {
	CreatePage(context.Context, int64, models.CreatePageRequest) (models.Page, error)
	ListPages(context.Context, int64, business.PageListFilter) (models.PageListResponse, error)
	GetPage(context.Context, int64, int64) (models.PageDetail, error)
	UpdatePage(context.Context, int64, int64, models.UpdatePageRequest) (models.Page, error)
	DeletePage(context.Context, int64, int64) error
	SetPageFavorite(context.Context, int64, int64) error
	RemovePageFavorite(context.Context, int64, int64) error
	UploadPageImage(context.Context, int64, int64, string, string, []byte) (models.PageImage, error)
	GetPageImage(context.Context, int64, int64, int64) (models.PageImageAccess, error)
	DeletePageImage(context.Context, int64, int64, int64) error
}

// PageHandler menerima request HTTP dan meneruskannya ke business service terkait.
type PageHandler struct {
	pages pageService
}

// NewPageHandler membuat page handler dan menyiapkan dependency yang dibutuhkan.
func NewPageHandler(pages pageService) *PageHandler {
	return &PageHandler{pages: pages}
}

// CreatePage creates a structured page for the authenticated user.
// @Summary Create a page
// @Description Creates a page owned by the authenticated user. Page content is a version 1 JSON block document. The optional todo_ids list links this page to tasks owned by the same user. Image blocks can be added after images have been uploaded.
// @Tags Pages
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.CreatePageRequest true "Page title and block document"
// @Success 201 {object} models.Page
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 413 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// CreatePage Memvalidasi data halaman dan relasi task sebelum menyimpannya.
// @Router /pages [post]
func (h *PageHandler) CreatePage(w http.ResponseWriter, r *http.Request) {
	principal, ok := pagePrincipal(w, r)
	if !ok {
		return
	}
	var request models.CreatePageRequest
	if !decodePageJSONBody(w, r, &request) {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	page, err := h.pages.CreatePage(ctx, principal.UserID, request)
	if err != nil {
		if errors.Is(err, business.ErrInvalidPageInput) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Data halaman atau format dokumen blok tidak valid"})
			return
		}
		if errors.Is(err, models.ErrTodoNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Task yang akan dihubungkan tidak ditemukan atau bukan milik user"})
			return
		}
		log.Printf("Gagal membuat halaman untuk user %d: %v", principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal membuat halaman"})
		return
	}
	writeJSON(w, http.StatusCreated, page)
}

// ListPages returns the authenticated user's pages.
// @Summary List my pages
// @Description Returns pages owned by the authenticated user, newest updated first, including linked task summaries.
// @Tags Pages
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Page size (1-100, default 50)" minimum(1) maximum(100) default(50)
// @Param offset query int false "Number of pages to skip" minimum(0) default(0)
// @Param favorite_only query bool false "Return only pages favorited by the current user"
// @Success 200 {object} models.PageListResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// ListPages Mengambil halaman milik user berdasarkan filter dan pagination.
// @Router /pages [get]
func (h *PageHandler) ListPages(w http.ResponseWriter, r *http.Request) {
	principal, ok := pagePrincipal(w, r)
	if !ok {
		return
	}
	filter, err := parsePageListFilter(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	result, err := h.pages.ListPages(ctx, principal.UserID, filter)
	if err != nil {
		if errors.Is(err, business.ErrInvalidPageInput) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Filter daftar halaman tidak valid"})
			return
		}
		log.Printf("Gagal mengambil halaman untuk user %d: %v", principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengambil daftar halaman"})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// GetPage returns a page and its image metadata.
// @Summary Get a page
// @Description Returns one page owned by the authenticated user, its registered image metadata, and linked task summaries.
// @Tags Pages
// @Produce json
// @Security BearerAuth
// @Param page_id path int true "Page ID" example(1)
// @Success 200 {object} models.PageDetail
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /pages/{page_id} [get]
func (h *PageHandler) GetPage(w http.ResponseWriter, r *http.Request) {
	principal, pageID, _, ok := pageRequestIdentity(w, r, false)
	if !ok {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	page, err := h.pages.GetPage(ctx, resourceOwnerID(ctx, principal.UserID), pageID)
	if err != nil {
		if errors.Is(err, business.ErrPageNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Halaman tidak ditemukan"})
			return
		}
		log.Printf("Gagal mengambil halaman %d: %v", pageID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengambil halaman"})
		return
	}
	writeJSON(w, http.StatusOK, page)
}

// SetFavorite marks a page as a personal favorite for the authenticated user.
// @Summary Favorite a page
// @Tags Pages
// @Produce json
// @Security BearerAuth
// @Param page_id path int true "Page ID"
// @Success 200 {object} MessageResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /pages/{page_id}/favorite [put]
func (h *PageHandler) SetFavorite(w http.ResponseWriter, r *http.Request) {
	h.updateFavorite(w, r, true)
}

// RemoveFavorite removes a page from the user's personal favorites.
// @Summary Remove page favorite
// @Tags Pages
// @Produce json
// @Security BearerAuth
// @Param page_id path int true "Page ID"
// @Success 200 {object} MessageResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /pages/{page_id}/favorite [delete]
func (h *PageHandler) RemoveFavorite(w http.ResponseWriter, r *http.Request) {
	h.updateFavorite(w, r, false)
}

// updateFavorite menjalankan endpoint PUT dan DELETE favorit lewat satu alur validasi.
func (h *PageHandler) updateFavorite(w http.ResponseWriter, r *http.Request, favorite bool) {
	principal, pageID, _, ok := pageRequestIdentity(w, r, false)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	var err error
	if favorite {
		err = h.pages.SetPageFavorite(ctx, principal.UserID, pageID)
	} else {
		err = h.pages.RemovePageFavorite(ctx, principal.UserID, pageID)
	}
	if err != nil {
		if errors.Is(err, models.ErrPageNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Halaman tidak ditemukan"})
			return
		}
		log.Printf("Gagal memperbarui favorit halaman %d user %d: %v", pageID, principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal memperbarui favorit halaman"})
		return
	}
	message := "Halaman ditambahkan ke favorit"
	if !favorite {
		message = "Halaman dihapus dari favorit"
	}
	writeJSON(w, http.StatusOK, MessageResponse{Message: message})
}

// UpdatePage changes a page title and/or document.
// @Summary Update a page
// @Description Updates the title, structured block document, and/or linked task IDs for a page owned by the authenticated user. Referenced image IDs and tasks must belong to this user. Supplying todo_ids replaces page-task links; an empty array clears them.
// @Tags Pages
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page_id path int true "Page ID" example(1)
// @Param request body models.UpdatePageRequest true "Fields to update"
// @Success 200 {object} models.Page
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 413 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// UpdatePage Memvalidasi perubahan halaman dan relasi task sebelum menyimpan pembaruan.
// @Router /pages/{page_id} [patch]
func (h *PageHandler) UpdatePage(w http.ResponseWriter, r *http.Request) {
	principal, pageID, _, ok := pageRequestIdentity(w, r, false)
	if !ok {
		return
	}
	var request models.UpdatePageRequest
	if !decodePageJSONBody(w, r, &request) {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	page, err := h.pages.UpdatePage(ctx, resourceOwnerID(ctx, principal.UserID), pageID, request)
	if err != nil {
		if errors.Is(err, business.ErrInvalidPageInput) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Data halaman atau format dokumen blok tidak valid"})
			return
		}
		if errors.Is(err, business.ErrPageNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Halaman tidak ditemukan"})
			return
		}
		if errors.Is(err, models.ErrTodoNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Task yang akan dihubungkan tidak ditemukan atau bukan milik user"})
			return
		}
		log.Printf("Gagal memperbarui halaman %d: %v", pageID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal memperbarui halaman"})
		return
	}
	writeJSON(w, http.StatusOK, page)
}

// DeletePage deletes a page and its registered MinIO objects.
// @Summary Delete a page
// @Description Deletes a page owned by the authenticated user. If it contains uploaded images, their MinIO objects are removed before the database record.
// @Tags Pages
// @Produce json
// @Security BearerAuth
// @Param page_id path int true "Page ID" example(1)
// @Success 204 "Page deleted"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Failure 503 {object} ErrorResponse
// @Router /pages/{page_id} [delete]
func (h *PageHandler) DeletePage(w http.ResponseWriter, r *http.Request) {
	principal, pageID, _, ok := pageRequestIdentity(w, r, false)
	if !ok {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	if err := h.pages.DeletePage(ctx, resourceOwnerID(ctx, principal.UserID), pageID); err != nil {
		if errors.Is(err, business.ErrPageNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Halaman tidak ditemukan"})
			return
		}
		if errors.Is(err, business.ErrPageStorageUnavailable) {
			log.Printf("Storage gagal menghapus halaman %d: %v", pageID, err)
			writeJSON(w, http.StatusServiceUnavailable, ErrorResponse{Error: "Storage gambar halaman tidak tersedia"})
			return
		}
		log.Printf("Gagal menghapus halaman %d: %v", pageID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal menghapus halaman"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// UploadPageImage uploads an image to a page.
// @Summary Upload a page image
// @Description Uploads JPEG, PNG, GIF, WebP, or restricted static SVG (maximum 1 MB). The extension must match the detected file type. Send multipart/form-data with required file and optional alt_text fields.
// @Tags Pages
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param page_id path int true "Page ID" example(1)
// @Param file formData file true "Image file (maximum 1 MB)"
// @Param alt_text formData string false "Accessible text description (maximum 500 characters)"
// @Success 201 {object} models.PageImage
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 413 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Failure 503 {object} ErrorResponse
// @Router /pages/{page_id}/images [post]
func (h *PageHandler) UploadPageImage(w http.ResponseWriter, r *http.Request) {
	principal, pageID, _, ok := pageRequestIdentity(w, r, false)
	if !ok {
		return
	}
	const multipartOverheadLimit = 256 << 10
	// Batasi ukuran body request agar payload besar tidak menghabiskan resource server.
	r.Body = http.MaxBytesReader(w, r.Body, config.MaxPageImageSizeBytes+multipartOverheadLimit)
	if err := r.ParseMultipartForm(config.MaxPageImageSizeBytes); err != nil {
		writeMultipartError(w, err)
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
	data, err := io.ReadAll(io.LimitReader(file, config.MaxPageImageSizeBytes+1))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Gagal membaca file gambar"})
		return
	}
	if len(data) == 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "File gambar tidak boleh kosong"})
		return
	}
	if int64(len(data)) > config.MaxPageImageSizeBytes {
		writeJSON(w, http.StatusRequestEntityTooLarge, ErrorResponse{Error: "Ukuran gambar maksimal 1 MB (1.000.000 byte)"})
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	image, err := h.pages.UploadPageImage(ctx, resourceOwnerID(ctx, principal.UserID), pageID, header.Filename, r.FormValue("alt_text"), data)
	if err != nil {
		if errors.Is(err, business.ErrInvalidPageInput) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Format gambar tidak didukung atau tidak valid; alt_text maksimal 500 karakter"})
			return
		}
		if errors.Is(err, business.ErrPageNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Halaman tidak ditemukan"})
			return
		}
		if errors.Is(err, business.ErrPageStorageUnavailable) {
			log.Printf("Storage gagal mengunggah gambar ke halaman %d: %v", pageID, err)
			writeJSON(w, http.StatusServiceUnavailable, ErrorResponse{Error: "Storage gambar halaman tidak tersedia"})
			return
		}
		log.Printf("Gagal mengunggah gambar ke halaman %d: %v", pageID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengunggah gambar"})
		return
	}
	writeJSON(w, http.StatusCreated, image)
}

// GetPageImage returns image metadata and a temporary MinIO URL.
// @Summary Get a page image
// @Description Returns metadata and a presigned MinIO URL valid for 15 minutes. The image's page must belong to the authenticated user.
// @Tags Pages
// @Produce json
// @Security BearerAuth
// @Param page_id path int true "Page ID" example(1)
// @Param image_id path int true "Image ID" example(15)
// @Success 200 {object} models.PageImageAccess
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Failure 503 {object} ErrorResponse
// GetPageImage Mengambil metadata gambar halaman untuk user pemiliknya.
// @Router /pages/{page_id}/images/{image_id} [get]
func (h *PageHandler) GetPageImage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	principal, pageID, imageID, ok := pageRequestIdentity(w, r, true)
	if !ok {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	image, err := h.pages.GetPageImage(ctx, resourceOwnerID(ctx, principal.UserID), pageID, imageID)
	if err != nil {
		if errors.Is(err, business.ErrPageImageNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Gambar halaman tidak ditemukan"})
			return
		}
		if errors.Is(err, business.ErrPageStorageUnavailable) {
			log.Printf("Storage gagal membuat URL gambar %d: %v", imageID, err)
			writeJSON(w, http.StatusServiceUnavailable, ErrorResponse{Error: "Storage gambar halaman tidak tersedia"})
			return
		}
		log.Printf("Gagal mengambil gambar halaman %d: %v", imageID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengambil gambar halaman"})
		return
	}
	writeJSON(w, http.StatusOK, image)
}

// DeletePageImage deletes an uploaded image and its metadata.
// @Summary Delete a page image
// @Description Deletes the MinIO object and metadata from an owned page, and removes references to that image from the page document.
// @Tags Pages
// @Produce json
// @Security BearerAuth
// @Param page_id path int true "Page ID" example(1)
// @Param image_id path int true "Image ID" example(15)
// @Success 204 "Image deleted"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Failure 503 {object} ErrorResponse
// @Router /pages/{page_id}/images/{image_id} [delete]
func (h *PageHandler) DeletePageImage(w http.ResponseWriter, r *http.Request) {
	principal, pageID, imageID, ok := pageRequestIdentity(w, r, true)
	if !ok {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	if err := h.pages.DeletePageImage(ctx, resourceOwnerID(ctx, principal.UserID), pageID, imageID); err != nil {
		if errors.Is(err, business.ErrPageImageNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Gambar halaman tidak ditemukan"})
			return
		}
		if errors.Is(err, business.ErrPageStorageUnavailable) {
			log.Printf("Storage gagal menghapus gambar %d: %v", imageID, err)
			writeJSON(w, http.StatusServiceUnavailable, ErrorResponse{Error: "Storage gambar halaman tidak tersedia"})
			return
		}
		log.Printf("Gagal menghapus gambar halaman %d: %v", imageID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal menghapus gambar halaman"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// pagePrincipal Mengambil principal yang telah disimpan middleware autentikasi.
func pagePrincipal(w http.ResponseWriter, r *http.Request) (models.AuthPrincipal, bool) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok || principal.UserID <= 0 {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return models.AuthPrincipal{}, false
	}
	return principal, true
}

// pageRequestIdentity Memvalidasi principal serta ID halaman dan gambar dari route.
func pageRequestIdentity(w http.ResponseWriter, r *http.Request, requireImageID bool) (models.AuthPrincipal, int64, int64, bool) {
	principal, ok := pagePrincipal(w, r)
	if !ok {
		return models.AuthPrincipal{}, 0, 0, false
	}
	pageID, err := strconv.ParseInt(r.PathValue("page_id"), 10, 64)
	if err != nil || pageID <= 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "page_id harus berupa bilangan bulat positif"})
		return models.AuthPrincipal{}, 0, 0, false
	}
	if !requireImageID {
		return principal, pageID, 0, true
	}
	imageID, err := strconv.ParseInt(r.PathValue("image_id"), 10, 64)
	if err != nil || imageID <= 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "image_id harus berupa bilangan bulat positif"})
		return models.AuthPrincipal{}, 0, 0, false
	}
	return principal, pageID, imageID, true
}

// decodePageJSONBody mendekode page jsonbody pada lapisan HTTP API.
func decodePageJSONBody(w http.ResponseWriter, r *http.Request, target any) bool {
	// Batasi ukuran body request agar payload besar tidak menghabiskan resource server.
	r.Body = http.MaxBytesReader(w, r.Body, maxPageJSONRequestSize)
	decoder := json.NewDecoder(r.Body)
	// Tolak field JSON yang tidak dikenal agar kesalahan nama field mudah diketahui.
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			writeJSON(w, http.StatusRequestEntityTooLarge, ErrorResponse{Error: "Ukuran body halaman melebihi 2 MiB"})
		} else {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Body JSON tidak valid"})
		}
		return false
	}
	// Pastikan tidak ada nilai JSON kedua setelah object utama; Decode harus berakhir dengan EOF.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			writeJSON(w, http.StatusRequestEntityTooLarge, ErrorResponse{Error: "Ukuran body halaman melebihi 2 MiB"})
		} else {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Body harus berisi satu objek JSON"})
		}
		return false
	}
	return true
}

// parsePageListFilter mengurai page list filter pada lapisan HTTP API.
func parsePageListFilter(r *http.Request) (business.PageListFilter, error) {
	filter := business.PageListFilter{Limit: 50}
	if value := strings.TrimSpace(r.URL.Query().Get("favorite_only")); value != "" {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return business.PageListFilter{}, errors.New("favorite_only harus berupa boolean")
		}
		filter.FavoriteOnly = parsed
	}
	if value := strings.TrimSpace(r.URL.Query().Get("limit")); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > 100 {
			return business.PageListFilter{}, errors.New("limit harus antara 1 dan 100")
		}
		filter.Limit = parsed
	}
	if value := strings.TrimSpace(r.URL.Query().Get("offset")); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 {
			return business.PageListFilter{}, errors.New("offset harus bilangan bulat non-negatif")
		}
		filter.Offset = parsed
	}
	return filter, nil
}

// writeMultipartError menulis multipart error pada lapisan HTTP API.
func writeMultipartError(w http.ResponseWriter, err error) {
	var maxBytesErr *http.MaxBytesError
	if errors.As(err, &maxBytesErr) {
		writeJSON(w, http.StatusRequestEntityTooLarge, ErrorResponse{Error: "Ukuran request upload melebihi batas"})
		return
	}
	writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Request harus menggunakan multipart/form-data"})
}

const maxPageJSONRequestSize int64 = 2 << 20
