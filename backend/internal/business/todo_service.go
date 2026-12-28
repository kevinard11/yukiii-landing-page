package business

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"example.com/starter/backend/internal/models"
)

var (
	ErrInvalidTodoInput    = errors.New("data todo tidak valid")
	ErrTodoNotFound        = models.ErrTodoNotFound
	ErrTodoHasOpenSubtasks = errors.New("todo memiliki subtugas yang belum selesai")
	ErrTodoDepthExceeded   = models.ErrTodoDepthExceeded
)

// TodoCompletionConflictError menyimpan state yang dibutuhkan fitur task penyelesaian konflik error.
type TodoCompletionConflictError struct {
	OpenSubtaskCount int64
}

// Error mengembalikan pesan error.
func (e *TodoCompletionConflictError) Error() string { return ErrTodoHasOpenSubtasks.Error() }

// Is membandingkan error ini dengan sentinel error TodoCompletionConflict.
func (e *TodoCompletionConflictError) Is(target error) bool { return target == ErrTodoHasOpenSubtasks }

const (
	maxTodoTitleLength       = 200
	maxTodoDescriptionLength = 10000
	maxTodoSearchLength      = 200
	defaultTodoPageSize      = 50
	maxTodoPageSize          = 100
)

// CreateTodoInput menampung data input untuk operasi create task input.
type CreateTodoInput struct {
	ParentTodoID *int64
	Title        string
	Description  string
	Status       models.TodoStatus
	Priority     models.TodoPriority
	Position     *int64
	StartAt      *time.Time
	DueAt        *time.Time
	Links        []models.TodoLinkInput
}

// UpdateTodoInput menampung data input untuk operasi update task input.
type UpdateTodoInput struct {
	Title         *string
	Description   *string
	Status        *models.TodoStatus
	Priority      *models.TodoPriority
	Position      *int64
	StartAtSet    bool
	StartAt       *time.Time
	DueAtSet      bool
	DueAt         *time.Time
	ParentTodoSet bool
	ParentTodoID  *int64
	LinksSet      bool
	Links         []models.TodoLinkInput
}

type todoReader interface {
	ListTodos(ctx context.Context, userID int64, filter models.TodoListFilter) ([]models.Todo, int64, error)
	GetTodoByID(ctx context.Context, userID, todoID int64) (models.Todo, error)
	GetTodoDescendants(ctx context.Context, userID, todoID int64) ([]models.TodoDescendant, error)
}

// Pembuatan dan perubahan task memerlukan pembacaan induk untuk validasi hierarki.
type todoWriter interface {
	GetTodoByID(ctx context.Context, userID, todoID int64) (models.Todo, error)
	CreateTodo(ctx context.Context, todo models.Todo, position *int64, links []models.TodoLinkInput) (models.Todo, error)
	UpdateTodo(ctx context.Context, userID, todoID int64, changes models.TodoChanges) (models.Todo, int64, error)
	DeleteTodo(ctx context.Context, userID, todoID int64) error
}

type todoRepository interface {
	todoReader
	todoWriter
}

type todoQueries struct {
	todos todoReader
}

type TodoService struct {
	todoQueries
	todos todoWriter
}

// NewTodoService membuat todo service dan menyiapkan dependency yang dibutuhkan.
func NewTodoService(todos todoRepository) *TodoService {
	return &TodoService{todoQueries: todoQueries{todos: todos}, todos: todos}
}

