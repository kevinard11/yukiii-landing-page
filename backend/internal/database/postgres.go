package database

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPostgresPool menyiapkan koneksi dan konfigurasi database.
func NewPostgresPool(ctx context.Context) (*pgxpool.Pool, error) {
	host := envOrDefault("DB_HOST", "localhost")
	port := envOrDefault("DB_PORT", "5432")
	databaseName := envOrDefault("DB_NAME", "kevinside")
	username := envOrDefault("DB_USER", "kevinside")
	password := envOrDefault("DB_PASSWORD", "local_dev_password")
	sslMode := envOrDefault("DB_SSLMODE", "disable")

	connectionURL := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(username, password),
		Host:   net.JoinHostPort(host, port),
		Path:   databaseName,
	}
	query := connectionURL.Query()
	query.Set("sslmode", sslMode)
	connectionURL.RawQuery = query.Encode()

	pool, err := pgxpool.New(ctx, connectionURL.String())
	if err != nil {
		return nil, fmt.Errorf("buat connection pool PostgreSQL: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	// defer memastikan fungsi cancel dipanggil saat fungsi berakhir, termasuk lewat return lebih awal.
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping PostgreSQL: %w", err)
	}

	return pool, nil
}

// envOrDefault menyiapkan koneksi dan konfigurasi database.
func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
