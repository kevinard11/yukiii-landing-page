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

// trashSearchService menetapkan use case yang digunakan handler Trash dan pencarian.
type trashSearchService interface {
	ListDeletedTodos(context.Context, int64, int, int) (models.DeletedTodoList, error)
	ListDeletedPages(context.Context, int64, int, int) (models.DeletedPageList, error)
	RestoreTodo(context.Context, int64, int64) error
	RestorePage(context.Context, int64, int64) error
	Search(context.Context, int64, string) (models.GlobalSearchResponse, error)
}

// TrashSearchHandler menerima request HTTP Trash dan pencarian global.
type TrashSearchHandler struct{ service trashSearchService }

// NewTrashSearchHandler membuat handler Trash dan pencarian global.
func NewTrashSearchHandler(service trashSearchService) *TrashSearchHandler {
	return &TrashSearchHandler{service: service}
}

// ListDeletedTodos menampilkan To-Do yang dihapus oleh user yang sedang login.
// @Summary List deleted To-Dos
// @Tags Trash
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Page size (1-100; default 50)"
// @Param offset query int false "Number of items to skip"
// @Success 200 {object} models.DeletedTodoList
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /trash/todos [get]
func (h *TrashSearchHandler) ListDeletedTodos(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return
	}
	limit, offset, ok := parseTrashPagination(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	result, err := h.service.ListDeletedTodos(ctx, principal.UserID, limit, offset)
	if err != nil {
		log.Printf("Gagal mengambil Trash To-Do user %d: %v", principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengambil Trash To-Do"})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// ListDeletedPages menampilkan Pages yang dihapus oleh user yang sedang login.
// @Summary List deleted Pages
// @Tags Trash
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Page size (1-100; default 50)"
// @Param offset query int false "Number of items to skip"
// @Success 200 {object} models.DeletedPageList
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /trash/pages [get]
func (h *TrashSearchHandler) ListDeletedPages(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return
	}
	limit, offset, ok := parseTrashPagination(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	result, err := h.service.ListDeletedPages(ctx, principal.UserID, limit, offset)
	if err != nil {
		log.Printf("Gagal mengambil Trash Pages user %d: %v", principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengambil Trash Pages"})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// RestoreTodo mengembalikan To-Do dari Trash.
// @Summary Restore a deleted To-Do
// @Tags Trash
// @Produce json
// @Security BearerAuth
// @Param todo_id path int true "To-Do ID"
// @Success 200 {object} MessageResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /trash/todos/{todo_id}/restore [post]
func (h *TrashSearchHandler) RestoreTodo(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return
	}
	todoID, err := strconv.ParseInt(r.PathValue("todo_id"), 10, 64)
	if err != nil || todoID <= 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "todo_id tidak valid"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	if err := h.service.RestoreTodo(ctx, resourceOwnerID(ctx, principal.UserID), todoID); err != nil {
		if errors.Is(err, models.ErrTrashItemNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "To-Do tidak ditemukan di Trash"})
			return
		}
		if errors.Is(err, models.ErrTrashParentActiveRequired) {
			writeJSON(w, http.StatusConflict, ErrorResponse{Error: "Pulihkan task induk terlebih dahulu"})
			return
		}
		log.Printf("Gagal memulihkan To-Do %d milik user %d: %v", todoID, principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal memulihkan To-Do"})
		return
	}
	writeJSON(w, http.StatusOK, MessageResponse{Message: "To-Do berhasil dipulihkan"})
}

// RestorePage mengembalikan Pages dari Trash.
// @Summary Restore a deleted Page
// @Tags Trash
// @Produce json
// @Security BearerAuth
// @Param page_id path int true "Page ID"
// @Success 200 {object} MessageResponse
// @Failure 404 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /trash/pages/{page_id}/restore [post]
func (h *TrashSearchHandler) RestorePage(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return
	}
	pageID, err := strconv.ParseInt(r.PathValue("page_id"), 10, 64)
	if err != nil || pageID <= 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "page_id tidak valid"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	if err := h.service.RestorePage(ctx, resourceOwnerID(ctx, principal.UserID), pageID); err != nil {
		if errors.Is(err, models.ErrTrashItemNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Pages tidak ditemukan di Trash"})
			return
		}
		log.Printf("Gagal memulihkan Pages %d milik user %d: %v", pageID, principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal memulihkan Pages"})
		return
	}
	writeJSON(w, http.StatusOK, MessageResponse{Message: "Pages berhasil dipulihkan; gambar yang filenya telah dihapus dari storage tidak disertakan"})
}

// Search mencari data pribadi sesuai akses fitur.
// @Summary Search workspace
// @Description Searches accessible tasks, pages, calendar events, itineraries, documents, resolutions and snippets.
// @Tags Search
// @Produce json
// @Security BearerAuth
// @Param q query string true "Search term (2-100 characters)"
// @Success 200 {object} models.GlobalSearchResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /search [get]
func (h *TrashSearchHandler) Search(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	result, err := h.service.Search(ctx, principal.UserID, r.URL.Query().Get("q"))
	if err != nil {
		if errors.Is(err, business.ErrInvalidGlobalSearchQuery) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "q wajib diisi dengan 2 sampai 100 karakter"})
			return
		}
		log.Printf("Pencarian global gagal untuk user %d: %v", principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Pencarian gagal"})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// parseTrashPagination membaca parameter paging bersama untuk endpoint Trash.
func parseTrashPagination(w http.ResponseWriter, r *http.Request) (int, int, bool) {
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
