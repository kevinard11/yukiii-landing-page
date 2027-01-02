package models

import "time"

// SearchTodoResult berisi ringkasan To-Do dan tautan aktif yang cocok dengan pencarian.
type SearchTodoResult struct {
	TodoID      int64        `json:"todo_id"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Status      TodoStatus   `json:"status"`
	Priority    TodoPriority `json:"priority"`
	Path        string       `json:"path"`
	Links       []TodoLink   `json:"links"`
}

// SearchPageResult berisi ringkasan Pages dan To-Do yang terhubung.
type SearchPageResult struct {
	PageID      int64        `json:"page_id"`
	Title       string       `json:"title"`
	UpdatedAt   time.Time    `json:"updated_at"`
	Path        string       `json:"path"`
	LinkedTodos []LinkedTodo `json:"linked_todos"`
}

// WorkspaceItem berisi metadata navigasi, tanpa isi dokumen, foto, atau surat pribadi.
type WorkspaceItem struct {
	Feature  string `json:"feature"`
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Detail   string `json:"detail"`
	Position int64  `json:"position,omitempty"`
	Moment   string `json:"moment,omitempty"`
}

type GlobalSearchResponse struct {
	Workspace []WorkspaceItem    `json:"workspace"`
	Query     string             `json:"query"`
	Todos     []SearchTodoResult `json:"todos"`
	Pages     []SearchPageResult `json:"pages"`
}
