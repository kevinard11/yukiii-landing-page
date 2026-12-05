package business

import (
	"context"
	"errors"
	"strings"

	"example.com/starter/backend/internal/models"
)

// ErrPermissionDenied menandakan izin tidak ditemukan atau cakupannya tidak mencakup data.
var ErrPermissionDenied = errors.New("akses tidak diizinkan")

// permissionReader memisahkan aturan bisnis dari cara izin disimpan.
type permissionReader interface {
	ListForUser(context.Context, int64) ([]models.Permission, error)
}

// PermissionService memeriksa izin user berdasarkan data terbaru di database.
type PermissionService struct{ permissions permissionReader }

// NewPermissionService menyediakan akses repository kepada service.
func NewPermissionService(permissions permissionReader) *PermissionService {
	return &PermissionService{permissions: permissions}
}

// List membaca izin yang saat ini berlaku; error tidak dianggap sebagai izin.
func (s *PermissionService) List(ctx context.Context, userID int64) ([]models.Permission, error) {
	if userID <= 0 {
		return nil, ErrPermissionDenied
	}
	return s.permissions.ListForUser(ctx, userID)
}

// Allowed menentukan izin fitur serta cakupan pemilik suatu data.
func Allowed(permissions []models.Permission, feature, action string, actorID, ownerID int64, ownerRoleID int16) bool {
	if actorID <= 0 || ownerID <= 0 {
		return false
	}
	for _, permission := range permissions {
		if permission.Feature != feature || permission.Action != action {
			continue
		}
		switch permission.Scope {
		case "all":
			return true
		case "own":
			return actorID == ownerID
		case "role":
			for _, roleID := range permission.TargetRoleIDs {
				if roleID == ownerRoleID && roleID > 0 {
					return true
				}
			}
		}
	}
	return false
}

// ValidPermissionScope mengizinkan cakupan data hanya untuk fitur yang mempunyai kepemilikan.
func ValidPermissionScope(p models.RolePermissionInput) bool {
	if p.Feature == "roles" {
		return p.Scope == "all" && len(p.TargetRoleIDs) == 0
	}
	if p.Action == "create" || p.Action == "read_shared" || strings.HasPrefix(p.Feature, "healthcheck_") {
		return p.Scope == "own" && len(p.TargetRoleIDs) == 0
	}
	switch p.Scope {
	case "own", "all":
		return len(p.TargetRoleIDs) == 0
	case "role":
		return len(p.TargetRoleIDs) > 0 && len(p.TargetRoleIDs) <= 100
	default:
		return false
	}
}

// CanDelegatePermission mencegah pengelola memberi aksi atau cakupan yang melebihi izinnya.
func CanDelegatePermission(owned []models.Permission, target models.RolePermissionInput) bool {
	if target.Feature == "roles" || !ValidPermissionScope(target) {
		return false
	}
	for _, permission := range owned {
		if permission.Feature != target.Feature || permission.Action != target.Action {
			continue
		}
		if permission.Scope == "all" || (target.Scope == "own" && permission.Scope == "own") {
			return true
		}
		if permission.Scope == "role" && target.Scope == "role" {
			allowed := make(map[int16]bool, len(permission.TargetRoleIDs))
			for _, role := range permission.TargetRoleIDs {
				allowed[role] = true
			}
			for _, role := range target.TargetRoleIDs {
				if !allowed[role] {
					return false
				}
			}
			return true
		}
	}
	return false
}
