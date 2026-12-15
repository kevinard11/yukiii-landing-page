package business

import (
	"context"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestNginxHealthCheckVerifiesListenerWithoutUpstream(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Server", "nginx")
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()
	caFile := filepath.Join(t.TempDir(), "ca.crt")
	certificate := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	if err := os.WriteFile(caFile, certificate, 0600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, endpoint, dial, ca string
		fail                     bool
	}{
		{"listener reachable even with 502 upstream", server.URL, "", caFile, false},
		{"network alias keeps verified hostname", "https://127.0.0.1", server.Listener.Addr().String(), caFile, false},
		{"untrusted CA rejected", server.URL, "", "", true},
		{"wrong hostname rejected", "https://other.invalid", server.Listener.Addr().String(), caFile, true},
		{"invalid CA path rejected", server.URL, "", caFile + ".missing", true},
		{"plaintext rejected", "http://127.0.0.1", "", "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), serviceHealthTimeout)
			defer cancel()
			err := NginxHealthCheck(tc.endpoint, tc.dial, tc.ca)(ctx)
			if (err != nil) != tc.fail {
				t.Fatalf("NginxHealthCheck() = %v, want error = %t", err, tc.fail)
			}
		})
	}
	address := server.Listener.Addr().String()
	server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), serviceHealthTimeout)
	defer cancel()
	if err := NginxHealthCheck(server.URL, address, caFile)(ctx); err == nil {
		t.Fatal("listener yang sudah berhenti masih dilaporkan tersedia")
	}
}

func TestHTTPSHealthCheckWithPrivateGatewayCA(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/login", http.StatusFound)
	}))
	defer server.Close()
	caFile := filepath.Join(t.TempDir(), "ca.crt")
	certificate := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	if err := os.WriteFile(caFile, certificate, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), serviceHealthTimeout)
	defer cancel()
	if err := HTTPSHealthCheck(server.URL, "")(ctx); err == nil {
		t.Fatal("gateway dengan CA yang tidak dipercaya seharusnya ditolak")
	}
	if err := HTTPSHealthCheck(server.URL, caFile)(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestGatewayHealthChecksUseDifferentIdentities(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/traefik":
			w.Header().Set("X-KevInside-Proxy", "traefik")
			_, _ = w.Write([]byte("OK"))
		case "/generic":
			_, _ = w.Write([]byte("OK"))
		case "/offline":
			w.Header().Set("X-KevInside-Proxy", "traefik")
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	defer server.Close()
	caFile := filepath.Join(t.TempDir(), "ca.crt")
	certificate := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	if err := os.WriteFile(caFile, certificate, 0600); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	checks := NewServiceHealthService(map[string]HealthCheckFunc{
		"traefik": TraefikHealthCheck("https://127.0.0.1/traefik", server.Listener.Addr().String(), caFile),
		"nginx":   NginxHealthCheck("", "", ""),
	})
	if result := checks.Check(ctx, "traefik"); result.Status != "ok" {
		t.Fatalf("status Traefik = %+v", result)
	}
	if result := checks.Check(ctx, "nginx"); result.Status != "not_configured" {
		t.Fatalf("status Nginx = %+v", result)
	}
	for _, path := range []string{"/generic", "/offline"} {
		if err := TraefikHealthCheck(server.URL+path, "", caFile)(ctx); err == nil {
			t.Fatalf("%s diperlakukan sebagai Traefik yang sehat", path)
		}
	}
	if err := NginxHealthCheck(server.URL+"/traefik", "", caFile)(ctx); err == nil {
		t.Fatal("Traefik diperlakukan sebagai Nginx")
	}
	if err := TraefikHealthCheck("https://wrong.invalid/traefik", server.Listener.Addr().String(), caFile)(ctx); err == nil {
		t.Fatal("SNI yang tidak cocok diterima")
	}
}
