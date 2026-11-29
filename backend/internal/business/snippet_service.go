package business

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"example.com/starter/backend/internal/models"
)

var ErrInvalidSnippetInput = errors.New("data snippet tidak valid")

const (
	maxSnippetTitleLength       = 160
	maxSnippetDescriptionLength = 500
	maxSnippetContentLength     = 20000
	maxSnippetTags              = 20
	maxSnippetPageSize          = 100
)

// snippetRepository menetapkan operasi persistence untuk fitur snippet.
type snippetRepository interface {
	ListLanguages(context.Context) ([]models.SnippetLanguageOption, error)
	CreateLanguage(context.Context, int64, string, string) (models.SnippetLanguageOption, error)
	LanguageExists(context.Context, string) (bool, error)
	ListSnippets(context.Context, int64, models.SnippetFilter) ([]models.Snippet, int, error)
	GetSnippetByID(context.Context, int64, int64) (models.Snippet, error)
	CreateSnippet(context.Context, int64, models.Snippet) (models.Snippet, error)
	UpdateSnippet(context.Context, int64, int64, models.UpdateSnippetRequest) (models.Snippet, error)
	DeleteSnippet(context.Context, int64, int64) error
	ListDeletedSnippets(context.Context, int64, int, int) ([]models.DeletedSnippet, int, error)
	RestoreSnippet(context.Context, int64, int64) error
	SetFavorite(context.Context, int64, int64) error
	RemoveFavorite(context.Context, int64, int64) error
}

// SnippetService memvalidasi dan menjalankan use case snippet library.
type SnippetService struct{ snippets snippetRepository }

// NewSnippetService membuat service snippet dengan repository yang diperlukan.
func NewSnippetService(snippets snippetRepository) *SnippetService {
	return &SnippetService{snippets: snippets}
}

// ListLanguages mengembalikan katalog bahasa aktif yang digunakan semua pengguna.
func (s *SnippetService) ListLanguages(ctx context.Context) ([]models.SnippetLanguageOption, error) {
	items, err := s.snippets.ListLanguages(ctx)
	if err != nil {
		return nil, fmt.Errorf("list snippet languages: %w", err)
	}
	return items, nil
}

// CreateLanguage menambahkan bahasa global baru agar langsung tersedia untuk semua user.
func (s *SnippetService) CreateLanguage(ctx context.Context, userID int64, input models.CreateSnippetLanguageRequest) (models.SnippetLanguageOption, error) {
	name := strings.TrimSpace(input.Name)
	if userID <= 0 || !validSnippetText(name, 64, false) {
		return models.SnippetLanguageOption{}, ErrInvalidSnippetInput
	}
	code := snippetLanguageCode(name)
	if code == "" || len(code) > 64 {
		return models.SnippetLanguageOption{}, ErrInvalidSnippetInput
	}
	item, err := s.snippets.CreateLanguage(ctx, userID, name, code)
	if err != nil {
		return models.SnippetLanguageOption{}, fmt.Errorf("create snippet language: %w", err)
	}
	return item, nil
}

// List memvalidasi filter lalu mengambil snippet pribadi dan bersama yang boleh dilihat user.
func (s *SnippetService) List(ctx context.Context, userID int64, filter models.SnippetFilter) (models.SnippetListResponse, error) {
	filter.Query = strings.TrimSpace(filter.Query)
	if userID <= 0 || utf8.RuneCountInString(filter.Query) > 100 || filter.Limit < 1 ||
		filter.Limit > maxSnippetPageSize || filter.Offset < 0 ||
		(filter.Visibility != nil && !validSnippetVisibility(*filter.Visibility)) {
		return models.SnippetListResponse{}, ErrInvalidSnippetInput
	}
	items, total, err := s.snippets.ListSnippets(ctx, userID, filter)
	if err != nil {
		return models.SnippetListResponse{}, fmt.Errorf("list snippets: %w", err)
	}
	if items == nil {
		items = []models.Snippet{}
	}
	return models.SnippetListResponse{Items: items, Total: total, Limit: filter.Limit, Offset: filter.Offset}, nil
}

