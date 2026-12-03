package api

import (
	"net/http"

	"example.com/starter/backend/internal/models"
)

// AuthSessionHandler reports the current browser session and clears it on logout.
type AuthSessionHandler struct {
	sessionCookie AuthCookieConfig
}

// NewAuthSessionHandler injects the cookie policy used by session and logout endpoints.
func NewAuthSessionHandler(sessionCookie AuthCookieConfig) *AuthSessionHandler {
	return &AuthSessionHandler{sessionCookie: sessionCookie}
}

// Session returns the authenticated principal so the Vue app can restore its in-memory UI state.
// @Summary Get current session
// @Description Returns the user and role associated with the HttpOnly session cookie.
// @Tags Authentication
// @Produce json
// @Success 200 {object} AuthSessionResponse
// @Failure 401 {object} ErrorResponse
// @Router /session [get]
func (h *AuthSessionHandler) Session(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok || principal.UserID <= 0 {
		writeUnauthorized(w)
		return
	}
	writeJSON(w, http.StatusOK, AuthSessionResponse{User: principal})
}

// Logout expires the session cookie; this endpoint is public so an expired session can still be cleared.
// @Summary Log out
// @Description Clears the KevInside browser session cookie.
// @Tags Authentication
// @Success 204 "Session cleared"
// @Router /logout [post]
func (h *AuthSessionHandler) Logout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	h.sessionCookie.ForRequest(r).Clear(w)
	w.WriteHeader(http.StatusNoContent)
}

// AuthSessionResponse represents the user identity restored from a browser session cookie.
type AuthSessionResponse struct {
	User models.AuthPrincipal `json:"user"`
}
