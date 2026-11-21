package models

import (
	"errors"
	"time"
)

var ErrPhotoNotFound = errors.New("foto tidak ditemukan")

// Photo contains storage metadata for one image registered to an album.
type Photo struct {
	PhotoID          int64     `json:"photo_id" example:"7"`
	AlbumID          int64     `json:"album_id" example:"42"`
	ObjectKey        string    `json:"object_key" example:"42/holiday.jpg"`
	OriginalFilename string    `json:"original_filename" example:"holiday.jpg"`
	ContentType      string    `json:"content_type" example:"image/jpeg"`
	SizeBytes        int64     `json:"size_bytes" example:"204800"`
	Notes            string    `json:"notes" example:"Foto saat liburan di Bali"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// PhotoAccess combines photo metadata with a short-lived signed download URL.
type PhotoAccess struct {
	Photo
	AccessURL    string    `json:"access_url" example:"http://minio.example/bucket/42/photo.jpg?..."`
	URLExpiresAt time.Time `json:"url_expires_at"`
}
