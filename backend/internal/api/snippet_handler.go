package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/models"
)

// snippetService menetapkan use case yang digunakan endpoint HTTP snippet.
type snippetService interface {
	ListLanguages(context.Context) ([]models.SnippetLanguageOption, error)
	CreateLanguage(context.Context, int64, models.CreateSnippetLanguageRequest) (models.SnippetLanguageOption, error)
	List(context.Context, int64, models.SnippetFilter) (models.SnippetListResponse, error)
	Get(context.Context, int64, int64) (models.Snippet, error)
	Create(context.Context, int64, models.CreateSnippetRequest) (models.Snippet, error)
	Update(context.Context, int64, int64, models.UpdateSnippetRequest) (models.Snippet, error)
	Delete(context.Context, int64, int64) error
	ListTrash(context.Context, int64, int, int) (models.DeletedSnippetList, error)
	Restore(context.Context, int64, int64) error
	SetFavorite(context.Context, int64, int64) error
	RemoveFavorite(context.Context, int64, int64) error
}

// SnippetHandler meneruskan request terautentikasi ke business snippet.
type SnippetHandler struct{ snippets snippetService }

// NewSnippetHandler membuat handler untuk API Snippet Library.
func NewSnippetHandler(snippets snippetService) *SnippetHandler {
	return &SnippetHandler{snippets: snippets}
}

