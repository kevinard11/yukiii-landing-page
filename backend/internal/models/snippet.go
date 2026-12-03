package models

import (
	"errors"
	"time"
)

var (
	ErrSnippetNotFound       = errors.New("snippet tidak ditemukan")
	ErrSnippetLanguageExists = errors.New("bahasa snippet sudah tersedia")
)

// SnippetLanguage menyimpan kode bahasa dari katalog yang dapat dikembangkan pengguna.
type SnippetLanguage string

// SnippetLanguageOption adalah bahasa yang dapat dipilih saat membuat snippet.
type SnippetLanguageOption struct {
	Code     string `json:"code" example:"rust"`
	Name     string `json:"name" example:"Rust"`
	IsSystem bool   `json:"is_system" example:"false"`
}

// SnippetVisibility menentukan apakah snippet pribadi atau tersedia untuk seluruh user.
type SnippetVisibility string

const (
	SnippetVisibilityPrivate SnippetVisibility = "private"
	SnippetVisibilityShared  SnippetVisibility = "shared"
)

// Snippet menyimpan potongan kode/command beserta akses dan status favorit per user.
type Snippet struct {
	SnippetID   int64             `json:"snippet_id" example:"1"`
	Visibility  SnippetVisibility `json:"visibility" example:"shared"`
	Language    SnippetLanguage   `json:"language" example:"go"`
	Title       string            `json:"title" example:"Run Go tests"`
	Description string            `json:"description" example:"Run all package tests."`
	Content     string            `json:"content" example:"go test ./..."`
	Tags        []string          `json:"tags"`
	IsFavorite  bool              `json:"is_favorite" example:"false"`
	IsEditable  bool              `json:"is_editable" example:"true"`
	IsDeletable bool              `json:"is_deletable"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}
