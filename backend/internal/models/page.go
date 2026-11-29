package models

import (
	"errors"
	"time"
)

var ErrPageNotFound = errors.New("halaman tidak ditemukan")

// Page is a structured document owned by a KevInside user.
type Page struct {
	PageID      int64        `json:"page_id" example:"1"`
	UserID      int64        `json:"user_id" example:"12"`
	Title       string       `json:"title" example:"Catatan Proyek"`
	Content     PageDocument `json:"content"`
	LinkedTodos []LinkedTodo `json:"linked_todos"`
	IsFavorite  bool         `json:"is_favorite" example:"false"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// PageDetail includes registered image metadata used by the editor.
type PageDetail struct {
	Page
	Images []PageImage `json:"images"`
}

// PageListResponse is a paginated list of pages owned by one user.
type PageListResponse struct {
	Items  []Page `json:"items"`
	Total  int    `json:"total" example:"27"`
	Limit  int    `json:"limit" example:"50"`
	Offset int    `json:"offset" example:"0"`
}

// PageImageAccess adds a short-lived URL to page image metadata.
type PageImageAccess struct {
	PageImage
	AccessURL    string    `json:"access_url" example:"https://minio.example/..."`
	URLExpiresAt time.Time `json:"url_expires_at"`
}
