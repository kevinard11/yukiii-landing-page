package api

import (
	"context"
	"net/http"
	"strings"
	"time"

	"example.com/starter/backend/internal/audit"
	"example.com/starter/backend/internal/logging"
	"example.com/starter/backend/internal/models"
)

// tokenValidator menyimpan state yang dibutuhkan fitur token validator.
type tokenValidator interface {
	ValidateToken(token string) (models.AuthPrincipal, error)
}

// principalContextKey menyimpan state yang dibutuhkan fitur identitas user context key.
type principalContextKey struct{}

// AuthenticatedPrincipal mengambil identitas user yang sudah diautentikasi.
func AuthenticatedPrincipal(ctx context.Context) (models.AuthPrincipal, bool) {
	principal, ok := ctx.Value(principalContextKey{}).(models.AuthPrincipal)
	return principal, ok
}

// RequireAuth validates a bearer token or browser cookie and adds the authenticated principal to the request context.
func RequireAuth(tokens tokenValidator, cookie AuthCookieConfig, next http.Handler, users ...interface {
	GetUserByID(context.Context, int64) (models.User, error)
}) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie := cookie.ForRequest(r)
		if r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		if isPublicRequest(r) {
			// Logout tetap boleh menghapus cookie yang sudah kedaluwarsa; identitas hanya dicatat jika token valid.
			if r.Method == http.MethodPost && r.URL.Path == "/logout" {
				attachOptionalLogoutActor(r, tokens, cookie)
			}
			next.ServeHTTP(w, r)
			return
		}

		authorization := strings.TrimSpace(r.Header.Get("Authorization"))
		cookieSession := false
		var tokenString string
		if authorization != "" {
			scheme, value, hasToken := strings.Cut(authorization, " ")
			if !hasToken || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(value) == "" {
				writeUnauthorized(w)
				return
			}
			tokenString = strings.TrimSpace(value)
		} else {
			sessionCookie, err := r.Cookie(cookie.Name)
			if err != nil || strings.TrimSpace(sessionCookie.Value) == "" {
				writeUnauthorized(w)
				return
			}
			tokenString = sessionCookie.Value
			cookieSession = true
		}

		if tokens == nil {
			if cookieSession {
				cookie.Clear(w)
			}
			writeUnauthorized(w)
			return
		}
		principal, err := tokens.ValidateToken(tokenString)
		if err != nil {
			if cookieSession {
				cookie.Clear(w)
			}
			writeUnauthorized(w)
			return
		}
		// Token membuktikan identitas; role aktif selalu berasal dari catatan pengguna terbaru.
		if len(users) > 0 {
			ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			user, err := users[0].GetUserByID(ctx, principal.UserID)
			cancel()
			if err != nil || !user.IsActive {
				writeUnauthorized(w)
				return
			}
			principal.Role, principal.Username = user.Role, user.Username
		}
		// Identitas dari token yang sudah valid tetap dicatat jika pemeriksaan origin menolak request.
		audit.SetAuthenticatedActor(r.Context(), principal.UserID, principal.Username)
		logging.SetUsername(r.Context(), principal.Username)
		// Cookie dikirim otomatis browser, jadi request yang mengubah data harus berasal dari origin frontend resmi.
		if cookieSession && isUnsafeMethod(r.Method) && !containsOrigin(cookie.AllowedOrigins, r.Header.Get("Origin")) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "Origin request tidak diizinkan"})
			return
		}

		// context.WithValue membuat salinan context yang membawa principal tanpa mengubah request asli.
		ctx := context.WithValue(r.Context(), principalContextKey{}, principal)
		// WithContext meneruskan request baru yang identitasnya dapat dibaca handler berikutnya.
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// attachOptionalLogoutActor mengaitkan logout dengan user jika cookie/token sesi masih dapat diverifikasi.
func attachOptionalLogoutActor(r *http.Request, tokens tokenValidator, cookie AuthCookieConfig) {
	if tokens == nil {
		return
	}
	var token string
	if authorization := strings.TrimSpace(r.Header.Get("Authorization")); authorization != "" {
		scheme, value, ok := strings.Cut(authorization, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") {
			return
		}
		token = strings.TrimSpace(value)
	} else if session, err := r.Cookie(cookie.Name); err == nil {
		token = strings.TrimSpace(session.Value)
	}
	if token == "" {
		return
	}
	principal, err := tokens.ValidateToken(token)
	if err != nil {
		return
	}
	audit.SetAuthenticatedActor(r.Context(), principal.UserID, principal.Username)
	logging.SetUsername(r.Context(), principal.Username)
}

// isUnsafeMethod menandai HTTP method yang mengubah state dan membutuhkan pemeriksaan origin untuk cookie.
func isUnsafeMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

// containsOrigin mencocokkan origin secara persis, tanpa menerima wildcard atau origin turunan.
func containsOrigin(allowedOrigins []string, requestOrigin string) bool {
	requestOrigin = strings.TrimRight(strings.TrimSpace(requestOrigin), "/")
	if requestOrigin == "" {
		return false
	}
	for _, allowed := range allowedOrigins {
		if requestOrigin == allowed {
			return true
		}
	}
	return false
}

// isPublicRequest memeriksa public request pada lapisan HTTP API.
func isPublicRequest(r *http.Request) bool {
	switch {
	case r.Method == http.MethodPost && (r.URL.Path == "/login" || r.URL.Path == "/signup" || r.URL.Path == "/reset-password"):
		return true
	case r.Method == http.MethodPatch && r.URL.Path == "/reset-password":
		return true
	case r.Method == http.MethodPost && r.URL.Path == "/logout":
		return true
	default:
		return false
	}
}

// writeUnauthorized menulis unauthorized pada lapisan HTTP API.
func writeUnauthorized(w http.ResponseWriter) {
	writeJSON(w, http.StatusUnauthorized, map[string]string{
		"error": "Token tidak valid atau tidak tersedia",
	})
}
