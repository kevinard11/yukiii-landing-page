package models

// UpdateAlbumRequest updates either or both editable album fields.
type UpdateAlbumRequest struct {
	Title       *string `json:"title,omitempty" example:"Liburan Bali 2026"`
	Description *string `json:"description,omitempty" example:"Foto liburan keluarga"`
}