// ListLanguages menampilkan opsi bahasa aktif pada katalog bersama.
// @Summary List snippet languages
// @Tags Snippets
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.SnippetLanguageOption
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /snippet-languages [get]
func (h *SnippetHandler) ListLanguages(w http.ResponseWriter, r *http.Request) {
	if _, ok := AuthenticatedPrincipal(r.Context()); !ok {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	items, err := h.snippets.ListLanguages(ctx)
	if err != nil {
		log.Printf("Gagal mengambil katalog bahasa snippet: %v", err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengambil bahasa snippet"})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

// CreateLanguage menambahkan bahasa ke katalog global sehingga dapat dipakai semua user.
// @Summary Add snippet language
// @Tags Snippets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.CreateSnippetLanguageRequest true "Nama bahasa"
// @Success 201 {object} models.SnippetLanguageOption
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /snippet-languages [post]
func (h *SnippetHandler) CreateLanguage(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return
	}
	var request models.CreateSnippetLanguageRequest
	if !decodeJSONBody(w, r, &request) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	item, err := h.snippets.CreateLanguage(ctx, principal.UserID, request)
	if err != nil {
		if errors.Is(err, business.ErrInvalidSnippetInput) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Nama bahasa tidak valid"})
			return
		}
		if errors.Is(err, models.ErrSnippetLanguageExists) {
			writeJSON(w, http.StatusConflict, ErrorResponse{Error: "Bahasa tersebut sudah tersedia"})
			return
		}
		log.Printf("Gagal menambahkan bahasa snippet user %d: %v", principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal menambahkan bahasa snippet"})
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

// List menampilkan snippet shared dan snippet pribadi milik user yang login.
// @Summary List visible snippets
// @Description Returns shared snippets and private snippets owned by the authenticated user. Search covers title, description, content, and tags.
// @Tags Snippets
// @Produce json
// @Security BearerAuth
// @Param q query string false "Search text (maximum 100 characters)"
// @Param language query string false "Filter by an active language code from /snippet-languages"
// @Param visibility query string false "Filter by visibility" Enums(private,shared)
// @Param favorite_only query bool false "Return only snippets this user favorited"
// @Param limit query int false "Page size (1-100; default 50)"
// @Param offset query int false "Number of items to skip"
// @Success 200 {object} models.SnippetListResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /snippets [get]
func (h *SnippetHandler) List(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return
	}
	filter, err := parseSnippetFilter(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	result, err := h.snippets.List(ctx, principal.UserID, filter)
	if err != nil {
		if errors.Is(err, business.ErrInvalidSnippetInput) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Filter snippet tidak valid"})
			return
		}
		log.Printf("Gagal mengambil snippet user %d: %v", principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengambil snippet"})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// Get mengambil snippet shared atau snippet pribadi milik user yang login.
// @Summary Get a snippet
// @Tags Snippets
// @Produce json
// @Security BearerAuth
// @Param snippet_id path int true "Snippet ID"
// @Success 200 {object} models.Snippet
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /snippets/{snippet_id} [get]
func (h *SnippetHandler) Get(w http.ResponseWriter, r *http.Request) {
	principal, snippetID, ok := snippetRequestIdentity(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	item, err := h.snippets.Get(ctx, principal.UserID, snippetID)
	if err != nil {
		if errors.Is(err, models.ErrSnippetNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Snippet tidak ditemukan"})
			return
		}
		log.Printf("Gagal mengambil snippet %d untuk user %d: %v", snippetID, principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengambil snippet"})
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// Create membuat snippet pribadi atau bersama yang dimiliki user.
// @Summary Create a snippet
// @Description Creates a snippet. Visibility defaults to private; shared snippets are readable by all authenticated users, but only their owner can edit or delete them.
// @Tags Snippets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.CreateSnippetRequest true "Snippet details"
// @Success 201 {object} models.Snippet
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /snippets [post]
func (h *SnippetHandler) Create(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return
	}
	var request models.CreateSnippetRequest
	if !decodeJSONBody(w, r, &request) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	item, err := h.snippets.Create(ctx, principal.UserID, request)
	if err != nil {
		if errors.Is(err, business.ErrInvalidSnippetInput) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Data snippet tidak valid"})
			return
		}
		log.Printf("Gagal membuat snippet untuk user %d: %v", principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal membuat snippet"})
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

// Update mengubah snippet hanya jika user peminta adalah pemiliknya.
// @Summary Update an owned snippet
// @Tags Snippets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param snippet_id path int true "Snippet ID"
// @Param request body models.UpdateSnippetRequest true "Fields to update"
// @Success 200 {object} models.Snippet
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /snippets/{snippet_id} [patch]
func (h *SnippetHandler) Update(w http.ResponseWriter, r *http.Request) {
	principal, snippetID, ok := snippetRequestIdentity(w, r)
	if !ok {
		return
	}
	var request models.UpdateSnippetRequest
	if !decodeJSONBody(w, r, &request) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	item, err := h.snippets.Update(ctx, resourceOwnerID(ctx, principal.UserID), snippetID, request)
	if err != nil {
		if errors.Is(err, business.ErrInvalidSnippetInput) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Data perubahan snippet tidak valid"})
			return
		}
		if errors.Is(err, models.ErrSnippetNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Snippet tidak ditemukan atau bukan milik user"})
			return
		}
		log.Printf("Gagal memperbarui snippet %d untuk user %d: %v", snippetID, principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal memperbarui snippet"})
		return
	}
	writeJSON(w, http.StatusOK, item)
}

// Delete memindahkan snippet milik user ke Trash tanpa menghapus baris database.
// @Summary Move an owned snippet to Trash
// @Tags Snippets
// @Produce json
// @Security BearerAuth
// @Param snippet_id path int true "Snippet ID"
// @Success 200 {object} MessageResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /snippets/{snippet_id} [delete]
func (h *SnippetHandler) Delete(w http.ResponseWriter, r *http.Request) {
	principal, snippetID, ok := snippetRequestIdentity(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	if err := h.snippets.Delete(ctx, resourceOwnerID(ctx, principal.UserID), snippetID); err != nil {
		if errors.Is(err, models.ErrSnippetNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Snippet tidak ditemukan atau bukan milik user"})
			return
		}
		log.Printf("Gagal menghapus snippet %d untuk user %d: %v", snippetID, principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal menghapus snippet"})
		return
	}
	writeJSON(w, http.StatusOK, MessageResponse{Message: "Snippet dipindahkan ke Trash"})
}

// SetFavorite menambahkan snippet ke daftar favorit pribadi user.
// @Summary Favorite a snippet
// @Tags Snippets
// @Produce json
// @Security BearerAuth
// @Param snippet_id path int true "Snippet ID"
// @Success 200 {object} MessageResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /snippets/{snippet_id}/favorite [put]
func (h *SnippetHandler) SetFavorite(w http.ResponseWriter, r *http.Request) {
	h.updateFavorite(w, r, true)
}

// RemoveFavorite menghapus snippet dari daftar favorit pribadi user.
// @Summary Remove a snippet favorite
// @Tags Snippets
// @Produce json
// @Security BearerAuth
// @Param snippet_id path int true "Snippet ID"
// @Success 200 {object} MessageResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /snippets/{snippet_id}/favorite [delete]
func (h *SnippetHandler) RemoveFavorite(w http.ResponseWriter, r *http.Request) {
	h.updateFavorite(w, r, false)
}

// updateFavorite menyatukan parsing ID, pemeriksaan akses, dan response aksi favorit.
func (h *SnippetHandler) updateFavorite(w http.ResponseWriter, r *http.Request, favorite bool) {
	principal, snippetID, ok := snippetRequestIdentity(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	var err error
	if favorite {
		err = h.snippets.SetFavorite(ctx, principal.UserID, snippetID)
	} else {
		err = h.snippets.RemoveFavorite(ctx, principal.UserID, snippetID)
	}
	if err != nil {
		if errors.Is(err, models.ErrSnippetNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Snippet tidak ditemukan"})
			return
		}
		log.Printf("Gagal memperbarui favorit snippet %d user %d: %v", snippetID, principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal memperbarui favorit"})
		return
	}
	message := "Snippet ditambahkan ke favorit"
	if !favorite {
		message = "Snippet dihapus dari favorit"
	}
	writeJSON(w, http.StatusOK, MessageResponse{Message: message})
}

// ListTrash menampilkan snippet terhapus milik user yang login.
// @Summary List deleted snippets
// @Tags Trash
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Page size (1-100; default 50)"
// @Param offset query int false "Number of items to skip"
// @Success 200 {object} models.DeletedSnippetList
// @Failure 401 {object} ErrorResponse
// @Router /trash/snippets [get]
func (h *SnippetHandler) ListTrash(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return
	}
	limit, offset, ok := parseSnippetPagination(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	result, err := h.snippets.ListTrash(ctx, principal.UserID, limit, offset)
	if err != nil {
		log.Printf("Gagal mengambil Trash snippet user %d: %v", principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengambil Trash snippet"})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// Restore memulihkan snippet milik user dari Trash dengan visibilitas sebelumnya.
// @Summary Restore a snippet from Trash
// @Tags Trash
// @Produce json
// @Security BearerAuth
// @Param snippet_id path int true "Snippet ID"
// @Success 200 {object} MessageResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Router /trash/snippets/{snippet_id}/restore [post]
func (h *SnippetHandler) Restore(w http.ResponseWriter, r *http.Request) {
	principal, snippetID, ok := snippetRequestIdentity(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	if err := h.snippets.Restore(ctx, resourceOwnerID(ctx, principal.UserID), snippetID); err != nil {
		if errors.Is(err, models.ErrSnippetNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Snippet tidak ditemukan di Trash"})
			return
		}
		log.Printf("Gagal memulihkan snippet %d user %d: %v", snippetID, principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal memulihkan snippet"})
		return
	}
	writeJSON(w, http.StatusOK, MessageResponse{Message: "Snippet berhasil dipulihkan"})
}

// parseSnippetFilter memvalidasi filter daftar dan parameter pagination.
func parseSnippetFilter(r *http.Request) (models.SnippetFilter, error) {
	query := r.URL.Query()
	filter := models.SnippetFilter{Query: query.Get("q"), Limit: 50}
	if value := query.Get("language"); value != "" {
		language := models.SnippetLanguage(value)
		filter.Language = &language
	}
	if value := query.Get("visibility"); value != "" {
		visibility := models.SnippetVisibility(value)
		filter.Visibility = &visibility
	}
	if value := query.Get("favorite_only"); value != "" {
		favorite, err := strconv.ParseBool(value)
		if err != nil {
			return filter, errors.New("favorite_only harus berupa boolean")
		}
		filter.FavoriteOnly = favorite
	}
	var err error
	if value := query.Get("limit"); value != "" {
		filter.Limit, err = strconv.Atoi(value)
		if err != nil {
			return filter, errors.New("limit harus berupa bilangan bulat")
		}
	}
	if value := query.Get("offset"); value != "" {
		filter.Offset, err = strconv.Atoi(value)
		if err != nil {
			return filter, errors.New("offset harus berupa bilangan bulat")
		}
	}
	if filter.Limit < 1 || filter.Limit > 100 || filter.Offset < 0 {
		return filter, errors.New("limit harus 1-100 dan offset minimal 0")
	}
	return filter, nil
}

// parseSnippetPagination membaca parameter pagination untuk endpoint Trash.
func parseSnippetPagination(w http.ResponseWriter, r *http.Request) (int, int, bool) {
	limit, offset := 50, 0
	var err error
	if value := r.URL.Query().Get("limit"); value != "" {
		limit, err = strconv.Atoi(value)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "limit harus berupa bilangan bulat"})
			return 0, 0, false
		}
	}
	if value := r.URL.Query().Get("offset"); value != "" {
		offset, err = strconv.Atoi(value)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "offset harus berupa bilangan bulat"})
			return 0, 0, false
		}
	}
	if limit < 1 || limit > 100 || offset < 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "limit harus 1-100 dan offset minimal 0"})
		return 0, 0, false
	}
	return limit, offset, true
}

// snippetRequestIdentity mengambil identitas user login dan membaca ID dari path.
func snippetRequestIdentity(w http.ResponseWriter, r *http.Request) (models.AuthPrincipal, int64, bool) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return models.AuthPrincipal{}, 0, false
	}
	snippetID, err := strconv.ParseInt(r.PathValue("snippet_id"), 10, 64)
	if err != nil || snippetID <= 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "snippet_id tidak valid"})
		return models.AuthPrincipal{}, 0, false
	}
	return principal, snippetID, true
}
