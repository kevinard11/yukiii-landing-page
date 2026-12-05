package business

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
)

// NginxHealthCheck memeriksa listener HTTPS gateway tanpa memanggil aplikasi di belakangnya.
// URL menentukan nama yang diverifikasi, sedangkan alamat dial dapat berasal dari Docker atau VM.
func NginxHealthCheck(endpoint, dialAddress, caFile string) HealthCheckFunc {
	return func(ctx context.Context) error {
		target, err := url.Parse(endpoint)
		if err != nil || target.Scheme != "https" || target.Hostname() == "" || target.User != nil {
			return fmt.Errorf("URL gateway HTTPS tidak valid")
		}
		address := strings.TrimSpace(dialAddress)
		if address == "" {
			port := target.Port()
			if port == "" {
				port = "443"
			}
			address = net.JoinHostPort(target.Hostname(), port)
		}

		config := &tls.Config{ServerName: target.Hostname(), MinVersion: tls.VersionTLS12}
		if caFile != "" {
			// Gunakan CA lokal hanya untuk koneksi ini. Selalu verifikasi rantai dan nama sertifikat.
			pem, err := os.ReadFile(caFile)
			if err != nil {
				return fmt.Errorf("baca CA gateway: %w", err)
			}
			roots, err := x509.SystemCertPool()
			if err != nil {
				return fmt.Errorf("baca CA sistem: %w", err)
			}
			if !roots.AppendCertsFromPEM(pem) {
				return fmt.Errorf("file CA gateway tidak berisi sertifikat PEM")
			}
			config.RootCAs = roots
		}

		// Handshake tetap berhasil saat upstream mengembalikan 502, asalkan gateway sendiri sehat.
		connection, err := (&tls.Dialer{Config: config}).DialContext(ctx, "tcp", address)
		if err != nil {
			return fmt.Errorf("verifikasi TLS gateway %s: %w", target.Hostname(), err)
		}
		return connection.Close()
	}
}
