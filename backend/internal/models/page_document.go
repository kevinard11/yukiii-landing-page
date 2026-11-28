package models

import "encoding/json"

// PageDocument stores editor content as versioned JSON blocks. Keeping block
// payloads as RawMessage lets the API evolve supported block types without
// requiring a new Go field for every editor-specific property.
type PageDocument struct {
	Version int         `json:"version" example:"1"`
	Blocks  []PageBlock `json:"blocks"`
}

// PageBlock is a single editor block, such as heading, paragraph, table,
// image, callout, or list. Its data shape is validated by the Pages service.
type PageBlock struct {
	Type string          `json:"type" example:"paragraph"`
	Data json.RawMessage `json:"data" swaggertype:"object"`
}
