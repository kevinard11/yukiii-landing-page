package models

// TodoLink represents either a Pages document or a public URL attached to a task.
type TodoLink struct {
	TodoLinkID int64   `json:"todo_link_id" example:"7"`
	Type       string  `json:"type" example:"page"`
	PageID     *int64  `json:"page_id,omitempty" example:"12"`
	URL        *string `json:"url,omitempty" example:"https://example.com/article"`
	Title      string  `json:"title,omitempty" example:"Panduan referensi"`
	Path       string  `json:"path,omitempty" example:"/pages/12"`
	Position   int     `json:"position" example:"0"`
}

// TodoLinkInput accepts exactly one target: page_id or an http(s) URL.
type TodoLinkInput struct {
	Type   string `json:"type" example:"page"`
	PageID *int64 `json:"page_id,omitempty" example:"12"`
	URL    string `json:"url,omitempty" example:"https://example.com/article"`
	Title  string `json:"title,omitempty" example:"Panduan referensi"`
}

// LinkedTodo is a lightweight task reference included with a Pages response.
type LinkedTodo struct {
	TodoID int64  `json:"todo_id" example:"1"`
	Title  string `json:"title" example:"Riset Album"`
	Path   string `json:"path" example:"/todos/1"`
}
