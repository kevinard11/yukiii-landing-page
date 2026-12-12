package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/starter/backend/internal/models"
)

// validatorForEnvironment mengisolasi pemeriksaan origin dari proses login dan database.
type validatorForEnvironment struct{}

func (validatorForEnvironment) ValidateToken(token string) (models.AuthPrincipal, error) {
	return models.AuthPrincipal{UserID: 1, Username: "admin", SessionID: "test-id"}, nil
}

func (validatorForEnvironment) Check(context.Context, int64, string) (bool, error) {
	return true, nil
}

// Setiap mode mengizinkan origin sendiri, namun tetap menolak origin lain untuk cookie.
func TestCookieOriginsPerEnvironment(t *testing.T) {
	cases := []struct {
		name    string
		origin  string
		allowed []string
		status  int
	}{
		{"dev localhost", "http://localhost:5173", []string{"http://localhost:5173", "http://127.0.0.1:5173"}, http.StatusNoContent},
		{"docker loopback", "http://127.0.0.1:5173", []string{"http://localhost:5173", "http://127.0.0.1:5173"}, http.StatusNoContent},
		{"k3s localhost", "http://localhost:5174", []string{"http://localhost:5174", "http://127.0.0.1:5174"}, http.StatusNoContent},
		{"k3s loopback", "http://127.0.0.1:5174", []string{"http://localhost:5174", "http://127.0.0.1:5174"}, http.StatusNoContent},
		{"origin tidak dikenal", "http://example.invalid", []string{"http://localhost:5174"}, http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cookie := AuthCookieConfig{Name: "session", AllowedOrigins: tc.allowed, CSRFSecret: []byte("test")}
			handler := RequireAuth(validatorForEnvironment{}, cookie, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }), nil, validatorForEnvironment{})
			request := httptest.NewRequest(http.MethodPatch, "/todos/1", nil)
			request.Header.Set("Origin", tc.origin)
			request.Header.Set("X-CSRF-Token", cookie.csrfToken("test-id"))
			request.AddCookie(&http.Cookie{Name: "session", Value: "test"})
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != tc.status {
				t.Errorf("status = %d, ingin %d", response.Code, tc.status)
			}
		})
	}
}

// Uji round trip cookie dari endpoint login sampai middleware menerima sesi.
func TestDevelopmentLoopbackSessionWithHTTPSGateway(t *testing.T) {
	t.Setenv("AUTH_COOKIE_NAME", "session")
	t.Setenv("AUTH_COOKIE_SECURE", "true")
	t.Setenv("AUTH_COOKIE_SAME_SITE", "lax")
	t.Setenv("AUTH_ALLOWED_ORIGINS", "https://yukiii-kevinside.com")
	t.Setenv("AUTH_LOCAL_HTTP_ORIGINS", "http://localhost:5173,http://127.0.0.1:5174")

	for _, tc := range []struct {
		env, origin, cookieName string
		secure                  bool
	}{
		{"development", "http://localhost:5173", "session_loopback", false},
		{"development", "http://127.0.0.1:5174", "session_loopback", false},
		{"development", "https://yukiii-kevinside.com", "session", true},
		{"production", "http://localhost:5173", "session", true},
	} {
		t.Run(tc.env+" "+tc.origin, func(t *testing.T) {
			config, err := AuthCookieConfigFromEnv(tc.env)
			if err != nil {
				t.Fatal(err)
			}
			login := httptest.NewRequest(http.MethodPost, tc.origin+"/login", nil)
			login.Header.Set("Origin", tc.origin)
			response := httptest.NewRecorder()
			config.ForRequest(login).Set(response, "example")
			cookies := response.Result().Cookies()
			if len(cookies) != 1 {
				t.Fatalf("jumlah cookie = %d", len(cookies))
			}
			cookie := cookies[0]
			if cookie.Name != tc.cookieName || cookie.Secure != tc.secure || !cookie.HttpOnly || cookie.Domain != "" {
				t.Fatalf("atribut cookie tidak sesuai untuk %s", tc.origin)
			}
			logoutResponse := httptest.NewRecorder()
			config.ForRequest(login).Clear(logoutResponse)
			expired := logoutResponse.Result().Cookies()
			if len(expired) != 1 || expired[0].Name != tc.cookieName || expired[0].Secure != tc.secure || expired[0].MaxAge >= 0 {
				t.Fatalf("atribut penghapusan cookie tidak sesuai untuk %s", tc.origin)
			}
			if tc.env == "production" {
				if containsOrigin(config.AllowedOrigins, tc.origin) {
					t.Fatal("origin HTTP lokal diizinkan di production")
				}
				return
			}
			session := httptest.NewRequest(http.MethodGet, tc.origin+"/session", nil)
			session.AddCookie(cookie)
			sessionResponse := httptest.NewRecorder()
			handler := NewAuthSessionHandler(config, nil, nil)
			RequireAuth(validatorForEnvironment{}, config, http.HandlerFunc(handler.Session), nil, validatorForEnvironment{}).ServeHTTP(sessionResponse, session)
			if sessionResponse.Code != http.StatusOK {
				t.Fatalf("status sesi = %d, ingin 200", sessionResponse.Code)
			}
		})
	}
}
