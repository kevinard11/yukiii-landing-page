package models

import (
	"errors"
	"time"
)

var (
	ErrTrashItemNotFound         = errors.New("data Trash tidak ditemukan")
	ErrTrashParentActiveRequired = errors.New("pulihkan task induk terlebih dahulu")
)

// DeletedTodo menyimpan ringkasan task yang berada di Trash.
type DeletedTodo struct {
	TodoID       int64        `json:"todo_id"`
	ParentTodoID *int64       `json:"parent_todo_id,omitempty"`
	Title        string       `json:"title"`
	Description  string       `json:"description"`
	Status       TodoStatus   `json:"status"`
	Priority     TodoPriority `json:"priority"`
	DeletedAt    time.Time    `json:"deleted_at"`
}

// DeletedPage menyimpan ringkasan halaman yang berada di Trash.
type DeletedPage struct {
	PageID    int64     `json:"page_id"`
	Title     string    `json:"title"`
	DeletedAt time.Time `json:"deleted_at"`
}

// DeletedTodoList membungkus daftar To-Do terhapus dengan pagination.
type DeletedTodoList struct {
	Items  []DeletedTodo `json:"items"`
	Total  int           `json:"total"`
	Limit  int           `json:"limit"`
	Offset int           `json:"offset"`
}

// DeletedPageList membungkus daftar Pages terhapus dengan pagination.
type DeletedPageList struct {
	Items  []DeletedPage `json:"items"`
	Total  int           `json:"total"`
	Limit  int           `json:"limit"`
	Offset int           `json:"offset"`
}
