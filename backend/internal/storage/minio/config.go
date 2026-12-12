package minio

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config contains the connection settings for a MinIO/S3-compatible endpoint.
type Config struct {
	Endpoint       string
	PublicEndpoint string
	Region         string
	AccessKey      string
	SecretKey      string
	Bucket         string
	UseSSL         bool
	CAFile         string
}

// ConfigFromEnv returns enabled=false when MINIO_ENDPOINT is empty. This keeps
// MinIO optional while the album API is still under development.
func ConfigFromEnv() (config Config, enabled bool, err error) {
	config.Endpoint = strings.TrimSpace(os.Getenv("MINIO_ENDPOINT"))
	if config.Endpoint == "" {
		return Config{}, false, nil
	}
	// Endpoint dipakai backend untuk operasi storage; PublicEndpoint dipakai
	// hanya untuk URL bertanda tangan yang akan dibuka langsung oleh browser.
	config.CAFile = strings.TrimSpace(os.Getenv("EDGE_TLS_CA_FILE"))
	config.PublicEndpoint = strings.TrimSpace(os.Getenv("MINIO_PUBLIC_ENDPOINT"))
	config.Region = strings.TrimSpace(os.Getenv("MINIO_REGION"))
	if config.Region == "" {
		// MinIO memakai us-east-1 secara default; menetapkannya mencegah SDK
		// meminta lokasi bucket setiap kali membuat URL presigned.
		config.Region = "us-east-1"
	}

	config.AccessKey = strings.TrimSpace(os.Getenv("MINIO_ACCESS_KEY"))
	config.SecretKey = os.Getenv("MINIO_SECRET_KEY")
	config.Bucket = strings.TrimSpace(os.Getenv("MINIO_BUCKET"))
	if config.AccessKey == "" || config.SecretKey == "" || config.Bucket == "" {
		return Config{}, false, fmt.Errorf("MINIO_ACCESS_KEY, MINIO_SECRET_KEY, dan MINIO_BUCKET wajib diisi jika MINIO_ENDPOINT diatur")
	}

	useSSL := strings.TrimSpace(os.Getenv("MINIO_USE_SSL"))
	if useSSL == "" {
		config.UseSSL = false
	} else {
		config.UseSSL, err = strconv.ParseBool(useSSL)
		if err != nil {
			return Config{}, false, fmt.Errorf("MINIO_USE_SSL harus true atau false: %w", err)
		}
	}

	return config, true, nil
}
