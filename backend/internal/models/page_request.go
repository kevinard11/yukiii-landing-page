package models

// CreatePageRequest is the payload used to create a structured page.
type CreatePageRequest struct {
	Title   string       `json:"title" example:"Rencana Proyek"`
	Content PageDocument `json:"content"`
	TodoIDs []int64      `json:"todo_ids,omitempty"`
}

// UpdatePageRequest contains fields that can be changed independently.
// Pointer fields let PATCH distinguish an omitted field (leave unchanged) from an empty value.
type UpdatePageRequest struct {
	Title   *string       `json:"title,omitempty" example:"Rencana Proyek 2027"`
	Content *PageDocument `json:"content,omitempty"`
	TodoIDs *[]int64      `json:"todo_ids,omitempty"`
}
