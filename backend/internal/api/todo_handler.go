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
	"example.com/starter/backend/internal/models"
)

// todoService menetapkan operasi business yang digunakan handler HTTP.
type todoService interface {
	CreateTodo(ctx context.Context, userID int64, input business.CreateTodoInput) (models.Todo, error)
	ListTodos(ctx context.Context, userID int64, filter models.TodoListFilter) (models.TodoListResponse, error)
	GetTodoDetail(ctx context.Context, userID, todoID int64) (models.TodoDetail, error)
	UpdateTodo(ctx context.Context, userID, todoID int64, input business.UpdateTodoInput) (models.Todo, error)
	DeleteTodo(ctx context.Context, userID, todoID int64) error
}

// TodoHandler menerima request HTTP dan meneruskannya ke business service terkait.
type TodoHandler struct {
	todos todoService
}

// NewTodoHandler membuat todo handler dan menyiapkan dependency yang dibutuhkan.
func NewTodoHandler(todos todoService) *TodoHandler {
	return &TodoHandler{todos: todos}
}

// CreateTodo creates a task or subtask for the authenticated user.
// @Summary Create a to-do
// @Description Creates a task owned by the authenticated user. Set parent_todo_id to create a subtask. Optional links can reference Pages IDs or public HTTP/HTTPS URLs. Subtasks cannot have their own subtasks. Position is assigned at the end of its board column when omitted.
// @Tags To-Do
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.CreateTodoRequest true "Task details"
// @Success 201 {object} models.Todo
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// CreateTodo Memvalidasi input dan aturan hierarki task, lalu menyimpan task beserta tautannya.
// @Router /todos [post]
func (h *TodoHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	principal, ok := todoPrincipal(w, r)
	if !ok {
		return
	}
	var request models.CreateTodoRequest
	if !decodeJSONBody(w, r, &request) {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	todo, err := h.todos.CreateTodo(ctx, principal.UserID, business.CreateTodoInput{
		ParentTodoID: request.ParentTodoID,
		Title:        request.Title,
		Description:  request.Description,
		Status:       request.Status,
		Priority:     request.Priority,
		Position:     request.Position,
		StartAt:      request.StartAt,
		DueAt:        request.DueAt,
		Links:        request.Links,
	})
	if err != nil {
		if errors.Is(err, business.ErrTodoDepthExceeded) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Subtask tidak dapat memiliki subtask"})
			return
		}
		if errors.Is(err, business.ErrInvalidTodoInput) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Data task tidak valid"})
			return
		}
		if errors.Is(err, business.ErrTodoNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Parent task tidak ditemukan"})
			return
		}
		if errors.Is(err, models.ErrPageLinkNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Halaman referensi tidak ditemukan atau bukan milik user"})
			return
		}
		log.Printf("Gagal membuat todo untuk user %d: %v", principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal membuat task"})
		return
	}
	writeJSON(w, http.StatusCreated, todo)
}

