package minio

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config contains the connection settings for a MinIO/S3-compatible endpoint.
type Config struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Bucket    string
	UseSSL    bool
}

// ConfigFromEnv returns enabled=false when MINIO_ENDPOINT is empty. This keeps
// MinIO optional while the album API is still under development.
func ConfigFromEnv() (config Config, enabled bool, err error) {
	config.Endpoint = strings.TrimSpace(os.Getenv("MINIO_ENDPOINT"))
	if config.Endpoint == "" {
		return Config{}, false, nil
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
