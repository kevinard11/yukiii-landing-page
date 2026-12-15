package api

import (
	"context"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/starter/backend/internal/models"
)

func TestMinesweeperAccountProxyUsesSessionPrincipal(t *testing.T) {
	key := strings.Repeat("x", 32)
	seen := make(chan http.Header, 1)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/account/current" {
			t.Errorf("path upstream = %q", r.URL.Path)
		}
		seen <- r.Header.Clone()
		w.Header().Set("Set-Cookie", "upstream=unexpected")
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()
	proxy := MinesweeperProxy(upstream.URL, key, true, gameAccountPath, "/api/account")

	req := httptest.NewRequest(http.MethodGet, gameAccountPath+"/current", nil)
	req.Header.Set("Cookie", "session=test")
	req.Header.Set("Authorization", "Bearer local-test")
	req.Header.Set("X-Minesweeper-User", "999")
	req.Header.Set("X-Minesweeper-Proxy-Key", "client-test")
	res := httptest.NewRecorder()
	proxy.ServeHTTP(res, req)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("request tanpa sesi: status = %d", res.Code)
	}

	principal := models.AuthPrincipal{UserID: 42, Username: "Pemain 🧩", SessionID: "test-session"}
	req = req.WithContext(context.WithValue(req.Context(), principalContextKey{}, principal))
	res = httptest.NewRecorder()
	proxy.ServeHTTP(res, req)
	if res.Code != http.StatusOK || res.Header().Get("Set-Cookie") != "" {
		t.Fatalf("respons reverse proxy: status = %d, cookie tak diharapkan = %t", res.Code, res.Header().Get("Set-Cookie") != "")
	}
	headers := <-seen
	if headers.Get("X-Minesweeper-User") != "42" ||
		headers.Get("X-Minesweeper-Username") != hex.EncodeToString([]byte(principal.Username)) ||
		headers.Get("X-Minesweeper-Proxy-Key") != key {
		t.Fatal("identitas dari sesi tidak diteruskan dengan benar")
	}
	if headers.Get("Cookie") != "" || headers.Get("Authorization") != "" {
		t.Fatal("credential sesi KevInside diteruskan ke upstream")
	}
}
