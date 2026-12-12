package logging

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGatewayClientIP(t *testing.T) {
	token := strings.Repeat("ab", 32)
	path := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(path, []byte(token+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	logger, err := NewRequestLogger(Config{
		GatewayTokenFile: path,
		TrustedProxies:   "10.42.0.0/16",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		proof     string
		addresses []string
		realIP    string
		want      string
	}{
		{"IP Traefik", token, nil, "203.0.113.22", "203.0.113.22"},
		{"IP Traefik tanpa token", "", nil, "203.0.113.22", "10.42.0.12"},
		{"IP gateway", token, []string{"203.0.113.10"}, "", "203.0.113.10"},
		{"IPv6 gateway", token, []string{"2001:db8::10"}, "", "2001:db8::10"},
		{"token palsu", "palsu", []string{"203.0.113.10"}, "", "10.42.0.12"},
		{"token hilang", "", []string{"203.0.113.10"}, "", "10.42.0.12"},
		{"IP ganda", token, []string{"203.0.113.10", "203.0.113.11"}, "", "10.42.0.12"},
		{"IP bukan alamat tunggal", token, []string{"203.0.113.10, 203.0.113.11"}, "", "10.42.0.12"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest("GET", "/audit-logs", nil)
			request.RemoteAddr = "10.42.0.12:12345"
			request.Header.Set("X-Forwarded-For", "198.51.100.77")
			if test.realIP != "" {
				request.Header.Set("X-Real-IP", test.realIP)
			}
			if test.proof != "" {
				request.Header.Set("X-Kevinside-Gateway-Token", test.proof)
			}
			for _, address := range test.addresses {
				request.Header.Add("X-Kevinside-Client-IP", address)
			}
			if got := logger.ClientIP(request); got != test.want {
				t.Fatalf("ClientIP = %q, ingin %q", got, test.want)
			}
		})
	}
}
