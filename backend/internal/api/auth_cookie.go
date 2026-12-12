package api

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"example.com/starter/backend/internal/business"
)

const authSessionLifetime = business.AuthTokenLifetime

// AuthCookieConfig contains browser session settings that do not depend on the backend's internal URL.
type AuthCookieConfig struct {
	Name           string
	Secure         bool
	SameSite       http.SameSite
	AllowedOrigins []string
	CSRFSecret     []byte
	localHTTP      bool
}

// AuthCookieConfigFromEnv reads explicit proxy-safe cookie and browser-origin settings.
func AuthCookieConfigFromEnv(appEnv string) (AuthCookieConfig, error) {
	name := strings.TrimSpace(os.Getenv("AUTH_COOKIE_NAME"))
	if name == "" {
		name = "kevinside_session"
	}
	if strings.ContainsAny(name, "=;, \t\r\n") {
		return AuthCookieConfig{}, errors.New("AUTH_COOKIE_NAME berisi karakter yang tidak valid")
	}

	secure := strings.EqualFold(strings.TrimSpace(appEnv), "production")
	if configured := strings.TrimSpace(os.Getenv("AUTH_COOKIE_SECURE")); configured != "" {
		parsed, err := strconv.ParseBool(configured)
		if err != nil {
			return AuthCookieConfig{}, fmt.Errorf("AUTH_COOKIE_SECURE tidak valid: %w", err)
		}
		secure = parsed
	}
	if strings.EqualFold(strings.TrimSpace(appEnv), "production") && !secure {
		return AuthCookieConfig{}, errors.New("AUTH_COOKIE_SECURE harus true saat APP_ENV=production; TLS dapat dihentikan di reverse proxy")
	}

	var sameSite http.SameSite
	switch strings.ToLower(strings.TrimSpace(os.Getenv("AUTH_COOKIE_SAME_SITE"))) {
	case "", "lax":
		sameSite = http.SameSiteLaxMode
	case "strict":
		sameSite = http.SameSiteStrictMode
	case "none":
		sameSite = http.SameSiteNoneMode
	default:
		return AuthCookieConfig{}, errors.New("AUTH_COOKIE_SAME_SITE harus bernilai lax, strict, atau none")
	}
	if sameSite == http.SameSiteNoneMode && !secure {
		return AuthCookieConfig{}, errors.New("AUTH_COOKIE_SAME_SITE=none memerlukan AUTH_COOKIE_SECURE=true")
	}

	origins, err := allowedOriginsFromEnv(appEnv)
	if err != nil {
		return AuthCookieConfig{}, err
	}
	// Hanya mode development yang dapat mengizinkan origin HTTP khusus untuk loopback.
	if strings.EqualFold(strings.TrimSpace(appEnv), "development") {
		for _, item := range strings.Split(os.Getenv("AUTH_LOCAL_HTTP_ORIGINS"), ",") {
			origin := strings.ToLower(strings.TrimSpace(item))
			switch origin {
			case "http://localhost:5173", "http://127.0.0.1:5173", "http://localhost:5174", "http://127.0.0.1:5174":
				if !containsOrigin(origins, origin) {
					origins = append(origins, origin)
				}
			}
		}
	}
	return AuthCookieConfig{Name: name, Secure: secure, SameSite: sameSite, AllowedOrigins: origins, localHTTP: strings.EqualFold(strings.TrimSpace(appEnv), "development")}, nil
}

// allowedOriginsFromEnv validates exact browser origins used by CORS and cookie CSRF checks.
func allowedOriginsFromEnv(appEnv string) ([]string, error) {
	configured := strings.TrimSpace(os.Getenv("AUTH_ALLOWED_ORIGINS"))
	if configured == "" {
		if strings.EqualFold(strings.TrimSpace(appEnv), "production") {
			return nil, errors.New("AUTH_ALLOWED_ORIGINS wajib diisi pada production dengan origin publik frontend")
		}
		return []string{"http://localhost:5173", "http://127.0.0.1:5173"}, nil
	}

	origins := make([]string, 0)
	for _, item := range strings.Split(configured, ",") {
		origin := strings.TrimRight(strings.TrimSpace(item), "/")
		parsed, err := url.Parse(origin)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || (parsed.Path != "" && parsed.Path != "/") {
			return nil, fmt.Errorf("origin %q pada AUTH_ALLOWED_ORIGINS tidak valid", item)
		}
		if parsed.Scheme != "http" && parsed.Scheme != "https" {
			return nil, fmt.Errorf("origin %q harus memakai HTTP atau HTTPS", item)
		}
		origins = append(origins, strings.ToLower(parsed.Scheme)+"://"+strings.ToLower(parsed.Host))
	}
	if len(origins) == 0 {
		return nil, errors.New("AUTH_ALLOWED_ORIGINS tidak boleh kosong")
	}
	return origins, nil
}

// ForRequest memilih cookie HTTP khusus untuk origin loopback yang dikonfigurasi.
func (c AuthCookieConfig) ForRequest(r *http.Request) AuthCookieConfig {
	if !c.localHTTP || !c.Secure {
		return c
	}
	// Cocokkan host beserta port. Cookie ini tetap host-only dan tidak dipakai pada domain HTTPS.
	host := strings.ToLower(r.Host)
	origin := "http://" + host
	if !containsOrigin(c.AllowedOrigins, origin) {
		return c
	}
	switch host {
	case "localhost:5173", "127.0.0.1:5173", "localhost:5174", "127.0.0.1:5174":
		if r.Method == http.MethodPost && r.Header.Get("Origin") != origin {
			return c
		}
		c.Name += "_loopback"
		c.Secure = false
		// Browser melarang SameSite=None tanpa Secure.
		if c.SameSite == http.SameSiteNoneMode {
			c.SameSite = http.SameSiteLaxMode
		}
	}
	return c
}

// Set writes the JWT as a host-only HttpOnly cookie; Secure is configured for the public deployment edge.
func (c AuthCookieConfig) Set(w http.ResponseWriter, token string) {
	// Production menolak Secure=false. Cookie tanpa Secure hanya diperlukan untuk HTTP development.
	// nosemgrep: go.lang.security.audit.net.cookie-missing-secure.cookie-missing-secure
	http.SetCookie(w, &http.Cookie{
		Name:     c.Name,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   c.Secure,
		SameSite: c.SameSite,
		Expires:  time.Now().Add(authSessionLifetime),
		MaxAge:   int(authSessionLifetime.Seconds()),
	})
}

// Clear expires the browser session cookie using the same host-only path and security settings.
func (c AuthCookieConfig) Clear(w http.ResponseWriter) {
	// Production menolak Secure=false. Cookie tanpa Secure hanya diperlukan untuk HTTP development.
	// nosemgrep: go.lang.security.audit.net.cookie-missing-secure.cookie-missing-secure
	http.SetCookie(w, &http.Cookie{
		Name:     c.Name,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   c.Secure,
		SameSite: c.SameSite,
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
	})
}
