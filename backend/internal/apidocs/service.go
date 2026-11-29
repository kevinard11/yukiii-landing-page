// Package apidocs registers the generated Swagger UI in non-production environments.
package apidocs

import (
	_ "embed"
	"net/http"
	"os"
	"strings"

	_ "example.com/starter/backend/docs"
	swagger "github.com/swaggo/http-swagger/v2"
)

//go:embed form_toggle.js
var formToggleScript string

// Register mounts Swagger UI outside the authenticated API handler.
// It is enabled by default outside production and can be controlled explicitly
// with SWAGGER_ENABLED=true|false.
func Register(mux *http.ServeMux) {
	if !enabled() {
		return
	}
	mux.Handle("GET /swagger/", swagger.Handler(
		swagger.URL("/swagger/doc.json"),
		swagger.UIConfig(map[string]string{
			"requestInterceptor": `(request) => {
				const headers = request.headers || {};
				const authorizationKey = Object.keys(headers).find(
					(key) => key.toLowerCase() === "authorization"
				);
				if (authorizationKey) {
					const token = String(headers[authorizationKey]).trim();
					if (token && !/^Bearer\s/i.test(token)) {
						headers[authorizationKey] = "Bearer " + token;
					}
				}
				request.headers = headers;
				return request;
			}`,
		}),
		// Keep a statement separator between http-swagger's `window.ui = ui`
		// assignment and the embedded script, even if a formatter removes its
		// own leading semicolon.
		swagger.AfterScript(";\n"+formToggleScript),
	))
}

// enabled menyiapkan dokumentasi API untuk Swagger.
func enabled() bool {
	if value := strings.TrimSpace(os.Getenv("SWAGGER_ENABLED")); value != "" {
		return strings.EqualFold(strings.TrimSpace(value), "true") || strings.TrimSpace(value) == "1"
	}
	return !strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production")
}
