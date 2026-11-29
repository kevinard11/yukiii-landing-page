package business

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"example.com/starter/backend/internal/models"
)

var ErrInvalidGlobalSearchQuery = errors.New("kata pencarian tidak valid")

// trashSearchRepository menetapkan operasi penyimpanan yang diperlukan oleh fitur Trash dan pencarian.
type trashSearchRepository interface {
	ListDeletedTodos(context.Context, int64, int, int) ([]models.DeletedTodo, int, error)
	ListDeletedPages(context.Context, int64, int, int) ([]models.DeletedPage, int, error)
	RestoreTodo(context.Context, int64, int64) error
	RestorePage(context.Context, int64, int64) error
	Search(context.Context, int64, string, int) (models.GlobalSearchResponse, error)
}

// TrashSearchService menjalankan aturan bisnis Trash dan pencarian global.
type TrashSearchService struct{ data trashSearchRepository }

// NewTrashSearchService membuat service Trash dan pencarian global.
func NewTrashSearchService(data trashSearchRepository) *TrashSearchService {
	return &TrashSearchService{data: data}
}

// ListDeletedTodos mengembalikan To-Do terhapus dengan batas pagination yang aman.
func (s *TrashSearchService) ListDeletedTodos(ctx context.Context, userID int64, limit, offset int) (models.DeletedTodoList, error) {
	if userID <= 0 || limit < 1 || limit > 100 || offset < 0 {
		return models.DeletedTodoList{}, errors.New("parameter Trash To-Do tidak valid")
	}
	items, total, err := s.data.ListDeletedTodos(ctx, userID, limit, offset)
	if err != nil {
		return models.DeletedTodoList{}, fmt.Errorf("list deleted todos: %w", err)
	}
	return models.DeletedTodoList{Items: items, Total: total, Limit: limit, Offset: offset}, nil
}

// ListDeletedPages mengembalikan Pages terhapus dengan batas pagination yang aman.
func (s *TrashSearchService) ListDeletedPages(ctx context.Context, userID int64, limit, offset int) (models.DeletedPageList, error) {
	if userID <= 0 || limit < 1 || limit > 100 || offset < 0 {
		return models.DeletedPageList{}, errors.New("parameter Trash Pages tidak valid")
	}
	items, total, err := s.data.ListDeletedPages(ctx, userID, limit, offset)
	if err != nil {
		return models.DeletedPageList{}, fmt.Errorf("list deleted pages: %w", err)
	}
	return models.DeletedPageList{Items: items, Total: total, Limit: limit, Offset: offset}, nil
}

// RestoreTodo memulihkan task milik user beserta turunan yang terhapus dalam satu aksi hapus.
func (s *TrashSearchService) RestoreTodo(ctx context.Context, userID, todoID int64) error {
	if userID <= 0 || todoID <= 0 {
		return models.ErrTrashItemNotFound
	}
	if err := s.data.RestoreTodo(ctx, userID, todoID); err != nil {
		return fmt.Errorf("restore todo: %w", err)
	}
	return nil
}

// RestorePage memulihkan konten teks halaman dan relasi yang masih valid.
func (s *TrashSearchService) RestorePage(ctx context.Context, userID, pageID int64) error {
	if userID <= 0 || pageID <= 0 {
		return models.ErrTrashItemNotFound
	}
	if err := s.data.RestorePage(ctx, userID, pageID); err != nil {
		return fmt.Errorf("restore page: %w", err)
	}
	return nil
}

// Search mencari To-Do, Pages, dan target yang terhubung untuk user yang sedang login.
func (s *TrashSearchService) Search(ctx context.Context, userID int64, query string) (models.GlobalSearchResponse, error) {
	query = strings.TrimSpace(query)
	if userID <= 0 || utf8.RuneCountInString(query) < 2 || utf8.RuneCountInString(query) > 100 {
		return models.GlobalSearchResponse{}, ErrInvalidGlobalSearchQuery
	}
	result, err := s.data.Search(ctx, userID, query, 20)
	if err != nil {
		return models.GlobalSearchResponse{}, fmt.Errorf("global search: %w", err)
	}
	return result, nil
}
