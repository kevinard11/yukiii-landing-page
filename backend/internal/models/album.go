package models

import "time"

// Album is an album owned by a KevInside user.
type Album struct {
	AlbumID      int64     `json:"album_id" example:"1"`
	UserID       int64     `json:"user_id" example:"12"`
	Title        string    `json:"title" example:"Liburan Bali"`
	Description  string    `json:"description" example:"Foto liburan keluarga"`
	ObjectPrefix string    `json:"object_prefix" example:"42/"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
