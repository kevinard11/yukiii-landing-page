package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/models"
)

// RBACService menyediakan katalog, role, dan operasi penyimpanan role.
type RBACService interface {
	ListRoles(context.Context) ([]models.RoleAccess, error)
	Catalog(context.Context) ([]models.Permission, error)
	SaveRole(context.Context, int16, string, string, []models.RolePermissionInput) (int16, error)
	DeleteRole(context.Context, int16) error
	AssignRole(context.Context, int64, int16) error
	ListAssignableUsers(context.Context) ([]models.RoleAssignee, error)
}

// RBACHandler menangani API administrasi role.
type RBACHandler struct{ service RBACService }

// NewRBACHandler menyuntikkan business service RBAC.
func NewRBACHandler(service RBACService) *RBACHandler { return &RBACHandler{service: service} }

// Roles menampilkan role atau menyimpan role dan kumpulan izin pilihan.
// @Summary List or manage application roles
// @Tags RBAC
// @Produce json
// @Security BearerAuth
// @Failure 403 {object} ErrorResponse
// @Success 200 {array} models.RoleAccess
// @Router /api/rbac/roles [get]
func (h *RBACHandler) Roles(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	switch r.Method {
	case http.MethodGet:
		roles, err := h.service.ListRoles(ctx)
		if err != nil {
			writeJSON(w, 500, ErrorResponse{Error: "Gagal mengambil role"})
			return
		}
		writeJSON(w, 200, roles)
	case http.MethodPost, http.MethodPatch:
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		var request models.SaveRoleRequest
		var roleID int16
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&request); err != nil {
			writeJSON(w, 400, ErrorResponse{Error: "Body tidak valid"})
			return
		}
		request.Name = strings.TrimSpace(request.Name)
		request.Description = strings.TrimSpace(request.Description)
		if request.Name == "" || request.Description == "" || len(request.Permissions) > 200 {
			writeJSON(w, 400, ErrorResponse{Error: "Nama, deskripsi, dan izin role tidak valid"})
			return
		}
		if !errors.Is(decoder.Decode(&struct{}{}), io.EOF) {
			writeJSON(w, 400, ErrorResponse{Error: "Body harus berisi satu objek JSON"})
			return
		}
		request.Name = strings.ToLower(request.Name)
		if request.Name == "admin" || (r.Method == http.MethodPost && request.Name == "user") || len(request.Name) > 64 || len(request.Description) > 500 {
			writeJSON(w, 400, ErrorResponse{Error: "Nama atau deskripsi role tidak valid"})
			return
		}
		if r.Method == http.MethodPatch {
			id, err := strconv.ParseInt(r.PathValue("role_id"), 10, 16)
			if err != nil || id <= 0 {
				writeJSON(w, 400, ErrorResponse{Error: "ID role tidak valid"})
				return
			}
			roleID = int16(id)
		}
		for _, permission := range request.Permissions {
			if !business.ValidPermissionScope(permission) {
				writeJSON(w, 400, ErrorResponse{Error: "Cakupan izin tidak valid"})
				return
			}
		}
		id, err := h.service.SaveRole(ctx, roleID, request.Name, request.Description, request.Permissions)
		if err != nil {
			if errors.Is(err, business.ErrPermissionDenied) {
				writeJSON(w, http.StatusForbidden, ErrorResponse{Error: "Anda tidak dapat mengelola role atau pengguna ini"})
				return
			}

			writeJSON(w, 400, ErrorResponse{Error: "Gagal menyimpan role atau izin"})
			return
		}
		writeJSON(w, 200, map[string]int16{"role_id": id})
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// Permissions mengembalikan katalog aksi yang dapat diberikan kepada role.
// @Summary List the permission catalog
// @Tags RBAC
// @Produce json
// @Security BearerAuth
// @Failure 403 {object} ErrorResponse
// @Success 200 {array} models.Permission
// @Router /api/rbac/permissions [get]
func (h *RBACHandler) Permissions(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	items, err := h.service.Catalog(ctx)
	if err != nil {
		writeJSON(w, 500, ErrorResponse{Error: "Gagal mengambil katalog izin"})
		return
	}
	writeJSON(w, 200, items)
}

// Delete menonaktifkan role nonbawaan dan mencegah role bawaan dihapus.
// @Summary Disable an unused custom role
// @Tags RBAC
// @Produce json
// @Security BearerAuth
// @Failure 403 {object} ErrorResponse
// @Param role_id path int true "ID role"
// @Success 204
// @Router /api/rbac/roles/{role_id} [delete]
func (h *RBACHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("role_id"), 10, 16)
	if err != nil {
		writeJSON(w, 400, ErrorResponse{Error: "ID role tidak valid"})
		return
	}
	if err = h.service.DeleteRole(r.Context(), int16(id)); err != nil {
		if errors.Is(err, business.ErrPermissionDenied) {
			writeJSON(w, http.StatusForbidden, ErrorResponse{Error: "Anda tidak dapat mengelola role atau pengguna ini"})
			return
		}

		writeJSON(w, http.StatusConflict, ErrorResponse{Error: "Role masih dipakai, tidak ditemukan, atau merupakan role bawaan"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Assign mengubah role pengguna. Penetapan Administrator memerlukan admin yang sudah aktif.
// @Summary Assign a role to a user
// @Description Only an existing administrator may change a user role.
// @Tags RBAC
// @Produce json
// @Security BearerAuth
// @Failure 403 {object} ErrorResponse
// @Param user_id path int true "ID pengguna"
// @Param body body models.AssignRoleRequest true "Role tujuan"
// @Success 204
// @Router /api/rbac/users/{user_id}/role [patch]
func (h *RBACHandler) Assign(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok || principal.Role.RoleName != "admin" {
		writeJSON(w, http.StatusForbidden, ErrorResponse{Error: "Hanya administrator yang dapat menetapkan role"})
		return
	}
	id, err := strconv.ParseInt(r.PathValue("user_id"), 10, 64)
	var input models.AssignRoleRequest
	if err != nil || id <= 0 || !decodeLoginSecurityBody(w, r, &input) {
		if err != nil || id <= 0 {
			writeJSON(w, 400, ErrorResponse{Error: "ID pengguna tidak valid"})
		}
		return
	}
	if input.RoleID <= 0 {
		writeJSON(w, 400, ErrorResponse{Error: "ID role tidak valid"})
		return
	}
	if err := h.service.AssignRole(r.Context(), id, input.RoleID); err != nil {
		if errors.Is(err, business.ErrPermissionDenied) {
			writeJSON(w, http.StatusForbidden, ErrorResponse{Error: "Anda tidak dapat mengelola role atau pengguna ini"})
			return
		}

		writeJSON(w, 409, ErrorResponse{Error: "Role pengguna tidak dapat diubah"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Create menyediakan dokumentasi OpenAPI untuk pembuatan role.
// @Summary Create a role and its permissions
// @Tags RBAC
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body models.SaveRoleRequest true "Metadata dan izin"
// @Success 200 {object} map[string]int
// @Failure 403 {object} ErrorResponse
// @Router /api/rbac/roles [post]
func (h *RBACHandler) Create(w http.ResponseWriter, r *http.Request) { h.Roles(w, r) }

// Update menyediakan dokumentasi OpenAPI untuk penggantian izin role.
// @Summary Replace the permissions of a custom role
// @Tags RBAC
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param role_id path int true "ID role"
// @Param body body models.SaveRoleRequest true "Metadata dan izin lengkap"
// @Success 200 {object} map[string]int
// @Failure 403 {object} ErrorResponse
// @Router /api/rbac/roles/{role_id} [patch]
func (h *RBACHandler) Update(w http.ResponseWriter, r *http.Request) { h.Roles(w, r) }

// Assignees hanya mengembalikan nama dan role yang diperlukan form penetapan.
// @Summary List users eligible for role assignment
// @Tags RBAC
// @Security BearerAuth
// @Success 200 {array} models.RoleAssignee
// @Failure 403 {object} ErrorResponse
// @Router /api/rbac/users [get]
func (h *RBACHandler) Assignees(w http.ResponseWriter, r *http.Request) {
	principal, ok := AuthenticatedPrincipal(r.Context())
	if !ok || principal.Role.RoleName != "admin" {
		writeJSON(w, http.StatusForbidden, ErrorResponse{Error: "Hanya administrator yang dapat menetapkan role"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	users, err := h.service.ListAssignableUsers(ctx)
	if err != nil {
		writeJSON(w, 500, ErrorResponse{Error: "Gagal mengambil daftar pengguna"})
		return
	}
	writeJSON(w, 200, users)
}
