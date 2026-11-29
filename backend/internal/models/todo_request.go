package models

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"
)

// CreateTodoRequest is the payload used to create a task or subtask.
type CreateTodoRequest struct {
	ParentTodoID *int64          `json:"parent_todo_id,omitempty" example:"3"`
	Title        string          `json:"title" example:"Siapkan environment development"`
	Description  string          `json:"description,omitempty" example:"Pasang dependency dan konfigurasi lokal"`
	Status       TodoStatus      `json:"status,omitempty" example:"todo"`
	Priority     TodoPriority    `json:"priority,omitempty" example:"medium"`
	Position     *int64          `json:"position,omitempty" example:"1024"`
	StartAt      *time.Time      `json:"start_at,omitempty" format:"date-time" example:"2026-11-25T09:00:00Z"`
	DueAt        *time.Time      `json:"due_at,omitempty" format:"date-time" example:"2026-11-30T17:00:00Z"`
	Links        []TodoLinkInput `json:"links,omitempty"`
}

// OptionalTime distinguishes an omitted PATCH field from an explicit null.
// Set is true when JSON contains this key; Value is nil when the key is explicitly null.
type OptionalTime struct {
	Set   bool
	Value *time.Time
}

// UnmarshalJSON membaca representasi JSON menjadi nilai model yang sesuai.
func (v *OptionalTime) UnmarshalJSON(data []byte) error {
	v.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		v.Value = nil
		return nil
	}
	var parsed time.Time
	if err := json.Unmarshal(data, &parsed); err != nil {
		return fmt.Errorf("tanggal harus berformat RFC3339 atau null: %w", err)
	}
	v.Value = &parsed
	return nil
}

// OptionalInt64 distinguishes an omitted parent from null (move to top level).
// Set is true when JSON contains this key; Value is nil when the key is explicitly null.
type OptionalInt64 struct {
	Set   bool
	Value *int64
}

// UnmarshalJSON membaca representasi JSON menjadi nilai model yang sesuai.
func (v *OptionalInt64) UnmarshalJSON(data []byte) error {
	v.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		v.Value = nil
		return nil
	}
	var parsed int64
	if err := json.Unmarshal(data, &parsed); err != nil {
		return fmt.Errorf("parent_todo_id harus bilangan bulat atau null: %w", err)
	}
	v.Value = &parsed
	return nil
}

// UpdateTodoRequest applies only the fields included in the request.
// Pointer fields preserve the difference between an omitted field and its zero value.
// OptionalTime and OptionalInt64 also preserve the difference between omission and JSON null.
type UpdateTodoRequest struct {
	Title        *string          `json:"title,omitempty" example:"Implementasikan endpoint todo"`
	Description  *string          `json:"description,omitempty" example:"Tambahkan validasi dan dokumentasi"`
	Status       *TodoStatus      `json:"status,omitempty" example:"in_progress"`
	Priority     *TodoPriority    `json:"priority,omitempty" example:"high"`
	Position     *int64           `json:"position,omitempty" example:"2048"`
	StartAt      OptionalTime     `json:"start_at,omitempty" swaggertype:"string" format:"date-time"`
	DueAt        OptionalTime     `json:"due_at,omitempty" swaggertype:"string" format:"date-time"`
	ParentTodoID OptionalInt64    `json:"parent_todo_id,omitempty" swaggertype:"integer"`
	Links        *[]TodoLinkInput `json:"links,omitempty"`
}
