package models

import (
	"errors"
	"time"
)

var ErrPageImageNotFound = errors.New("gambar halaman tidak ditemukan")

// PageImage stores image metadata. The image bytes live in MinIO; ObjectKey
// identifies the object that the storage adapter will retrieve or delete.
type PageImage struct {
	ImageID          int64     `json:"image_id" example:"15"`
	PageID           int64     `json:"page_id" example:"1"`
	ObjectKey        string    `json:"object_key" example:"pages/1/images/15/photo.jpg"`
	OriginalFilename string    `json:"original_filename" example:"photo.jpg"`
	ContentType      string    `json:"content_type" example:"image/jpeg"`
	SizeBytes        int64     `json:"size_bytes" example:"524288"`
	AltText          string    `json:"alt_text" example:"Pemandangan pantai saat sore"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
