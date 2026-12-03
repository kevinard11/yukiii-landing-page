package api

import (
	"context"
	"net/http"
	"time"

	"example.com/starter/backend/internal/models"
)

// permissionLister hanya menyediakan operasi yang dibutuhkan endpoint ini.
type permissionLister interface {
	List(context.Context, int64) ([]models.Permission, error)
}

// PermissionHandler menyediakan izin user saat ini untuk frontend.
type PermissionHandler struct{ permissions permissionLister }

// NewPermissionHandler menyuntikkan service izin ke handler.
func NewPermissionHandler(permissions permissionLister) *PermissionHandler {
	return &PermissionHandler{permissions: permissions}
}

// Mine mengambil izin terbaru user yang telah diautentikasi.
// @Summary List current user permissions
// @Tags RBAC
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.Permission
// @Router /api/rbac/me [get]
func (h *PermissionHandler) Mine(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok {
		writeUnauthorized(w)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	permissions, err := h.permissions.List(ctx, principal.UserID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal mengambil izin"})
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, permissions)
}
