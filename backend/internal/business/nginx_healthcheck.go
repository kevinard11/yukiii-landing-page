package business

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"

	"example.com/starter/backend/internal/config"
)

var errGatewayNotConfigured = errors.New("Target healthcheck belum dikonfigurasi.")

// NginxHealthCheck memeriksa listener Nginx yang dikonfigurasi untuk rollback.
func NginxHealthCheck(endpoint, dialAddress, caFile string) HealthCheckFunc {
	return gatewayHealthCheck(endpoint, dialAddress, caFile, http.MethodHead, true, func(response *http.Response) error {
		product, _, _ := strings.Cut(strings.TrimSpace(response.Header.Get("Server")), "/")
		if strings.EqualFold(product, "nginx") {
			return nil
		}
		return errors.New("respons gateway tidak mengidentifikasi Nginx")
	})
}

// TraefikHealthCheck memeriksa ping internal, independen dari respons frontend.
func TraefikHealthCheck(endpoint, dialAddress, caFile string) HealthCheckFunc {
	return gatewayHealthCheck(endpoint, dialAddress, caFile, http.MethodGet, false, func(response *http.Response) error {
		if response.StatusCode != http.StatusOK || response.Header.Get("X-KevInside-Proxy") != "traefik" {
			return fmt.Errorf("probe Traefik tidak valid (HTTP %d)", response.StatusCode)
		}
		body, err := io.ReadAll(io.LimitReader(response.Body, 8))
		if err != nil || strings.TrimSpace(string(body)) != "OK" {
			return errors.New("respons ping Traefik tidak valid")
		}
		return nil
	})
}

func gatewayHealthCheck(endpoint, dialAddress, caFile, method string, requireTLS bool, verify func(*http.Response) error) HealthCheckFunc {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	roots, caErr := config.EdgeTLSRoots(strings.TrimSpace(caFile))
	transport.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	if address := strings.TrimSpace(dialAddress); address != "" {
		// Ubah tujuan koneksi saja. URL mempertahankan Host dan TLS SNI.
		dialer := &net.Dialer{}
		transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, network, address)
		}
	}
	client := &http.Client{
		Transport:     transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	return func(ctx context.Context) error {
		if strings.TrimSpace(endpoint) == "" {
			return errGatewayNotConfigured
		}
		if caErr != nil {
			return caErr
		}
		target, err := url.Parse(endpoint)
		if err != nil || target.Hostname() == "" || target.User != nil ||
			(target.Scheme != "https" && (requireTLS || target.Scheme != "http")) {
			return errors.New("URL healthcheck gateway tidak valid")
		}
		request, err := http.NewRequestWithContext(ctx, method, target.String(), nil)
		if err != nil {
			return err
		}
		response, err := client.Do(request)
		if err != nil {
			return err
		}
		defer response.Body.Close()
		return verify(response)
	}
}
