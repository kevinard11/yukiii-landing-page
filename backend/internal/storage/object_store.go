package storage

import (
	"context"
	"io"
	"net/url"
	"time"
)

// ObjectStore describes the object operations needed by album business logic.
type ObjectStore interface {
	CheckBucket(ctx context.Context) error
	CreatePrefix(ctx context.Context, prefix string) error
	Put(ctx context.Context, objectKey, contentType string, size int64, body io.Reader) (ObjectInfo, error)
	Remove(ctx context.Context, objectKey string) error
	RemovePrefix(ctx context.Context, prefix string) error
	PresignGet(ctx context.Context, objectKey string, expiry time.Duration) (*url.URL, error)
}

// ObjectInfo contains storage metadata returned after an upload.
type ObjectInfo struct {
	ObjectKey string
	ETag      string
	Size      int64
}
