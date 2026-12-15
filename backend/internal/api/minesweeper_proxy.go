package api

import (
	"context"
	_ "embed"
	"encoding/hex"
	"errors"
	"html/template"
	"io"
	"mime"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	gameAssetPrefix = "/apps/minesweeper"
	gameAPIPrefix   = "/api/minesweeper"
	gameCasualPath  = gameAPIPrefix + "/casual"
	gameAccountPath = gameAPIPrefix + "/account"
)

//go:embed minesweeper_unavailable.html
var minesweeperUnavailableHTML string

//go:embed minesweeper_retry.js
var minesweeperRetryJS string

var minesweeperUnavailablePage = template.Must(template.New("minesweeper-unavailable").Parse(minesweeperUnavailableHTML))

func isMinesweeperDocument(r *http.Request, prefix string) bool {
	// ReverseProxy memberi path upstream pada ErrorHandler setelah Rewrite.
	return prefix == gameAssetPrefix && (r.URL.Path == gameAssetPrefix+"/" || r.URL.Path == "/")
}

func writeMinesweeperUnavailable(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; connect-src 'self'; style-src 'unsafe-inline'; frame-ancestors 'self'; base-uri 'none'; form-action 'none'")
	w.WriteHeader(http.StatusServiceUnavailable)
	_ = minesweeperUnavailablePage.Execute(w, r.URL.Query().Get("account") == "1")
}

func minesweeperTarget(rawURL string) *url.URL {
	target, err := url.Parse(rawURL)
	if err != nil || target.Host == "" || target.User != nil ||
		(target.Scheme != "http" && target.Scheme != "https") ||
		(target.Path != "" && target.Path != "/") || target.RawQuery != "" || target.Fragment != "" {
		return nil
	}
	return target
}

