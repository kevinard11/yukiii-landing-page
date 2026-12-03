package api

import (
	"context"
	"net/http"
	"time"

	"example.com/starter/backend/internal/models"
)

type dashboardReader interface {
	Summary(context.Context, int64) (models.DashboardSummary, error)
}

type DashboardHandler struct{ dashboard dashboardReader }

func NewDashboardHandler(dashboard dashboardReader) *DashboardHandler {
	return &DashboardHandler{dashboard: dashboard}
}

// Summary mengembalikan informasi ringkas berdasarkan izin Dashboard.
// @Summary Get scoped dashboard summary
// @Tags Dashboard
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.DashboardSummary
// @Failure 403 {object} ErrorResponse
// @Router /api/dashboard/summary [get]
func (h *DashboardHandler) Summary(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok {
		writeUnauthorized(w)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	result, err := h.dashboard.Summary(ctx, principal.UserID)
	if err != nil {
		writeJSON(w, 500, ErrorResponse{Error: "Gagal memuat dashboard"})
		return
	}
	writeJSON(w, 200, result)
}
