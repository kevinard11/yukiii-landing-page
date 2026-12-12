package business

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/url"
	"strings"

	"example.com/starter/backend/internal/config"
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

		roots, err := config.EdgeTLSRoots(caFile)
		if err != nil {
			return err
		}
		tlsConfig := &tls.Config{ServerName: target.Hostname(), MinVersion: tls.VersionTLS12, RootCAs: roots}

		// Handshake tetap berhasil saat upstream mengembalikan 502, asalkan gateway sendiri sehat.
		connection, err := (&tls.Dialer{Config: tlsConfig}).DialContext(ctx, "tcp", address)
		if err != nil {
			return fmt.Errorf("verifikasi TLS gateway %s: %w", target.Hostname(), err)
		}
		return connection.Close()
	}
}