// ListTodos returns the authenticated user's top-level tasks or direct subtasks.
// @Summary List to-dos
// @Description Returns all tasks for the authenticated user, including subtasks and their Pages or public URL links, ordered by board status and position. Use parent_todo_id to filter for one task's direct subtasks.
// @Tags To-Do
// @Produce json
// @Security BearerAuth
// @Param status query string false "Filter by workflow status" Enums(todo,in_progress,blocked,done)
// @Param priority query string false "Filter by priority" Enums(low,medium,high,urgent)
// @Param parent_todo_id query int false "List direct subtasks of this task"
// @Param due_after query string false "Include tasks due at or after this RFC3339 timestamp" Format(date-time)
// @Param due_before query string false "Include tasks due at or before this RFC3339 timestamp" Format(date-time)
// @Param q query string false "Search title and description"
// @Param limit query int false "Page size (1-100; default 50)" minimum(1) maximum(100) default(50)
// @Param offset query int false "Number of tasks to skip" minimum(0) default(0)
// @Success 200 {object} models.TodoListResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// ListTodos Mengambil task milik user berdasarkan filter dan pagination.
// @Router /todos [get]
func (h *TodoHandler) ListTodos(w http.ResponseWriter, r *http.Request) {
	principal, ok := todoPrincipal(w, r)
	if !ok {
		return
	}
	filter, err := parseTodoFilter(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	result, err := h.todos.ListTodos(ctx, principal.UserID, filter)
	if err != nil {
		if errors.Is(err, business.ErrInvalidTodoInput) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Filter task tidak valid"})
			return
		}
		log.Printf("Gagal mengambil todo user %d: %v", principal.UserID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengambil daftar task"})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// GetTodo returns a task and its recursive subtask tree.
// @Summary Get to-do details
// @Description Returns a task owned by the authenticated user, its full recursive subtask tree, and completion progress.
// @Tags To-Do
// @Produce json
// @Security BearerAuth
// @Param todo_id path int true "To-do ID" example(1)
// @Success 200 {object} models.TodoDetail
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /todos/{todo_id} [get]
func (h *TodoHandler) GetTodo(w http.ResponseWriter, r *http.Request) {
	principal, todoID, ok := todoRequestIdentity(w, r)
	if !ok {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	detail, err := h.todos.GetTodoDetail(ctx, resourceOwnerID(ctx, principal.UserID), todoID)
	if err != nil {
		if errors.Is(err, business.ErrTodoNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Task tidak ditemukan"})
			return
		}
		log.Printf("Gagal mengambil todo %d: %v", todoID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal mengambil detail task"})
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

// UpdateTodo updates task fields, workflow status, parent, or board position.
// @Summary Update a to-do
// @Description Updates only supplied fields. Set nullable dates or parent_todo_id to null to clear them. Supplying links replaces the task's links; an empty array clears them. Subtasks cannot have their own subtasks, and a task with subtasks cannot be moved under another task. Changing status without a position moves the task to the end of the destination column. A task cannot be marked done while any descendant is still open; reopening a subtask reopens completed ancestors.
// @Tags To-Do
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param todo_id path int true "To-do ID" example(1)
// @Param request body models.UpdateTodoRequest true "Fields to update"
// @Success 200 {object} models.Todo
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} models.TodoCompletionConflict
// @Failure 500 {object} ErrorResponse
// UpdateTodo Memvalidasi perubahan dan tautan task, lalu menyimpan pembaruan.
// @Router /todos/{todo_id} [patch]
func (h *TodoHandler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	principal, todoID, ok := todoRequestIdentity(w, r)
	if !ok {
		return
	}
	var request models.UpdateTodoRequest
	if !decodeJSONBody(w, r, &request) {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	todo, err := h.todos.UpdateTodo(ctx, resourceOwnerID(ctx, principal.UserID), todoID, business.UpdateTodoInput{
		Title: request.Title, Description: request.Description, Status: request.Status,
		Priority: request.Priority, Position: request.Position,
		StartAtSet: request.StartAt.Set, StartAt: request.StartAt.Value,
		DueAtSet: request.DueAt.Set, DueAt: request.DueAt.Value,
		ParentTodoSet: request.ParentTodoID.Set, ParentTodoID: request.ParentTodoID.Value,
		LinksSet: request.Links != nil,
		Links:    pageTodoLinks(request.Links),
	})
	if err != nil {
		var completionConflict *business.TodoCompletionConflictError
		if errors.As(err, &completionConflict) {
			writeJSON(w, http.StatusConflict, models.TodoCompletionConflict{
				Error:            "Task belum dapat diselesaikan",
				OpenSubtaskCount: completionConflict.OpenSubtaskCount,
			})
			return
		}
		if errors.Is(err, business.ErrInvalidTodoInput) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Data perubahan task tidak valid"})
			return
		}
		if errors.Is(err, business.ErrTodoDepthExceeded) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Subtask tidak dapat memiliki subtask; task yang memiliki subtask tidak dapat dipindahkan ke dalam task lain"})
			return
		}
		if errors.Is(err, business.ErrTodoNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Task atau parent task tidak ditemukan"})
			return
		}
		if errors.Is(err, models.ErrPageLinkNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Halaman referensi tidak ditemukan atau bukan milik user"})
			return
		}
		log.Printf("Gagal memperbarui todo %d: %v", todoID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal memperbarui task"})
		return
	}
	writeJSON(w, http.StatusOK, todo)
}

// pageTodoLinks Mengubah parameter links opsional menjadi daftar relasi yang dapat diproses.
func pageTodoLinks(links *[]models.TodoLinkInput) []models.TodoLinkInput {
	if links == nil {
		return nil
	}
	return *links
}

// DeleteTodo deletes a task and all its descendant subtasks.
// @Summary Delete a to-do
// @Description Permanently deletes a task owned by the authenticated user. PostgreSQL cascades deletion to its subtasks.
// @Tags To-Do
// @Produce json
// @Security BearerAuth
// @Param todo_id path int true "To-do ID" example(1)
// @Success 204 "Task deleted"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /todos/{todo_id} [delete]
func (h *TodoHandler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	principal, todoID, ok := todoRequestIdentity(w, r)
	if !ok {
		return
	}
	// Context ini dibatalkan bersama request pemanggil atau saat batas waktu tercapai.
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	if err := h.todos.DeleteTodo(ctx, resourceOwnerID(ctx, principal.UserID), todoID); err != nil {
		if errors.Is(err, business.ErrInvalidTodoInput) {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "ID task tidak valid"})
			return
		}
		if errors.Is(err, business.ErrTodoNotFound) {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "Task tidak ditemukan"})
			return
		}
		log.Printf("Gagal menghapus todo %d: %v", todoID, err)
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: "Gagal menghapus task"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// todoPrincipal Mengambil principal yang telah disimpan middleware autentikasi.
func todoPrincipal(w http.ResponseWriter, r *http.Request) (models.AuthPrincipal, bool) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok || principal.UserID <= 0 {
		writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Token tidak valid atau tidak tersedia"})
		return models.AuthPrincipal{}, false
	}
	return principal, true
}

// todoRequestIdentity Memvalidasi principal dan ID task dari parameter route.
func todoRequestIdentity(w http.ResponseWriter, r *http.Request) (models.AuthPrincipal, int64, bool) {
	principal, ok := todoPrincipal(w, r)
	if !ok {
		return models.AuthPrincipal{}, 0, false
	}
	todoID, err := strconv.ParseInt(r.PathValue("todo_id"), 10, 64)
	if err != nil || todoID <= 0 {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "todo_id harus berupa bilangan bulat positif"})
		return models.AuthPrincipal{}, 0, false
	}
	return principal, todoID, true
}

// decodeJSONBody mendekode jsonbody pada lapisan HTTP API.
func decodeJSONBody(w http.ResponseWriter, r *http.Request, target any) bool {
	// Batasi ukuran body request agar payload besar tidak menghabiskan resource server.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	// Tolak field JSON yang tidak dikenal agar kesalahan nama field mudah diketahui.
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Body JSON tidak valid"})
		return false
	}
	// Pastikan tidak ada nilai JSON kedua setelah object utama; Decode harus berakhir dengan EOF.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "Body harus berisi satu objek JSON"})
		return false
	}
	return true
}

