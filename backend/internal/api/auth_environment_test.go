package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/starter/backend/internal/models"
)

// validatorForEnvironment mengisolasi pemeriksaan origin dari proses login dan database.
type validatorForEnvironment struct{}

func (validatorForEnvironment) ValidateToken(token string) (models.AuthPrincipal, error) {
	return models.AuthPrincipal{UserID: 1, Username: "admin"}, nil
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
			handler := RequireAuth(validatorForEnvironment{}, AuthCookieConfig{Name: "session", AllowedOrigins: tc.allowed}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
			request := httptest.NewRequest(http.MethodPatch, "/todos/1", nil)
			request.Header.Set("Origin", tc.origin)
			request.AddCookie(&http.Cookie{Name: "session", Value: "test"})
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != tc.status {
				t.Errorf("status = %d, ingin %d", response.Code, tc.status)
			}
		})
	}
}
