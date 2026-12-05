package repository

import (
	"context"
	"fmt"

	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RBACRepository mengelola katalog izin dan relasi izin-role.
type RBACRepository struct{ db *pgxpool.Pool }

// NewRBACRepository membuat repository RBAC.
func NewRBACRepository(db *pgxpool.Pool) *RBACRepository { return &RBACRepository{db: db} }

// ListRoles mengambil daftar role beserta semua izin yang melekat.
func (r *RBACRepository) ListRoles(ctx context.Context) ([]models.RoleAccess, error) {
	rows, err := r.db.Query(ctx, `SELECT r.role_id, r.role_name, r.role_description,
		COALESCE(p.feature,''), COALESCE(p.action,''), COALESCE(rp.scope,''),
		COALESCE(array_agg(sr.target_role_id) FILTER (WHERE sr.target_role_id IS NOT NULL), ARRAY[]::smallint[])
		FROM public."role" r LEFT JOIN public.rbac_role_permissions rp ON rp.role_id=r.role_id
		LEFT JOIN public.rbac_permissions p ON p.permission_id=rp.permission_id
		LEFT JOIN public.rbac_scope_roles sr ON sr.role_id=rp.role_id AND sr.permission_id=rp.permission_id
		WHERE r.is_deleted=FALSE GROUP BY r.role_id,r.role_name,r.role_description,p.feature,p.action,rp.scope
		ORDER BY r.role_id,p.feature,p.action`)
	if err != nil {
		return nil, fmt.Errorf("list role access: %w", err)
	}
	defer rows.Close()
	byID := map[int16]int{}
	result := []models.RoleAccess{}
	for rows.Next() {
		var role models.RoleAccess
		var permission models.Permission
		if err := rows.Scan(&role.RoleID, &role.RoleName, &role.RoleDescription, &permission.Feature, &permission.Action, &permission.Scope, &permission.TargetRoleIDs); err != nil {
			return nil, err
		}
		index, exists := byID[role.RoleID]
		if !exists {
			role.Permissions = []models.Permission{}
			result = append(result, role)
			index = len(result) - 1
			byID[role.RoleID] = index
		}
		if permission.Feature != "" {
			result[index].Permissions = append(result[index].Permissions, permission)
		}
	}
	return result, rows.Err()
}

// Catalog mengembalikan izin yang tersedia untuk form admin.
func (r *RBACRepository) Catalog(ctx context.Context) ([]models.Permission, error) {
	rows, err := r.db.Query(ctx, `SELECT feature,action FROM public.rbac_permissions ORDER BY feature,action`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []models.Permission{}
	for rows.Next() {
		var p models.Permission
		if err := rows.Scan(&p.Feature, &p.Action); err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

// SaveRole membuat atau memperbarui role dan mengganti seluruh permission secara transaksional.
func (r *RBACRepository) SaveRole(ctx context.Context, roleID int16, name, description string, items []models.RolePermissionInput) (int16, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	action := "edit"
	if roleID == 0 {
		action = "create"
	}
	actor, err := lockRoleManagement(ctx, tx, action)
	if err != nil {
		return 0, err
	}
	if roleID != 0 {
		if err := checkManagedRole(ctx, tx, actor, roleID, false); err != nil {
			return 0, err
		}
	}
	if !actor.admin {
		owned, err := listUserPermissions(ctx, tx, models.RequestAccessScope(ctx).ActorID)
		if err != nil {
			return 0, err
		}
		for _, item := range items {
			if !business.CanDelegatePermission(owned, item) {
				return 0, business.ErrPermissionDenied
			}
		}
	}
	if roleID == 0 {
		err = tx.QueryRow(ctx, `INSERT INTO public."role"(role_name,role_description) VALUES($1,$2) RETURNING role_id`, name, description).Scan(&roleID)
	} else {
		err = tx.QueryRow(ctx, `UPDATE public."role" SET role_name=$2,role_description=$3,updated_at=now() WHERE role_id=$1 AND is_deleted=FALSE AND role_name <> 'admin' AND (($2 = 'user') = (role_name = 'user')) RETURNING role_id`, roleID, name, description).Scan(&roleID)
	}
	if err != nil {
		return 0, err
	}
	if _, err = tx.Exec(ctx, `DELETE FROM public.rbac_role_permissions WHERE role_id=$1`, roleID); err != nil {
		return 0, err
	}
	for _, item := range items {
		var permissionID int64
		if err = tx.QueryRow(ctx, `SELECT permission_id FROM public.rbac_permissions WHERE feature=$1 AND action=$2`, item.Feature, item.Action).Scan(&permissionID); err != nil {
			return 0, err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO public.rbac_role_permissions(role_id,permission_id,scope) VALUES($1,$2,$3)`, roleID, permissionID, item.Scope); err != nil {
			return 0, err
		}
		for _, target := range item.TargetRoleIDs {
			if err = tx.QueryRow(ctx, `INSERT INTO public.rbac_scope_roles(role_id,permission_id,target_role_id) SELECT $1,$2,role_id FROM public."role" WHERE role_id=$3 AND NOT is_deleted RETURNING target_role_id`, roleID, permissionID, target).Scan(&target); err != nil {
				return 0, err
			}
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return 0, err
	}
	return roleID, nil
}

// DeleteRole melakukan soft delete agar histori dan foreign key tetap utuh.
func (r *RBACRepository) DeleteRole(ctx context.Context, roleID int16) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	actor, err := lockRoleManagement(ctx, tx, "delete")
	if err != nil {
		return err
	}
	if err := checkManagedRole(ctx, tx, actor, roleID, false); err != nil {
		return err
	}
	var lockedID int16
	// Cek pemakaian dalam perintah terpisah sesudah lock untuk membaca assignment yang baru selesai.
	if err := tx.QueryRow(ctx, `SELECT role_id FROM public."role"
		WHERE role_id=$1 AND role_name NOT IN ('admin','user') AND NOT is_deleted FOR UPDATE`, roleID).Scan(&lockedID); err != nil {
		return err
	}
	var deletedID int16
	if err := tx.QueryRow(ctx, `UPDATE public."role" r SET is_deleted=TRUE,updated_at=now()
		WHERE r.role_id=$1 AND NOT EXISTS (SELECT 1 FROM public."user" u WHERE u.role_id=r.role_id AND NOT u.is_deleted)
		RETURNING role_id`, lockedID).Scan(&deletedID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// AssignRole mengunci role tujuan agar assignment dan penonaktifan berjalan berurutan.
func (r *RBACRepository) AssignRole(ctx context.Context, userID int64, roleID int16) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	actor, err := lockRoleManagement(ctx, tx, "assign")
	if err != nil {
		return err
	}
	if userID == models.RequestAccessScope(ctx).ActorID {
		return business.ErrPermissionDenied
	}
	// Pengelola delegasi tetap memakai batas role biasa. Admin boleh memilih Administrator.
	if !actor.admin {
		if err := checkManagedRole(ctx, tx, actor, roleID, true); err != nil {
			return err
		}
	}
	if !actor.admin {
		// Penetapan role yang sudah ada memakai batas delegasi yang sama dengan pembuatan role.
		if err := verifyRoleDelegation(ctx, tx, roleID); err != nil {
			return err
		}
	}
	var currentRole int16
	if err := tx.QueryRow(ctx, `SELECT role_id FROM public."user" WHERE user_id=$1 AND NOT is_deleted FOR UPDATE`, userID).Scan(&currentRole); err != nil {
		return err
	}
	if err := checkManagedRole(ctx, tx, actor, currentRole, true); err != nil {
		return err
	}
	var target int16
	if err := tx.QueryRow(ctx, `SELECT role_id FROM public."role" WHERE role_id=$1 AND NOT is_deleted AND (role_name <> 'admin' OR $2) FOR UPDATE`, roleID, actor.admin).Scan(&target); err != nil {
		return err
	}
	var updated int64
	if err := tx.QueryRow(ctx, `UPDATE public."user" u SET role_id=$2,updated_at=now()
		WHERE u.user_id=$1 AND NOT u.is_deleted AND u.role_id<>(SELECT role_id FROM public."role" WHERE role_name='admin')
		RETURNING user_id`, userID, target).Scan(&updated); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func verifyRoleDelegation(ctx context.Context, tx pgx.Tx, roleID int16) error {
	permissions, err := listUserPermissions(ctx, tx, models.RequestAccessScope(ctx).ActorID)
	if err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `
  SELECT p.feature, p.action, rp.scope,
         COALESCE(array_agg(sr.target_role_id) FILTER (WHERE sr.target_role_id IS NOT NULL), ARRAY[]::smallint[])
  FROM public.rbac_role_permissions rp
  JOIN public.rbac_permissions p USING(permission_id)
  LEFT JOIN public.rbac_scope_roles sr USING(role_id, permission_id)
  WHERE rp.role_id = $1
  GROUP BY p.feature, p.action, rp.scope
 `, roleID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var target models.RolePermissionInput
		if err := rows.Scan(&target.Feature, &target.Action, &target.Scope, &target.TargetRoleIDs); err != nil {
			return err
		}
		if !business.CanDelegatePermission(permissions, target) {
			return business.ErrPermissionDenied
		}
	}
	return rows.Err()
}

type roleManager struct {
	roleID int16
	admin  bool
}

// lockRoleManagement menyelaraskan perubahan izin dan penetapan role, lalu mengecek ulang izin pelaku.
func lockRoleManagement(ctx context.Context, tx pgx.Tx, action string) (roleManager, error) {
	var actor roleManager
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(481711,1)`); err != nil {
		return actor, err
	}
	err := tx.QueryRow(ctx, `SELECT r.role_id, r.role_name='admin'
		FROM public."user" u JOIN public."role" r USING(role_id)
		JOIN public.rbac_role_permissions rp USING(role_id)
		JOIN public.rbac_permissions p USING(permission_id)
		WHERE u.user_id=$1 AND u.is_active AND NOT u.is_deleted AND NOT r.is_deleted
		  AND p.feature='roles' AND p.action=$2`, models.RequestAccessScope(ctx).ActorID, action).Scan(&actor.roleID, &actor.admin)
	if err == pgx.ErrNoRows {
		return actor, business.ErrPermissionDenied
	}
	return actor, err
}

// checkManagedRole menjaga role admin, role sendiri, dan role pengelola lain dari perubahan oleh delegasi.
func checkManagedRole(ctx context.Context, tx pgx.Tx, actor roleManager, roleID int16, assignment bool) error {
	var name string
	var delegated bool
	err := tx.QueryRow(ctx, `SELECT r.role_name, EXISTS (
		SELECT 1 FROM public.rbac_role_permissions rp JOIN public.rbac_permissions p USING(permission_id)
		WHERE rp.role_id=r.role_id AND p.feature='roles'
	) FROM public."role" r WHERE r.role_id=$1 AND NOT r.is_deleted`, roleID).Scan(&name, &delegated)
	if err != nil {
		return err
	}
	if name == "admin" || (!actor.admin && (roleID == actor.roleID || delegated || (name == "user" && !assignment))) {
		return business.ErrPermissionDenied
	}
	return nil
}

// ListAssignableUsers tidak membuka akses ke email dan profil lewat panel role.
func (r *RBACRepository) ListAssignableUsers(ctx context.Context) ([]models.RoleAssignee, error) {
	rows, err := r.db.Query(ctx, `SELECT u.user_id,u.username,r.role_name FROM public."user" u
		JOIN public."role" r USING(role_id)
		WHERE NOT u.is_deleted AND NOT r.is_deleted AND r.role_name<>'admin' AND u.user_id<>$1
		  AND (EXISTS (SELECT 1 FROM public."user" actor JOIN public."role" ar USING(role_id)
		      WHERE actor.user_id=$1 AND ar.role_name='admin')
		    OR NOT EXISTS (SELECT 1 FROM public.rbac_role_permissions rp JOIN public.rbac_permissions p USING(permission_id)
		      WHERE rp.role_id=r.role_id AND p.feature='roles'))
		ORDER BY u.username`, models.RequestAccessScope(ctx).ActorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := []models.RoleAssignee{}
	for rows.Next() {
		var user models.RoleAssignee
		if err := rows.Scan(&user.UserID, &user.Username, &user.RoleName); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}
