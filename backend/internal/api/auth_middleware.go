package api

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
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

type sessionVerifier interface {
	Check(context.Context, int64, string) (bool, error)
}

type activeUserReader interface {
	GetUserByID(context.Context, int64) (models.User, error)
}

func RequireAuth(tokens tokenValidator, cookie AuthCookieConfig, next http.Handler, users activeUserReader, sessions sessionVerifier) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie := cookie.ForRequest(r)
		if r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		if isPublicRequest(r) {
			// Permintaan CLI tanpa Origin tetap didukung. Browser lintas origin ditolak sebelum membaca body.
			origin := r.Header.Get("Origin")
			if (origin != "" && !containsOrigin(cookie.AllowedOrigins, origin)) ||
				(origin == "" && r.Header.Get("Sec-Fetch-Site") != "") {
				writeJSON(w, http.StatusForbidden, ErrorResponse{Error: "Origin request tidak diizinkan"})
				return
			}
			next.ServeHTTP(w, r)
			return
		}

		authorization := strings.TrimSpace(r.Header.Get("Authorization"))
		cookieSession := authorization == ""
		var tokenString string
		if !cookieSession {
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
		}

		if tokens == nil {
			if cookieSession {
				cookie.Clear(w)
			}
			writeUnauthorized(w)
			return
		}
		principal, err := tokens.ValidateToken(tokenString)
		if err != nil || (cookieSession && principal.SessionID == "") {
			if cookieSession {
				cookie.Clear(w)
			}
			writeUnauthorized(w)
			return
		}
		// Token membuktikan identitas; role aktif selalu berasal dari catatan pengguna terbaru.
		if principal.SessionID != "" {
			ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			active, err := sessions.Check(ctx, principal.UserID, principal.SessionID)
			cancel()
			if err != nil {
				writeJSON(w, http.StatusServiceUnavailable, ErrorResponse{Error: "Sesi tidak dapat diperiksa"})
				return
			}
			if !active {
				if cookieSession {
					cookie.Clear(w)
				}
				writeUnauthorized(w)
				return
			}
		}
		if users != nil {
			ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			user, err := users.GetUserByID(ctx, principal.UserID)
			cancel()
			if err != nil || !user.IsActive || (principal.SessionID == "" && user.TOTPRequired) {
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

		if cookieSession && isUnsafeMethod(r.Method) {
			expected := cookie.csrfToken(principal.SessionID)
			if expected == "" || !hmac.Equal([]byte(expected), []byte(r.Header.Get("X-CSRF-Token"))) {
				writeJSON(w, http.StatusForbidden, ErrorResponse{Error: "Token CSRF tidak valid"})
				return
			}
		}

		// context.WithValue membuat salinan context yang membawa principal tanpa mengubah request asli.
		ctx := context.WithValue(r.Context(), principalContextKey{}, principal)
		// WithContext meneruskan request baru yang identitasnya dapat dibaca handler berikutnya.
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// csrfToken memakai konteks HMAC terpisah dari penandatanganan JWT.
func (c AuthCookieConfig) csrfToken(sessionID string) string {
	if sessionID == "" || len(c.CSRFSecret) == 0 {
		return ""
	}
	mac := hmac.New(sha256.New, c.CSRFSecret)
	mac.Write([]byte("kevinside:csrf:v1:" + sessionID))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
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
	case r.Method == http.MethodPost && (r.URL.Path == gameCasualPath+"/games" ||
		(strings.HasPrefix(r.URL.Path, gameCasualPath+"/games/") && strings.HasSuffix(r.URL.Path, "/moves"))):
		return true
	case r.Method == http.MethodPost && (r.URL.Path == "/login" || r.URL.Path == "/login/totp" || r.URL.Path == "/signup" || r.URL.Path == "/reset-password"):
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
