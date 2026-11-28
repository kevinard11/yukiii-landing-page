package models

// CreatePageRequest is the payload used to create a structured page.
type CreatePageRequest struct {
	Title   string       `json:"title" example:"Rencana Proyek"`
	Content PageDocument `json:"content"`
}

// UpdatePageRequest contains fields that can be changed independently.
type UpdatePageRequest struct {
	Title   *string       `json:"title,omitempty" example:"Rencana Proyek 2027"`
	Content *PageDocument `json:"content,omitempty"`
}
