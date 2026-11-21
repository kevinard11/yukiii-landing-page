package api

import (
	"net/http"
)

// Health reports that the API process can answer requests.
// @Summary Health check
// @Description Checks that the API process is responding. This endpoint still follows API authentication rules.
// @Tags System
// @Produce json
// @Security BearerAuth
// @Success 200 {object} HealthResponse
// @Failure 401 {object} ErrorResponse
// @Router /api/health [get]
func Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, HealthResponse{Status: "ok", Message: "Backend Go berjalan"})
}
