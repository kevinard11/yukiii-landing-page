package models

// CreateSnippetLanguageRequest meminta katalog bahasa menambahkan pilihan global baru.
type CreateSnippetLanguageRequest struct {
	Name string `json:"name" example:"Rust"`
}

// CreateSnippetRequest berisi data untuk membuat snippet baru.
type CreateSnippetRequest struct {
	Visibility  SnippetVisibility `json:"visibility,omitempty" example:"private"`
	Language    SnippetLanguage   `json:"language" example:"go"`
	Title       string            `json:"title" example:"Run Go tests"`
	Description string            `json:"description,omitempty" example:"Run all package tests."`
	Content     string            `json:"content" example:"go test ./..."`
	Tags        []string          `json:"tags,omitempty" example:"go,test"`
}

// UpdateSnippetRequest hanya mengubah field yang disertakan pada PATCH.
type UpdateSnippetRequest struct {
	Visibility  *SnippetVisibility `json:"visibility,omitempty" example:"shared"`
	Language    *SnippetLanguage   `json:"language,omitempty" example:"go"`
	Title       *string            `json:"title,omitempty" example:"Run package tests"`
	Description *string            `json:"description,omitempty" example:"Run all package tests."`
	Content     *string            `json:"content,omitempty" example:"go test ./..."`
	Tags        *[]string          `json:"tags,omitempty"`
}
