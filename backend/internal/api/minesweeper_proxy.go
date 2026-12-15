package api

import (
	"encoding/hex"
	"errors"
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

// MinesweeperProxy meneruskan hanya rute yang didaftarkan. Cookie, token sesi
// dan header identitas dari browser tidak boleh mencapai aplikasi terpisah.
func MinesweeperProxy(rawURL, key string, account bool, prefix, upstreamPrefix string) http.HandlerFunc {
	target, err := url.Parse(rawURL)
	if err != nil || target.Host == "" || target.User != nil ||
		(target.Scheme != "http" && target.Scheme != "https") ||
		(target.Path != "" && target.Path != "/") || target.RawQuery != "" || target.Fragment != "" ||
		(account && len(key) < 32) {
		return func(w http.ResponseWriter, r *http.Request) {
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
