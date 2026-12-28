package models

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestRemoveImages(t *testing.T) {
	blocks := []PageBlock{
		{Type: "image", Data: json.RawMessage(`{"image_id":3}`)},
		{Type: "paragraph", Data: json.RawMessage(`{"image_id":3}`)},
		{Type: "image", Data: json.RawMessage(`{"image_id":7}`)},
		{Type: "image", Data: json.RawMessage(`{"image_id":"invalid"}`)},
		{Type: "image", Data: json.RawMessage(`{"image_id":5}`)},
	}
	doc := PageDocument{Version: 1, Blocks: blocks}
	doc.RemoveImages(map[int64]struct{}{3: {}, 5: {}})
	if doc.Version != 1 || !reflect.DeepEqual(doc.Blocks, blocks[1:4]) {
		t.Fatalf("unexpected document: %+v", doc)
	}
}
