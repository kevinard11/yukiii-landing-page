package repository

import (
	"context"
	"fmt"

	"example.com/starter/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PermissionRepository membaca izin terkini dari database.
type PermissionRepository struct{ db *pgxpool.Pool }

// NewPermissionRepository menerima pool yang digunakan bersama repository lain.
func NewPermissionRepository(db *pgxpool.Pool) *PermissionRepository {
	return &PermissionRepository{db: db}
}

// ListForUser mengambil role aktif langsung dari database, bukan dari klaim token lama.
func (r *PermissionRepository) ListForUser(ctx context.Context, userID int64) ([]models.Permission, error) {
	return listUserPermissions(ctx, r.db, userID)
}

type permissionQuerier interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func listUserPermissions(ctx context.Context, query permissionQuerier, userID int64) ([]models.Permission, error) {
	rows, err := query.Query(ctx, `
		SELECT p.feature, p.action, rp.scope,
		       COALESCE(array_agg(sr.target_role_id ORDER BY sr.target_role_id)
		         FILTER (WHERE sr.target_role_id IS NOT NULL), ARRAY[]::smallint[])
		FROM public."user" u
		JOIN public."role" r ON r.role_id = u.role_id AND r.is_deleted = FALSE
		JOIN public.rbac_role_permissions rp ON rp.role_id = r.role_id
		JOIN public.rbac_permissions p ON p.permission_id = rp.permission_id
		LEFT JOIN public.rbac_scope_roles sr ON sr.role_id = rp.role_id AND sr.permission_id = rp.permission_id
		WHERE u.user_id = $1 AND u.is_active = TRUE AND u.is_deleted = FALSE
		GROUP BY p.feature, p.action, rp.scope ORDER BY p.feature, p.action`, userID)
	if err != nil {
		return nil, fmt.Errorf("ambil izin user: %w", err)
	}
	// Rows harus ditutup agar koneksi dapat kembali dipakai pool.
	defer rows.Close()
	permissions := make([]models.Permission, 0)
	for rows.Next() {
		var permission models.Permission
		if err := rows.Scan(&permission.Feature, &permission.Action, &permission.Scope, &permission.TargetRoleIDs); err != nil {
			return nil, fmt.Errorf("baca izin user: %w", err)
		}
		permissions = append(permissions, permission)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi izin user: %w", err)
	}
	return permissions, nil
}
