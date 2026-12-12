package minio

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	edgeconfig "example.com/starter/backend/internal/config"
	"example.com/starter/backend/internal/storage"
	miniosdk "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Client mengimplementasikan object storage aplikasi menggunakan SDK MinIO.
type Client struct {
	client        *miniosdk.Client
	presignClient *miniosdk.Client
	bucket        string
}

var _ storage.ObjectStore = (*Client)(nil)

// New membuat komponen dan menyiapkan dependency yang dibutuhkan.
func New(config Config) (*Client, error) {
	if strings.TrimSpace(config.Endpoint) == "" {
		return nil, fmt.Errorf("endpoint MinIO tidak boleh kosong")
	}
	if config.AccessKey == "" || config.SecretKey == "" || config.Bucket == "" {
		return nil, fmt.Errorf("access key, secret key, dan nama bucket MinIO wajib diisi")
	}

	// Backend dapat menghubungi alamat internal, sedangkan browser memakai
	// alamat yang dapat dijangkau dari perangkat pengguna.
	sdkClient, err := newSDKClient(config.Endpoint, config)
	if err != nil {
		return nil, fmt.Errorf("buat client MinIO: %w", err)
	}

	presignClient := sdkClient
	if publicEndpoint := strings.TrimSpace(config.PublicEndpoint); publicEndpoint != "" && publicEndpoint != config.Endpoint {
		presignClient, err = newSDKClient(publicEndpoint, config)
		if err != nil {
			return nil, fmt.Errorf("buat client URL publik MinIO: %w", err)
		}
	}

	return &Client{client: sdkClient, presignClient: presignClient, bucket: config.Bucket}, nil
}

// newSDKClient membuat client MinIO dengan credential dan skema TLS yang sama.
func newSDKClient(endpoint string, config Config) (*miniosdk.Client, error) {
	options := &miniosdk.Options{
		Creds:  credentials.NewStaticV4(config.AccessKey, config.SecretKey, ""),
		Secure: config.UseSSL,
		Region: config.Region,
	}
	if config.UseSSL && config.CAFile != "" {
		roots, err := edgeconfig.EdgeTLSRoots(config.CAFile)
		if err != nil {
			return nil, err
		}
		transport, err := miniosdk.DefaultTransport(true)
		if err != nil {
			return nil, err
		}
		// Pertahankan pengaturan transport SDK dan verifikasi nama pada sertifikat.
		transport.TLSClientConfig.RootCAs = roots
		options.Transport = transport
	}
	return miniosdk.New(endpoint, options)
}

// Bucket mengembalikan nama bucket konfigurasi.
func (c *Client) Bucket() string {
	return c.bucket
}

// CheckBucket verifies the endpoint, credentials, and configured bucket without
// creating or changing bucket configuration.
func (c *Client) CheckBucket(ctx context.Context) error {
	exists, err := c.client.BucketExists(ctx, c.bucket)
	if err != nil {
		return fmt.Errorf("periksa bucket MinIO %q: %w", c.bucket, err)
	}
	if !exists {
		return fmt.Errorf("bucket MinIO %q tidak ditemukan; buat bucket melalui MinIO Console terlebih dahulu", c.bucket)
	}
	return c.checkPrivateBucket(ctx)
}

// checkPrivateBucket mewajibkan bucket aplikasi tidak memiliki bucket policy.
// Izin service account tetap dikonfigurasi melalui kebijakan IAM pengguna MinIO.
func (c *Client) checkPrivateBucket(ctx context.Context) error {
	// Saat MinIO mati, batasi waktu tunggu agar UI dapat segera menampilkan status gambar.
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	policy, err := (miniosdk.Core{Client: c.client}).GetBucketPolicy(ctx, c.bucket)
	if miniosdk.ToErrorResponse(err).Code == "NoSuchBucketPolicy" {
		return nil
	}
	if err != nil {
		return fmt.Errorf("periksa policy bucket MinIO %q: %w", c.bucket, err)
	}
	if strings.TrimSpace(policy) != "" {
		return fmt.Errorf("bucket MinIO %q harus privat tanpa bucket policy", c.bucket)
	}
	return nil
}