// Get mengambil snippet yang shared atau private milik user.
func (s *SnippetService) Get(ctx context.Context, userID, snippetID int64) (models.Snippet, error) {
	if userID <= 0 || snippetID <= 0 {
		return models.Snippet{}, models.ErrSnippetNotFound
	}
	item, err := s.snippets.GetSnippetByID(ctx, userID, snippetID)
	if err != nil {
		return models.Snippet{}, fmt.Errorf("get snippet: %w", err)
	}
	return item, nil
}

// Create memvalidasi konten sebelum menyimpan snippet milik user.
func (s *SnippetService) Create(ctx context.Context, userID int64, input models.CreateSnippetRequest) (models.Snippet, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)
	input.Content = strings.TrimSpace(input.Content)
	if input.Visibility == "" {
		input.Visibility = models.SnippetVisibilityPrivate
	}
	tags, err := normalizeSnippetTags(input.Tags)
	if err != nil || userID <= 0 || len(input.Language) == 0 || len(input.Language) > 64 ||
		!validSnippetVisibility(input.Visibility) || !validSnippetText(input.Title, maxSnippetTitleLength, false) ||
		!validSnippetText(input.Description, maxSnippetDescriptionLength, true) ||
		!validSnippetText(input.Content, maxSnippetContentLength, false) {
		return models.Snippet{}, ErrInvalidSnippetInput
	}
	languageExists, languageErr := s.snippets.LanguageExists(ctx, string(input.Language))
	if languageErr != nil {
		return models.Snippet{}, fmt.Errorf("check snippet language: %w", languageErr)
	}
	if !languageExists {
		return models.Snippet{}, ErrInvalidSnippetInput
	}
	item, err := s.snippets.CreateSnippet(ctx, userID, models.Snippet{
		Visibility: input.Visibility, Language: input.Language, Title: input.Title,
		Description: input.Description, Content: input.Content, Tags: tags,
	})
	if err != nil {
		return models.Snippet{}, fmt.Errorf("create snippet: %w", err)
	}
	return item, nil
}

// Update memeriksa field PATCH yang dikirim sebelum repository membatasi perubahan ke pemilik.
func (s *SnippetService) Update(ctx context.Context, userID, snippetID int64, input models.UpdateSnippetRequest) (models.Snippet, error) {
	if userID <= 0 || snippetID <= 0 || (input.Visibility == nil && input.Language == nil && input.Title == nil &&
		input.Description == nil && input.Content == nil && input.Tags == nil) {
		return models.Snippet{}, ErrInvalidSnippetInput
	}
	if input.Visibility != nil && !validSnippetVisibility(*input.Visibility) {
		return models.Snippet{}, ErrInvalidSnippetInput
	}
	if input.Language != nil {
		valid, err := s.snippets.LanguageExists(ctx, string(*input.Language))
		if err != nil {
			return models.Snippet{}, fmt.Errorf("check snippet language: %w", err)
		}
		if !valid {
			return models.Snippet{}, ErrInvalidSnippetInput
		}
	}
	if input.Title != nil {
		value := strings.TrimSpace(*input.Title)
		if !validSnippetText(value, maxSnippetTitleLength, false) {
			return models.Snippet{}, ErrInvalidSnippetInput
		}
		input.Title = &value
	}
	if input.Description != nil {
		value := strings.TrimSpace(*input.Description)
		if !validSnippetText(value, maxSnippetDescriptionLength, true) {
			return models.Snippet{}, ErrInvalidSnippetInput
		}
		input.Description = &value
	}
	if input.Content != nil {
		value := strings.TrimSpace(*input.Content)
		if !validSnippetText(value, maxSnippetContentLength, false) {
			return models.Snippet{}, ErrInvalidSnippetInput
		}
		input.Content = &value
	}
	if input.Tags != nil {
		tags, err := normalizeSnippetTags(*input.Tags)
		if err != nil {
			return models.Snippet{}, err
		}
		input.Tags = &tags
	}
	item, err := s.snippets.UpdateSnippet(ctx, userID, snippetID, input)
	if err != nil {
		return models.Snippet{}, fmt.Errorf("update snippet: %w", err)
	}
	return item, nil
}