// CreateTodo Memvalidasi input dan aturan hierarki task, lalu menyimpan task beserta tautannya.
func (s *TodoService) CreateTodo(ctx context.Context, userID int64, input CreateTodoInput) (models.Todo, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	if userID <= 0 || input.Title == "" || utf8.RuneCountInString(input.Title) > maxTodoTitleLength || utf8.RuneCountInString(input.Description) > maxTodoDescriptionLength {
		return models.Todo{}, ErrInvalidTodoInput
	}
	if input.Status == "" {
		input.Status = models.TodoStatusTodo
	}
	if input.Priority == "" {
		input.Priority = models.TodoPriorityMedium
	}
	if !validTodoStatus(input.Status) || !validTodoPriority(input.Priority) || (input.Position != nil && *input.Position < 0) || !validTodoDates(input.StartAt, input.DueAt) {
		return models.Todo{}, ErrInvalidTodoInput
	}
	links, err := normalizeTodoLinks(input.Links)
	if err != nil {
		return models.Todo{}, err
	}
	if input.ParentTodoID != nil {
		if *input.ParentTodoID <= 0 {
			return models.Todo{}, ErrInvalidTodoInput
		}
		parent, err := s.todos.GetTodoByID(ctx, userID, *input.ParentTodoID)
		if err != nil {
			return models.Todo{}, fmt.Errorf("parent todo milik user tidak ditemukan: %w", err)
		}
		if parent.ParentTodoID != nil {
			return models.Todo{}, ErrTodoDepthExceeded
		}
	}

	todo := models.Todo{
		UserID:       userID,
		ParentTodoID: input.ParentTodoID,
		Title:        input.Title,
		Description:  input.Description,
		Status:       input.Status,
		Priority:     input.Priority,
		StartAt:      input.StartAt,
		DueAt:        input.DueAt,
	}
	if input.Status == models.TodoStatusDone {
		completedAt := time.Now().UTC()
		todo.CompletedAt = &completedAt
	}
	created, err := s.todos.CreateTodo(ctx, todo, input.Position, links)
	if err != nil {
		return models.Todo{}, fmt.Errorf("buat todo: %w", err)
	}
	return created, nil
}

// ListTodos Mengambil task milik user berdasarkan filter dan pagination.
func (s *todoQueries) ListTodos(ctx context.Context, userID int64, filter models.TodoListFilter) (models.TodoListResponse, error) {
	if userID <= 0 || (filter.Status != nil && !validTodoStatus(*filter.Status)) || (filter.Priority != nil && !validTodoPriority(*filter.Priority)) || (filter.ParentTodoID != nil && *filter.ParentTodoID <= 0) || filter.Offset < 0 || utf8.RuneCountInString(filter.Search) > maxTodoSearchLength {
		return models.TodoListResponse{}, ErrInvalidTodoInput
	}
	if filter.DueAfter != nil && filter.DueBefore != nil && filter.DueBefore.Before(*filter.DueAfter) {
		return models.TodoListResponse{}, ErrInvalidTodoInput
	}
	if filter.Limit == 0 {
		filter.Limit = defaultTodoPageSize
	}
	if filter.Limit < 1 || filter.Limit > maxTodoPageSize {
		return models.TodoListResponse{}, ErrInvalidTodoInput
	}
	filter.Search = strings.TrimSpace(filter.Search)
	items, total, err := s.todos.ListTodos(ctx, userID, filter)
	if err != nil {
		return models.TodoListResponse{}, fmt.Errorf("ambil daftar todo user %d: %w", userID, err)
	}
	if items == nil {
		items = []models.Todo{}
	}
	return models.TodoListResponse{Items: items, Total: total, Limit: filter.Limit, Offset: filter.Offset}, nil
}

// GetTodoDetail Menyusun detail task, subtask, dan progres penyelesaiannya.
func (s *todoQueries) GetTodoDetail(ctx context.Context, userID, todoID int64) (models.TodoDetail, error) {
	if userID <= 0 || todoID <= 0 {
		return models.TodoDetail{}, ErrInvalidTodoInput
	}
	todo, err := s.todos.GetTodoByID(ctx, userID, todoID)
	if err != nil {
		return models.TodoDetail{}, fmt.Errorf("ambil todo %d: %w", todoID, err)
	}
	descendants, err := s.todos.GetTodoDescendants(ctx, userID, todoID)
	if err != nil {
		return models.TodoDetail{}, fmt.Errorf("ambil turunan todo %d: %w", todoID, err)
	}
	return buildTodoDetail(todo, descendants), nil
}

// buildTodoDetail menyusun task detail sesuai aturan bisnis aplikasi.
func buildTodoDetail(todo models.Todo, descendants []models.TodoDescendant) models.TodoDetail {
	children := make(map[int64][]models.Todo, len(descendants))
	for _, descendant := range descendants {
		if descendant.ParentTodoID != nil {
			children[*descendant.ParentTodoID] = append(children[*descendant.ParentTodoID], descendant.Todo)
		}
	}
	return buildTodoNode(todo, children)
}

