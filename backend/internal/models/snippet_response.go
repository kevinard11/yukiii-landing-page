package models

import "time"

// SnippetFilter berisi filter pencarian dan pagination untuk daftar snippet.
type SnippetFilter struct {
	Query        string
	Language     *SnippetLanguage
	Visibility   *SnippetVisibility
	FavoriteOnly bool
	Limit        int
	Offset       int
}

// SnippetListResponse membungkus daftar snippet dengan informasi pagination.
type SnippetListResponse struct {
	Items  []Snippet `json:"items"`
	Total  int       `json:"total"`
	Limit  int       `json:"limit"`
	Offset int       `json:"offset"`
}

// DeletedSnippet adalah ringkasan snippet milik user yang telah dihapus.
type DeletedSnippet struct {
	SnippetID  int64             `json:"snippet_id"`
	Visibility SnippetVisibility `json:"visibility"`
	Language   SnippetLanguage   `json:"language"`
	Title      string            `json:"title"`
	DeletedAt  time.Time         `json:"deleted_at"`
}

// DeletedSnippetList membungkus daftar snippet di Trash.
type DeletedSnippetList struct {
	Items  []DeletedSnippet `json:"items"`
	Total  int              `json:"total"`
	Limit  int              `json:"limit"`
	Offset int              `json:"offset"`
}
