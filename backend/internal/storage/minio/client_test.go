package minio

import (
	"context"
	"os"
	"testing"
	"time"

	miniosdk "github.com/minio/minio-go/v7"
)

// TestSecurityMinIOBucket hanya memakai endpoint yang dibuat oleh script pengujian.
func TestSecurityMinIOBucket(t *testing.T) {
	endpoint := os.Getenv("SECURITY_MINIO_ENDPOINT")
	if endpoint == "" {
		t.Skip("MinIO sementara tidak dikonfigurasi")
	}
	client, err := New(Config{
		Endpoint: endpoint, AccessKey: os.Getenv("SECURITY_MINIO_ACCESS_KEY"),
		SecretKey: os.Getenv("SECURITY_MINIO_SECRET_KEY"), Bucket: "kevinside-security",
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.client.MakeBucket(ctx, client.bucket, miniosdk.MakeBucketOptions{}); err != nil {
		t.Fatal(err)
	}
	if err := client.CheckBucket(ctx); err != nil {
		t.Fatal(err)
	}
}