// Delete soft-deletes an owned snippet so it can later be restored from Trash.
func (s *SnippetService) Delete(ctx context.Context, userID, snippetID int64) error {
	if userID <= 0 || snippetID <= 0 {
		return models.ErrSnippetNotFound
	}
	if err := s.snippets.DeleteSnippet(ctx, userID, snippetID); err != nil {
		return fmt.Errorf("delete snippet: %w", err)
	}
	return nil
}

// ListTrash lists only deleted snippets originally owned by the requesting user.
func (s *SnippetService) ListTrash(ctx context.Context, userID int64, limit, offset int) (models.DeletedSnippetList, error) {
	if userID <= 0 || limit < 1 || limit > maxSnippetPageSize || offset < 0 {
		return models.DeletedSnippetList{}, ErrInvalidSnippetInput
	}
	items, total, err := s.snippets.ListDeletedSnippets(ctx, userID, limit, offset)
	if err != nil {
		return models.DeletedSnippetList{}, fmt.Errorf("list deleted snippets: %w", err)
	}
	if items == nil {
		items = []models.DeletedSnippet{}
	}
	return models.DeletedSnippetList{Items: items, Total: total, Limit: limit, Offset: offset}, nil
}

// Restore mengembalikan snippet milik user dari Trash.
func (s *SnippetService) Restore(ctx context.Context, userID, snippetID int64) error {
	if userID <= 0 || snippetID <= 0 {
		return models.ErrSnippetNotFound
	}
	if err := s.snippets.RestoreSnippet(ctx, userID, snippetID); err != nil {
		return fmt.Errorf("restore snippet: %w", err)
	}
	return nil
}

// SetFavorite memfavoritkan snippet hanya untuk sesi user peminta.
func (s *SnippetService) SetFavorite(ctx context.Context, userID, snippetID int64) error {
	if userID <= 0 || snippetID <= 0 {
		return models.ErrSnippetNotFound
	}
	if err := s.snippets.SetFavorite(ctx, userID, snippetID); err != nil {
		return fmt.Errorf("favorite snippet: %w", err)
	}
	return nil
}

// RemoveFavorite menghapus favorit pribadi tanpa mengubah status snippet milik user lain.
func (s *SnippetService) RemoveFavorite(ctx context.Context, userID, snippetID int64) error {
	if userID <= 0 || snippetID <= 0 {
		return models.ErrSnippetNotFound
	}
	if err := s.snippets.RemoveFavorite(ctx, userID, snippetID); err != nil {
		return fmt.Errorf("remove snippet favorite: %w", err)
	}
	return nil
}

// snippetLanguageCode membuat kode URL-safe yang stabil dari nama bahasa.
func snippetLanguageCode(name string) string {
	var code strings.Builder
	separator := false
	for _, r := range strings.ToLower(name) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			if separator && code.Len() > 0 {
				code.WriteByte('-')
			}
			code.WriteRune(r)
			separator = false
		} else {
			separator = true
		}
	}
	return code.String()
}

// validSnippetVisibility membatasi snippet ke akses pribadi atau shared.
func validSnippetVisibility(visibility models.SnippetVisibility) bool {
	return visibility == models.SnippetVisibilityPrivate || visibility == models.SnippetVisibilityShared
}

// validSnippetText mengecek panjang teks dan kewajiban isinya.
func validSnippetText(value string, maxLength int, optional bool) bool {
	length := utf8.RuneCountInString(value)
	return utf8.ValidString(value) && length <= maxLength && (optional || length > 0)
}

// normalizeSnippetTags merapikan, membatasi, dan menghapus duplikasi tag.
func normalizeSnippetTags(tags []string) ([]string, error) {
	if len(tags) > maxSnippetTags {
		return nil, ErrInvalidSnippetInput
	}
	normalized := make([]string, 0, len(tags))
	seen := make(map[string]struct{}, len(tags))
	for _, tag := range tags {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag == "" {
			continue
		}
		if utf8.RuneCountInString(tag) > 32 {
			return nil, ErrInvalidSnippetInput
		}
		if _, exists := seen[tag]; exists {
			continue
		}
		seen[tag] = struct{}{}
		normalized = append(normalized, tag)
	}
	return normalized, nil
}
