package models

import (
	"errors"
	"time"
)

var ErrCalendarNotFound = errors.New("acara atau lampiran tidak ditemukan")

// Acara biasa menyimpan waktu absolut. Acara seharian menyimpan tanggal pada tengah malam UTC.
type CalendarInput struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Location    string    `json:"location"`
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	AllDay      bool      `json:"all_day"`
	Color       string    `json:"color"`
	Tags        []string  `json:"tags"`
}

type CalendarEvent struct {
	CalendarInput
	ID     int64 `json:"event_id"`
	UserID int64 `json:"user_id"`
}

type CalendarTask struct {
	ID     int64      `json:"todo_id"`
	Title  string     `json:"title"`
	Status TodoStatus `json:"status"`
	DueAt  time.Time  `json:"due_at"`
}

type CalendarAgenda struct {
	Events    []CalendarEvent `json:"events"`
	Tasks     []CalendarTask  `json:"tasks"`
	Truncated bool            `json:"truncated"`
}

type CalendarAttachment struct {
	ID          int64  `json:"attachment_id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size_bytes"`
	ObjectKey   string `json:"-"`
}

type CalendarAttachmentAccess struct {
	URL string `json:"url"`
}

type DeletedCalendarEvent struct {
	ID        int64     `json:"event_id"`
	Title     string    `json:"title"`
	DeletedAt time.Time `json:"deleted_at"`
}

type DeletedCalendarList struct {
	Items []DeletedCalendarEvent `json:"items"`
	Total int                    `json:"total"`
}
