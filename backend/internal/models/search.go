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

// GlobalSearchResponse mengelompokkan hasil To-Do dan Pages dalam satu response.
type GlobalSearchResponse struct {
	Query string             `json:"query"`
	Todos []SearchTodoResult `json:"todos"`
	Pages []SearchPageResult `json:"pages"`
}