// buildTodoNode menyusun task node sesuai aturan bisnis aplikasi.
func buildTodoNode(todo models.Todo, children map[int64][]models.Todo) models.TodoDetail {
	detail := models.TodoDetail{Todo: todo, Subtasks: []models.TodoDetail{}}
	for _, childTodo := range children[todo.TodoID] {
		child := buildTodoNode(childTodo, children)
		detail.Subtasks = append(detail.Subtasks, child)
	}
	computeTodoProgress(&detail)
	return detail
}

// computeTodoProgress menghitung task progres sesuai aturan bisnis aplikasi.
func computeTodoProgress(detail *models.TodoDetail) {
	detail.SubtaskCount = len(detail.Subtasks)
	detail.CompletedSubtaskCount = 0
	detail.DescendantCount = len(detail.Subtasks)
	detail.CompletedDescendantCount = 0
	for i := range detail.Subtasks {
		computeTodoProgress(&detail.Subtasks[i])
		child := &detail.Subtasks[i]
		detail.DescendantCount += child.DescendantCount
		if child.Status == models.TodoStatusDone {
			detail.CompletedSubtaskCount++
		}
		detail.CompletedDescendantCount += child.CompletedDescendantCount
		if child.Status == models.TodoStatusDone {
			detail.CompletedDescendantCount++
		}
	}
	if detail.DescendantCount > 0 {
		detail.ProgressPercent = detail.CompletedDescendantCount * 100 / detail.DescendantCount
	}
}

// UpdateTodo Memvalidasi perubahan dan tautan task, lalu menyimpan pembaruan.
func (s *TodoService) UpdateTodo(ctx context.Context, userID, todoID int64, input UpdateTodoInput) (models.Todo, error) {
	if userID <= 0 || todoID <= 0 {
		return models.Todo{}, ErrInvalidTodoInput
	}
	if input.Title == nil && input.Description == nil && input.Status == nil && input.Priority == nil && input.Position == nil && !input.StartAtSet && !input.DueAtSet && !input.ParentTodoSet && !input.LinksSet {
		return models.Todo{}, ErrInvalidTodoInput
	}
	if input.LinksSet {
		links, err := normalizeTodoLinks(input.Links)
		if err != nil {
			return models.Todo{}, err
		}
		input.Links = links
	}
	current, err := s.todos.GetTodoByID(ctx, userID, todoID)
	if err != nil {
		return models.Todo{}, fmt.Errorf("todo tidak ditemukan: %w", err)
	}
	if input.Title != nil {
		title := strings.TrimSpace(*input.Title)
		if title == "" || utf8.RuneCountInString(title) > maxTodoTitleLength {
			return models.Todo{}, ErrInvalidTodoInput
		}
		input.Title = &title
	}
	if input.Description != nil {
		description := strings.TrimSpace(*input.Description)
		if utf8.RuneCountInString(description) > maxTodoDescriptionLength {
			return models.Todo{}, ErrInvalidTodoInput
		}
		input.Description = &description
	}
	if (input.Status != nil && !validTodoStatus(*input.Status)) || (input.Priority != nil && !validTodoPriority(*input.Priority)) || (input.Position != nil && *input.Position < 0) {
		return models.Todo{}, ErrInvalidTodoInput
	}
	startAt := current.StartAt
	if input.StartAtSet {
		startAt = input.StartAt
	}
	dueAt := current.DueAt
	if input.DueAtSet {
		dueAt = input.DueAt
	}
	if !validTodoDates(startAt, dueAt) {
		return models.Todo{}, ErrInvalidTodoInput
	}
	if input.ParentTodoSet && input.ParentTodoID != nil {
		if *input.ParentTodoID <= 0 || *input.ParentTodoID == todoID {
			return models.Todo{}, ErrInvalidTodoInput
		}
		parent, err := s.todos.GetTodoByID(ctx, userID, *input.ParentTodoID)
		if err != nil {
			return models.Todo{}, fmt.Errorf("parent todo milik user tidak ditemukan: %w", err)
		}
		if parent.ParentTodoID != nil {
			return models.Todo{}, ErrTodoDepthExceeded
		}
	}

	updated, openSubtaskCount, err := s.todos.UpdateTodo(ctx, userID, todoID, models.TodoChanges{
		Title: input.Title, Description: input.Description, Status: input.Status, Priority: input.Priority,
		Position: input.Position, StartAtSet: input.StartAtSet, StartAt: input.StartAt,
		DueAtSet: input.DueAtSet, DueAt: input.DueAt,
		ParentTodoSet: input.ParentTodoSet, ParentTodoID: input.ParentTodoID,
		LinksSet: input.LinksSet, Links: input.Links,
	})
	if err != nil {
		if errors.Is(err, models.ErrTodoCycle) || errors.Is(err, models.ErrTodoDatesInvalid) {
			return models.Todo{}, ErrInvalidTodoInput
		}
		if errors.Is(err, models.ErrTodoDepthExceeded) {
			return models.Todo{}, ErrTodoDepthExceeded
		}
		return models.Todo{}, fmt.Errorf("perbarui todo %d: %w", todoID, err)
	}
	if openSubtaskCount > 0 {
		return models.Todo{}, &TodoCompletionConflictError{OpenSubtaskCount: openSubtaskCount}
	}
	return updated, nil
}