// parseTodoFilter mengurai todo filter pada lapisan HTTP API.
func parseTodoFilter(r *http.Request) (models.TodoListFilter, error) {
	query := r.URL.Query()
	filter := models.TodoListFilter{Search: strings.TrimSpace(query.Get("q")), Limit: 50}
	if value := query.Get("status"); value != "" {
		status := models.TodoStatus(value)
		filter.Status = &status
	}
	if value := query.Get("priority"); value != "" {
		priority := models.TodoPriority(value)
		filter.Priority = &priority
	}
	if value := query.Get("parent_todo_id"); value != "" {
		parentID, err := strconv.ParseInt(value, 10, 64)
		if err != nil || parentID <= 0 {
			return models.TodoListFilter{}, errors.New("parent_todo_id harus berupa bilangan bulat positif")
		}
		filter.ParentTodoID = &parentID
	}
	if value := query.Get("due_after"); value != "" {
		parsed, err := time.Parse(time.RFC3339, value)
		if err != nil {
			return models.TodoListFilter{}, errors.New("due_after harus berformat RFC3339")
		}
		filter.DueAfter = &parsed
	}
	if value := query.Get("due_before"); value != "" {
		parsed, err := time.Parse(time.RFC3339, value)
		if err != nil {
			return models.TodoListFilter{}, errors.New("due_before harus berformat RFC3339")
		}
		filter.DueBefore = &parsed
	}
	if value := query.Get("limit"); value != "" {
		limit, err := strconv.Atoi(value)
		if err != nil || limit < 1 || limit > 100 {
			return models.TodoListFilter{}, errors.New("limit harus antara 1 dan 100")
		}
		filter.Limit = limit
	}
	if value := query.Get("offset"); value != "" {
		offset, err := strconv.Atoi(value)
		if err != nil || offset < 0 {
			return models.TodoListFilter{}, errors.New("offset harus bilangan bulat nol atau lebih")
		}
		filter.Offset = offset
	}
	return filter, nil
}
