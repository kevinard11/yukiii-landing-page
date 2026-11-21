package models

// CreateAlbumRequest is the HTTP payload used to create an album.
type CreateAlbumRequest struct {
	Title       string `json:"title" binding:"required" example:"Liburan Bali"`
	Description string `json:"description,omitempty" example:"Foto liburan keluarga"`
}