// normalizeTodoLinks Memvalidasi dan menormalkan tautan halaman atau URL publik pada task.
func normalizeTodoLinks(links []models.TodoLinkInput) ([]models.TodoLinkInput, error) {
	if len(links) > 50 {
		return nil, ErrInvalidTodoInput
	}
	result := make([]models.TodoLinkInput, len(links))
	seenPages := make(map[int64]struct{}, len(links))
	seenURLs := make(map[string]struct{}, len(links))
	for i, link := range links {
		link.Title = strings.TrimSpace(link.Title)
		if utf8.RuneCountInString(link.Title) > 200 {
			return nil, ErrInvalidTodoInput
		}
		switch link.Type {
		case "page":
			if link.PageID == nil || *link.PageID <= 0 || strings.TrimSpace(link.URL) != "" {
				return nil, ErrInvalidTodoInput
			}
			if _, exists := seenPages[*link.PageID]; exists {
				return nil, ErrInvalidTodoInput
			}
			seenPages[*link.PageID] = struct{}{}
			link.Title = ""
		case "url":
			if link.PageID != nil {
				return nil, ErrInvalidTodoInput
			}
			parsed, err := url.Parse(strings.TrimSpace(link.URL))
			if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" || parsed.User != nil || len(parsed.String()) > 2048 {
				return nil, ErrInvalidTodoInput
			}
			link.URL = parsed.String()
			if _, exists := seenURLs[link.URL]; exists {
				return nil, ErrInvalidTodoInput
			}
			seenURLs[link.URL] = struct{}{}
		default:
			return nil, ErrInvalidTodoInput
		}
		result[i] = link
	}
	return result, nil
}

// DeleteTodo menghapus task sesuai aturan bisnis aplikasi.
func (s *TodoService) DeleteTodo(ctx context.Context, userID, todoID int64) error {
	if userID <= 0 || todoID <= 0 {
		return ErrInvalidTodoInput
	}
	if err := s.todos.DeleteTodo(ctx, userID, todoID); err != nil {
		return fmt.Errorf("hapus todo %d milik user %d: %w", todoID, userID, err)
	}
	return nil
}

// validTodoStatus Memastikan status task termasuk nilai workflow yang didukung.
func validTodoStatus(status models.TodoStatus) bool {
	switch status {
	case models.TodoStatusTodo, models.TodoStatusInProgress, models.TodoStatusBlocked, models.TodoStatusDone:
		return true
	default:
		return false
	}
}

// validTodoPriority Memastikan prioritas task termasuk nilai yang didukung.
func validTodoPriority(priority models.TodoPriority) bool {
	switch priority {
	case models.TodoPriorityLow, models.TodoPriorityMedium, models.TodoPriorityHigh, models.TodoPriorityUrgent:
		return true
	default:
		return false
	}
}

// validTodoDates Memastikan tanggal mulai dan jatuh tempo task konsisten.
func validTodoDates(startAt, dueAt *time.Time) bool {
	return startAt == nil || dueAt == nil || !dueAt.Before(*startAt)
}
