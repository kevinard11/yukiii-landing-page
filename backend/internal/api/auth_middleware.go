package api

import (
	"context"
	"net/http"
	"strings"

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

// RequireAuth Memvalidasi Bearer token dan menaruh principal user ke context request.
func RequireAuth(tokens tokenValidator, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions || isPublicRequest(r) {
			next.ServeHTTP(w, r)
			return
		}

		authorization := strings.TrimSpace(r.Header.Get("Authorization"))
		scheme, tokenString, hasToken := strings.Cut(authorization, " ")
		if !hasToken || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(tokenString) == "" {
			writeUnauthorized(w)
			return
		}
		tokenString = strings.TrimSpace(tokenString)

		if tokens == nil {
			writeUnauthorized(w)
			return
		}
		principal, err := tokens.ValidateToken(tokenString)
		if err != nil {
			writeUnauthorized(w)
			return
		}

		logging.SetUsername(r.Context(), principal.Username)
		// context.WithValue membuat salinan context yang membawa principal tanpa mengubah request asli.
		ctx := context.WithValue(r.Context(), principalContextKey{}, principal)
		// WithContext meneruskan request baru yang identitasnya dapat dibaca handler berikutnya.
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// isPublicRequest memeriksa public request pada lapisan HTTP API.
func isPublicRequest(r *http.Request) bool {
	switch {
	case r.Method == http.MethodPost && (r.URL.Path == "/login" || r.URL.Path == "/signup" || r.URL.Path == "/reset-password"):
		return true
	case r.Method == http.MethodPatch && r.URL.Path == "/reset-password":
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
