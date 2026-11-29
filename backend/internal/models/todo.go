package models

import (
	"errors"
	"time"
)

var (
	ErrTodoNotFound      = errors.New("todo tidak ditemukan")
	ErrTodoCycle         = errors.New("todo hierarchy cycle")
	ErrTodoDatesInvalid  = errors.New("tanggal todo tidak valid")
	ErrTodoDepthExceeded = errors.New("subtask tidak dapat memiliki subtask")
)

var ErrPageLinkNotFound = errors.New("halaman referensi tidak ditemukan")

// TodoStatus represents a task's workflow state on the user's board.
type TodoStatus string

const (
	TodoStatusTodo       TodoStatus = "todo"
	TodoStatusInProgress TodoStatus = "in_progress"
	TodoStatusBlocked    TodoStatus = "blocked"
	TodoStatusDone       TodoStatus = "done"
)

// TodoPriority represents the task's importance.
type TodoPriority string

const (
	TodoPriorityLow    TodoPriority = "low"
	TodoPriorityMedium TodoPriority = "medium"
	TodoPriorityHigh   TodoPriority = "high"
	TodoPriorityUrgent TodoPriority = "urgent"
)

// Todo is a task owned by a user. ParentTodoID links a task to its parent,
// while Position determines its order within a status column or subtask list.
type Todo struct {
	TodoID       int64        `json:"todo_id" example:"1"`
	UserID       int64        `json:"user_id" example:"12"`
	ParentTodoID *int64       `json:"parent_todo_id,omitempty" example:"3"`
	Title        string       `json:"title" example:"Siapkan environment development"`
	Description  string       `json:"description" example:"Pasang dependency dan konfigurasi lokal"`
	Status       TodoStatus   `json:"status" example:"in_progress"`
	Priority     TodoPriority `json:"priority" example:"high"`
	Position     int64        `json:"position" example:"1024"`
	StartAt      *time.Time   `json:"start_at,omitempty" format:"date-time"`
	DueAt        *time.Time   `json:"due_at,omitempty" format:"date-time"`
	CompletedAt  *time.Time   `json:"completed_at,omitempty" format:"date-time"`
	Links        []TodoLink   `json:"links"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

// TodoListFilter contains the database filters used by the board list.
type TodoListFilter struct {
	Status       *TodoStatus
	Priority     *TodoPriority
	ParentTodoID *int64
	DueAfter     *time.Time
	DueBefore    *time.Time
	Search       string
	Limit        int
	Offset       int
}

// TodoChanges contains only fields explicitly changed by a PATCH request.
type TodoChanges struct {
	Title         *string
	Description   *string
	Status        *TodoStatus
	Priority      *TodoPriority
	Position      *int64
	StartAtSet    bool
	StartAt       *time.Time
	DueAtSet      bool
	DueAt         *time.Time
	ParentTodoSet bool
	ParentTodoID  *int64
	LinksSet      bool
	Links         []TodoLinkInput
}

// TodoDescendant is a task returned from a recursive hierarchy query.
type TodoDescendant struct {
	Todo
	Depth int
}
