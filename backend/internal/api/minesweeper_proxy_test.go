package api

import (
	"context"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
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

func TestMinesweeperIframeFallbackAndAPIContract(t *testing.T) {
	failed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "private upstream detail", http.StatusServiceUnavailable)
	}))
	defer failed.Close()
	stopped := httptest.NewServer(http.NotFoundHandler())
	stoppedURL := stopped.URL
	stopped.Close()

	for _, upstream := range []string{"", stoppedURL, failed.URL} {
		assets, endpoints := http.NewServeMux(), http.NewServeMux()
		RegisterMinesweeper(assets, endpoints, upstream, "", nil)
		for _, query := range []string{"", "?account=1"} {
			response := httptest.NewRecorder()
			assets.ServeHTTP(response, httptest.NewRequest(http.MethodGet, gameAssetPrefix+"/"+query, nil))
			if response.Code != http.StatusServiceUnavailable ||
				!strings.HasPrefix(response.Header().Get("Content-Type"), "text/html") ||
				response.Header().Get("Cache-Control") != "no-store" ||
				!strings.Contains(response.Body.String(), "Minesweeper belum siap") ||
				!strings.Contains(response.Body.String(), `data-retry-url="/apps/minesweeper/`+query+`">Coba lagi</button>`) ||
				strings.Contains(response.Body.String(), "private upstream detail") {
				t.Fatalf("fallback tidak sesuai untuk %q, %q: %d %s", upstream, query, response.Code, response.Body)
			}
		}
		response := httptest.NewRecorder()
		endpoints.ServeHTTP(response, httptest.NewRequest(http.MethodPost, gameCasualPath+"/games", nil))
		if response.Code < 500 || strings.Contains(response.Body.String(), "<html") {
			t.Fatalf("kontrak API tidak sesuai: %d %s", response.Code, response.Body)
		}
	}
}

func TestMinesweeperIframeServesUpstreamDocument(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte("<!doctype html><title>Papan Minesweeper</title>"))
	}))
	defer upstream.Close()

	assets, endpoints := http.NewServeMux(), http.NewServeMux()
	RegisterMinesweeper(assets, endpoints, upstream.URL, "", nil)
	response := httptest.NewRecorder()
	assets.ServeHTTP(response, httptest.NewRequest(http.MethodGet, gameAssetPrefix+"/", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Papan Minesweeper") {
		t.Fatalf("halaman game tidak diteruskan: %d %s", response.Code, response.Body)
	}
}

func TestMinesweeperRetryWaitsForHealthAndDocument(t *testing.T) {
	var state atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/health":
			if state.Load() == 0 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"status":"ok"}`))
		case "/":
			if state.Load() != 2 {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte("<!doctype html><title>Minesweeper</title>"))
		}
	}))
	defer upstream.Close()
	mux := http.NewServeMux()
	RegisterMinesweeper(mux, http.NewServeMux(), upstream.URL, "", nil)

	for phase, want := range []int{http.StatusServiceUnavailable, http.StatusServiceUnavailable, http.StatusNoContent} {
		state.Store(int32(phase))
		result := httptest.NewRecorder()
		mux.ServeHTTP(result, httptest.NewRequest(http.MethodGet, gameAssetPrefix+"/ready", nil))
		if result.Code != want || result.Header().Get("Cache-Control") != "no-store" || result.Body.Len() != 0 {
			t.Fatalf("phase %d: status=%d, want=%d, body=%q", phase, result.Code, want, result.Body)
		}
	}
}

func TestMinesweeperAccountReportsConfigurationFailure(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal authentication failure", http.StatusUnauthorized)
	}))
	defer upstream.Close()

	principal := models.AuthPrincipal{UserID: 42, Username: "Pemain", SessionID: "test-session"}
	for _, key := range []string{"", strings.Repeat("x", 32)} {
		r := httptest.NewRequest(http.MethodGet, gameAccountPath+"/current", nil)
		r = r.WithContext(context.WithValue(r.Context(), principalContextKey{}, principal))
		w := httptest.NewRecorder()
		MinesweeperProxy(upstream.URL, key, true, gameAccountPath, "/api/account").ServeHTTP(w, r)
		if w.Code != http.StatusServiceUnavailable ||
			!strings.Contains(w.Body.String(), "minesweeper_account_unconfigured") ||
			strings.Contains(w.Body.String(), "internal authentication failure") {
			t.Fatalf("status konfigurasi akun: %d %s", w.Code, w.Body)
		}
	}
}