// minesweeperReadiness mengembalikan status saja setelah API dan dokumen game siap.
func minesweeperReadiness(rawURL string) http.HandlerFunc {
	target := minesweeperTarget(rawURL)
	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if target == nil ||
			!minesweeperProbe(ctx, client, target, "/api/health", "application/json") ||
			!minesweeperProbe(ctx, client, target, "/", "text/html") {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func minesweeperProbe(ctx context.Context, client *http.Client, target *url.URL, path, contentType string) bool {
	probeURL := *target
	probeURL.Path = path
	probeURL.RawPath = ""
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, probeURL.String(), nil)
	if err != nil {
		return false
	}
	response, err := client.Do(request)
	if err != nil {
		return false
	}
	defer response.Body.Close()
	mediaType, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if response.StatusCode != http.StatusOK || mediaType != contentType {
		return false
	}
	// Baca respons kecil sampai selesai agar koneksi bisa dipakai lagi.
	_, err = io.Copy(io.Discard, io.LimitReader(response.Body, 64<<10))
	return err == nil
}

var errMinesweeperAccountRejected = errors.New("Minesweeper account proxy credentials rejected")

func writeMinesweeperAccountUnavailable(w http.ResponseWriter) {
	writeJSON(w, http.StatusServiceUnavailable, map[string]string{
		"code":  "minesweeper_account_unconfigured",
		"error": "Koneksi akun KevInside dan Minesweeper belum siap",
	})
}

// MinesweeperProxy meneruskan hanya rute yang didaftarkan. Cookie, token sesi
// dan header identitas dari browser tidak boleh mencapai aplikasi terpisah.
func MinesweeperProxy(rawURL, key string, account bool, prefix, upstreamPrefix string) http.HandlerFunc {
	target := minesweeperTarget(rawURL)
	if target == nil || (account && len(key) < 32) {
		return func(w http.ResponseWriter, r *http.Request) {
			if isMinesweeperDocument(r, prefix) {
				writeMinesweeperUnavailable(w, r)
				return
			}
			if account {
				writeMinesweeperAccountUnavailable(w)
				return
			}
			writeJSON(w, http.StatusServiceUnavailable, ErrorResponse{Error: "Minesweeper belum dikonfigurasi"})
		}
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = 10 * time.Second
	proxy := &httputil.ReverseProxy{
		Transport: transport,
		Rewrite: func(p *httputil.ProxyRequest) {
			p.SetURL(target)
			p.Out.URL.Path = upstreamPrefix + strings.TrimPrefix(p.In.URL.Path, prefix)
			p.Out.URL.RawPath = ""
			p.Out.Header = make(http.Header)
			for _, name := range []string{"Content-Type", "Accept"} {
				if value := p.In.Header.Get(name); value != "" {
					p.Out.Header.Set(name, value)
				}
			}
			if account {
				principal, _ := AuthenticatedPrincipal(p.In.Context())
				p.Out.Header.Set("X-Minesweeper-User", strconv.FormatInt(principal.UserID, 10))
				p.Out.Header.Set("X-Minesweeper-Username", hex.EncodeToString([]byte(principal.Username)))
				p.Out.Header.Set("X-Minesweeper-Proxy-Key", key)
			}
		},
		ModifyResponse: func(response *http.Response) error {
			response.Header.Del("Set-Cookie")
			// Sesi sudah lolos di KevInside. Respons 401 ini berasal dari koneksi internal game.
			if account && response.StatusCode == http.StatusUnauthorized {
				return errMinesweeperAccountRejected
			}
			if isMinesweeperDocument(response.Request, prefix) &&
				(response.StatusCode != http.StatusOK || !strings.HasPrefix(response.Header.Get("Content-Type"), "text/html")) {
				return errors.New("Minesweeper upstream did not return a game document")
			}
			if response.StatusCode >= 300 && response.StatusCode < 400 && response.Header.Get("Location") != "" {
				return errors.New("unexpected redirect from Minesweeper upstream")
			}
			response.Header.Set("Content-Security-Policy", "frame-ancestors 'self'")
			if prefix != gameAssetPrefix || response.Request.URL.Path == "/" {
				response.Header.Set("Cache-Control", "no-store")
			}
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			if errors.Is(err, errMinesweeperAccountRejected) {
				writeMinesweeperAccountUnavailable(w)
				return
			}
			if isMinesweeperDocument(r, prefix) {
				writeMinesweeperUnavailable(w, r)
				return
			}
			writeJSON(w, http.StatusBadGateway, ErrorResponse{Error: "Minesweeper sedang tidak dapat dijangkau"})
		},
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if account {
			principal, ok := AuthenticatedPrincipal(r.Context())
			if !ok || principal.SessionID == "" {
				writeUnauthorized(w)
				return
			}
		}
		if r.Method == http.MethodPost {
			r.Body = http.MaxBytesReader(w, r.Body, 4096)
		}
		proxy.ServeHTTP(w, r)
	}
}

func RegisterMinesweeper(assets, api *http.ServeMux, rawURL, key string, permissions permissionLister) {
	publicFiles := MinesweeperProxy(rawURL, "", false, gameAssetPrefix, "")
	assets.HandleFunc("GET "+gameAssetPrefix+"/ready", minesweeperReadiness(rawURL))
	assets.HandleFunc("GET "+gameAssetPrefix+"/retry.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		http.ServeContent(w, r, "retry.js", time.Time{}, strings.NewReader(minesweeperRetryJS))
	})
	assets.HandleFunc("GET "+gameAssetPrefix+"/{$}", publicFiles)
	assets.HandleFunc("GET "+gameAssetPrefix+"/assets/{file}", publicFiles)
	casual := MinesweeperProxy(rawURL, "", false, gameCasualPath, "/api")
	api.HandleFunc("POST "+gameCasualPath+"/games", casual)
	api.HandleFunc("POST "+gameCasualPath+"/games/{game_id}/moves", casual)
	account := MinesweeperProxy(rawURL, key, true, gameAccountPath, "/api/account")
	for _, pattern := range []string{
		"GET " + gameAccountPath + "/current", "GET " + gameAccountPath + "/dashboard",
		"POST " + gameAccountPath + "/games", "POST " + gameAccountPath + "/games/{game_id}/moves",
	} {
		api.HandleFunc(pattern, RequireFeaturePermission(permissions, nil, pattern, account))
	}
}
