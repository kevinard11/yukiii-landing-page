package business

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"example.com/starter/backend/internal/config"
	"example.com/starter/backend/internal/models"
)

const serviceHealthTimeout = 4 * time.Second

// HealthCheckFunc memungkinkan setiap service menambahkan pemeriksaan yang sesuai dengan protokolnya.
type HealthCheckFunc func(context.Context) error

// ServiceHealthService menjalankan healthcheck dependency yang terdaftar.
type ServiceHealthService struct {
	checks map[string]HealthCheckFunc
}

// NewServiceHealthService menyalin registry agar daftar pemeriksaan tidak berubah tanpa sengaja.
func NewServiceHealthService(checks map[string]HealthCheckFunc) *ServiceHealthService {
	registeredChecks := make(map[string]HealthCheckFunc, len(checks))
	for service, check := range checks {
		registeredChecks[service] = check
	}

	return &ServiceHealthService{checks: registeredChecks}
}

// Check menjalankan pemeriksaan dengan batas waktu dan menyembunyikan detail internal error dari client.
func (s *ServiceHealthService) Check(ctx context.Context, service string) models.ServiceHealth {
	result := models.ServiceHealth{
		Service:   service,
		Status:    "unavailable",
		Message:   "Service tidak dapat dihubungi atau konfigurasinya belum siap.",
		CheckedAt: time.Now().UTC(),
	}

	check, exists := s.checks[service]
	if !exists || check == nil {
		return result
	}

	// Batas waktu mencegah API healthcheck menggantung ketika dependency tidak merespons.
	checkContext, cancel := context.WithTimeout(ctx, serviceHealthTimeout)
	defer cancel()
	if err := check(checkContext); err != nil {
		if errors.Is(err, errGatewayNotConfigured) {
			result.Status = "not_configured"
			result.Message = err.Error()
			return result
		}
		// Detail teknis hanya dikembalikan oleh endpoint yang role admin-nya sudah diverifikasi.
		result.Message = "Tidak tersedia: " + err.Error()
		result.CheckedAt = time.Now().UTC()
		return result
	}

	result.Status = "ok"
	result.Message = "Service berjalan."
	result.CheckedAt = time.Now().UTC()
	return result
}

// TCPHealthCheck membuat pemeriksaan konektivitas TCP yang bisa dipakai service berbasis TCP.
func TCPHealthCheck(address string) HealthCheckFunc {
	return func(ctx context.Context) error {
		if strings.TrimSpace(address) == "" {
			return net.InvalidAddrError("alamat healthcheck belum dikonfigurasi")
		}

		// DialContext mengikuti batas waktu pemanggil agar koneksi yang macet cepat dibatalkan.
		connection, err := (&net.Dialer{}).DialContext(ctx, "tcp", address)
		if err != nil {
			return err
		}
		return connection.Close()
	}
}

// HTTPSHealthCheck memeriksa dashboard lewat HTTPS dengan CA gateway opsional.
func HTTPSHealthCheck(endpoint, caFile string) HealthCheckFunc {
	return httpHealthCheck(endpoint, true, caFile)
}

// HTTPHealthCheck memakai target dari konfigurasi operator dan mengikuti timeout request.
func HTTPHealthCheck(endpoint string, requireTLS bool) HealthCheckFunc {
	return httpHealthCheck(endpoint, requireTLS, "")
}

func httpHealthCheck(endpoint string, requireTLS bool, caFile string) HealthCheckFunc {
	client := &http.Client{
		// Redirect dashboard ke login berarti origin sudah merespons.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	roots, caErr := config.EdgeTLSRoots(caFile)
	if roots != nil {
		transport := http.DefaultTransport.(*http.Transport).Clone()
		transport.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
		client.Transport = transport
	}
	return func(ctx context.Context) error {
		if caErr != nil {
			return caErr
		}
		target, err := url.Parse(endpoint)
		if err != nil || (target.Scheme != "https" && (requireTLS || target.Scheme != "http")) || target.Host == "" {
			return fmt.Errorf("URL pemeriksaan tidak valid")
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return err
		}
		response, err := client.Do(request)
		if err != nil {
			return err
		}
		defer response.Body.Close()
		if response.StatusCode >= 200 && response.StatusCode < 400 {
			return nil
		}
		return fmt.Errorf("layanan merespons dengan HTTP %d", response.StatusCode)
	}
}