// CreatePrefix writes a zero-byte folder marker so the prefix is visible in
// object browsers before the album receives its first photo.
func (c *Client) CreatePrefix(ctx context.Context, prefix string) error {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" || !strings.HasSuffix(prefix, "/") || strings.HasPrefix(prefix, "/") {
		return fmt.Errorf("prefix object harus relatif dan diakhiri dengan /")
	}
	_, err := c.client.PutObject(ctx, c.bucket, prefix, bytes.NewReader(nil), 0, miniosdk.PutObjectOptions{
		ContentType: "application/x-directory",
	})
	if err != nil {
		return fmt.Errorf("buat prefix %q pada bucket MinIO %q: %w", prefix, c.bucket, err)
	}
	return nil
}

// Put Mengunggah object dan mengembalikan metadata object dari MinIO.
func (c *Client) Put(ctx context.Context, objectKey, contentType string, size int64, body io.Reader) (storage.ObjectInfo, error) {
	if strings.TrimSpace(objectKey) == "" {
		return storage.ObjectInfo{}, fmt.Errorf("object key tidak boleh kosong")
	}
	if body == nil {
		return storage.ObjectInfo{}, fmt.Errorf("isi object tidak boleh nil")
	}
	if size <= 0 {
		return storage.ObjectInfo{}, fmt.Errorf("ukuran object harus lebih besar dari nol")
	}
	if strings.TrimSpace(contentType) == "" {
		contentType = "application/octet-stream"
	}

	if err := c.checkPrivateBucket(ctx); err != nil {
		return storage.ObjectInfo{}, err
	}
	info, err := c.client.PutObject(ctx, c.bucket, objectKey, body, size, miniosdk.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return storage.ObjectInfo{}, fmt.Errorf("unggah object ke bucket MinIO %q: %w", c.bucket, err)
	}

	return storage.ObjectInfo{ObjectKey: info.Key, ETag: info.ETag, Size: info.Size}, nil
}

// Remove Menghapus satu object dari MinIO.
func (c *Client) Remove(ctx context.Context, objectKey string) error {
	if strings.TrimSpace(objectKey) == "" {
		return fmt.Errorf("object key tidak boleh kosong")
	}
	if err := c.client.RemoveObject(ctx, c.bucket, objectKey, miniosdk.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("hapus object dari bucket MinIO %q: %w", c.bucket, err)
	}
	return nil
}

// RemovePrefix removes every object stored below a directory prefix.
func (c *Client) RemovePrefix(ctx context.Context, prefix string) error {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" || strings.HasPrefix(prefix, "/") || !strings.HasSuffix(prefix, "/") || strings.Contains(prefix, "..") {
		return fmt.Errorf("prefix object tidak valid")
	}
	objects := c.client.ListObjects(ctx, c.bucket, miniosdk.ListObjectsOptions{Prefix: prefix, Recursive: true})
	for object := range objects {
		if object.Err != nil {
			return fmt.Errorf("daftar object pada prefix %q: %w", prefix, object.Err)
		}
		if err := c.client.RemoveObject(ctx, c.bucket, object.Key, miniosdk.RemoveObjectOptions{}); err != nil {
			return fmt.Errorf("hapus object %q dari bucket MinIO %q: %w", object.Key, c.bucket, err)
		}
	}
	return nil
}

// PresignGet Membuat URL bertanda tangan untuk mengakses object sementara.
func (c *Client) PresignGet(ctx context.Context, objectKey string, expiry time.Duration) (*url.URL, error) {
	if strings.TrimSpace(objectKey) == "" {
		return nil, fmt.Errorf("object key tidak boleh kosong")
	}
	if expiry <= 0 || expiry > 7*24*time.Hour {
		return nil, fmt.Errorf("masa berlaku presigned URL harus antara 0 dan 7 hari")
	}

	if err := c.checkPrivateBucket(ctx); err != nil {
		return nil, err
	}
	// URL ditandatangani dengan host yang akan dipakai browser, agar signature
	// tetap valid tanpa mengganti host URL setelah proses signing.
	presignedURL, err := c.presignClient.PresignedGetObject(ctx, c.bucket, objectKey, expiry, nil)
	if err != nil {
		return nil, fmt.Errorf("buat presigned URL MinIO untuk object: %w", err)
	}
	return presignedURL, nil
}
