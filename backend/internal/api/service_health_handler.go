package api

import (
	"context"
	"net/http"

	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/models"
)

// serviceHealthChecker menyediakan hasil pemeriksaan dependency ke handler HTTP.
type serviceHealthChecker interface {
	Check(ctx context.Context, service string) models.ServiceHealth
}

// ServiceHealthHandler menangani endpoint healthcheck dependency aplikasi.
type ServiceHealthHandler struct {
	health serviceHealthChecker
}

// NewServiceHealthHandler menghubungkan handler HTTP dengan business healthcheck service.
func NewServiceHealthHandler(health *business.ServiceHealthService) *ServiceHealthHandler {
	return &ServiceHealthHandler{health: health}
}

// MinIO memeriksa ketersediaan MinIO dan bucket yang dikonfigurasi.
// @Summary Health check MinIO
// @Description Checks configured MinIO connectivity and bucket access. Requires service-specific read permission.
// @Tags System
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.ServiceHealth
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /api/health/minio [get]
func (h *ServiceHealthHandler) MinIO(w http.ResponseWriter, r *http.Request) {
	h.check(w, r, "minio")
}

// Wazuh memeriksa konektivitas endpoint probe Wazuh yang dikonfigurasi.
// @Summary Health check Wazuh
// @Description Checks TCP connectivity to the configured Wazuh probe address. Requires service-specific read permission.
// @Tags System
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.ServiceHealth
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /api/health/wazuh [get]
func (h *ServiceHealthHandler) Wazuh(w http.ResponseWriter, r *http.Request) {
	h.check(w, r, "wazuh")
}

// check membatasi status dependency kepada admin dan tetap membalas 200 untuk hasil healthcheck offline.
func (h *ServiceHealthHandler) check(w http.ResponseWriter, r *http.Request, service string) {
	// Status HTTP 200 berarti permintaan pemeriksaan berhasil diproses; status JSON menunjukkan kondisi dependency.
	writeJSON(w, http.StatusOK, h.health.Check(r.Context(), service))
}

// @Summary Check Frontend availability
// @Tags System
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.ServiceHealth
// @Failure 403 {object} ErrorResponse
// @Router /api/health/frontend [get]
func (h *ServiceHealthHandler) Frontend(w http.ResponseWriter, r *http.Request) {
	h.check(w, r, "frontend")
}

// @Summary Check Nginx availability
// @Tags System
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.ServiceHealth
// @Failure 403 {object} ErrorResponse
// @Router /api/health/nginx [get]
func (h *ServiceHealthHandler) Nginx(w http.ResponseWriter, r *http.Request) { h.check(w, r, "nginx") }

// Traefik memeriksa ping pada gateway yang dikonfigurasi.
// @Summary Check Traefik availability
// @Tags System
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.ServiceHealth
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /api/health/traefik [get]
func (h *ServiceHealthHandler) Traefik(w http.ResponseWriter, r *http.Request) {
	h.check(w, r, "traefik")
}

// Minesweeper memeriksa backend game yang terhubung ke KevInside.
// @Summary Check Minesweeper availability
// @Tags System
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.ServiceHealth
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Router /api/health/minesweeper [get]
func (h *ServiceHealthHandler) Minesweeper(w http.ResponseWriter, r *http.Request) {
	h.check(w, r, "minesweeper")
}
