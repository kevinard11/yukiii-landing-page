package repository

import (
	"context"
	"fmt"

	"example.com/starter/backend/internal/models"
)

// ownerPredicate membatasi hasil dan hitungan sebelum pagination; role pemilik dibaca saat query.
func ownerPredicate(ctx context.Context, column string, actorParameter, scopeParameter int) (string, []any) {
	scope := models.RequestAccessScope(ctx)
	switch scope.Scope {
	case "all":
		return fmt.Sprintf("($%d::bigint > 0)", actorParameter), nil
	case "role":
		return fmt.Sprintf("($%d::bigint > 0 AND %s IN (SELECT u.user_id FROM public.\"user\" u JOIN public.\"role\" r USING(role_id) WHERE NOT u.is_deleted AND NOT r.is_deleted AND u.role_id=ANY($%d::smallint[])))", actorParameter, column, scopeParameter), []any{scope.TargetRoleIDs}
	default:
		return fmt.Sprintf("%s=$%d", column, actorParameter), nil
	}
}

// ResourceOwner membaca pemilik resource dari tabel yang dipilih server, bukan dari input klien.
func (r *PermissionRepository) ResourceOwner(ctx context.Context, feature string, id int64, deleted bool) (int64, int16, error) {
	var table, column string
	switch feature {
	case "todos":
		table, column = "todos", "todo_id"
	case "pages":
		table, column = "pages", "page_id"
	case "albums":
		table, column = "albums", "album_id"
	case "calendar":
		table, column = "calendar_events", "event_id"
	case "snippets":
		table, column = "snippets", "snippet_id"
	default:
		return 0, 0, fmt.Errorf("fitur tanpa pemilik: %s", feature)
	}
	var owner int64
	var role int16
	query := fmt.Sprintf(`SELECT x.user_id, COALESCE(r.role_id,0) FROM public.%s x LEFT JOIN public."user" u ON u.user_id=x.user_id AND NOT u.is_deleted LEFT JOIN public."role" r ON r.role_id=u.role_id AND NOT r.is_deleted WHERE x.%s=$1 AND x.is_deleted=$2`, table, column)
	err := r.db.QueryRow(ctx, query, id, deleted).Scan(&owner, &role)
	return owner, role, err
}

// pageParameters menjaga nomor parameter pagination setelah filter izin opsional.
func pageParameters(filterCount int) string {
	return fmt.Sprintf("$%d OFFSET $%d", filterCount+1, filterCount+2)
}

// relatedOwnerPredicate menerapkan izin baca fitur yang menjadi tujuan tautan.
func relatedOwnerPredicate(ctx context.Context, feature, column string, actorParam, scopeParam int) (string, []any) {
	scope := models.RequestAccessScope(ctx)
	if scope.Feature == "" {
		return ownerPredicate(ctx, column, actorParam, scopeParam)
	}
	for _, permission := range scope.Permissions {
		if permission.Feature == feature && permission.Action == "read" {
			scope.Permission = permission
			return ownerPredicate(models.WithAccessScope(ctx, scope), column, actorParam, scopeParam)
		}
	}
	return fmt.Sprintf("($%d::bigint IS NULL AND FALSE)", actorParam), nil
}
