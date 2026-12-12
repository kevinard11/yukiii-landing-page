package minio

import (
	"context"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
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

// Gateway lokal harus memakai CA yang eksplisit, termasuk ketika sistem macOS belum mempercayainya.
func TestCheckBucketWithPrivateGatewayCA(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, "<Error><Code>NoSuchBucketPolicy</Code></Error>")
	}))
	defer server.Close()
	caFile := filepath.Join(t.TempDir(), "ca.crt")
	if err := os.WriteFile(caFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}

	cfg := Config{Endpoint: strings.TrimPrefix(server.URL, "https://"), AccessKey: "test-key", SecretKey: "test-secret",
		Bucket: "kevinside-test", Region: "us-east-1", UseSSL: true}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.CheckBucket(ctx); err == nil {
		t.Fatal("gateway dengan CA yang tidak dipercaya seharusnya ditolak")
	}

	// Penolakan CA dapat menghabiskan deadline karena retry SDK. Skenario CA
	// tepercaya memerlukan konteks sendiri agar hasilnya tidak bergantung pada durasi retry.
	trustedContext, trustedCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer trustedCancel()
	cfg.CAFile = caFile
	client, err = New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.CheckBucket(trustedContext); err != nil {
		t.Fatal(err)
	}
}
