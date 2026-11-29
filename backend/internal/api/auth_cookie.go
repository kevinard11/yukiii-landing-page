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

	sameSite := http.SameSiteLaxMode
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
	return AuthCookieConfig{Name: name, Secure: secure, SameSite: sameSite, AllowedOrigins: origins}, nil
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

// Set writes the JWT as a host-only HttpOnly cookie; Secure is configured for the public deployment edge.
func (c AuthCookieConfig) Set(w http.ResponseWriter, token string) {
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
