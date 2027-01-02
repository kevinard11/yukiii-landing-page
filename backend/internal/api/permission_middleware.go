package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"strings"
)

// resourceOwnerReader menemukan pemilik objek untuk pemeriksaan akses detail dan aksi tulis.
type resourceOwnerReader interface {
	ResourceOwner(context.Context, string, int64, bool) (int64, int16, error)
}

// RequireFeaturePermission mengambil kebijakan ketika request masuk, setelah autentikasi.
func RequireFeaturePermission(permissions permissionLister, owners resourceOwnerReader, pattern string, next http.HandlerFunc) http.HandlerFunc {
	method, path, _ := strings.Cut(pattern, " ")
	feature, action := featurePermission(method, path)
	if feature == "" {
		return next
	}
	return func(w http.ResponseWriter, r *http.Request) {
		principal, ok := AuthenticatedPrincipal(r.Context())
		if !ok {
			writeUnauthorized(w)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		items, err := permissions.List(ctx, principal.UserID)
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, ErrorResponse{Error: "Izin tidak dapat diperiksa"})
			return
		}
		// Widget dan pencarian pribadi hanya boleh mengambil sumber yang bisa dibaca pelaku.
		scope := models.AccessScope{ActorID: principal.UserID, OwnerID: principal.UserID, Permissions: items}
		if feature == "search" || feature == "dashboard" {
			for _, source := range []string{"todos", "pages", "documents", "calendar", "trips", "resolutions", "snippets"} {
				if business.Allowed(items, source, "read", principal.UserID, principal.UserID, principal.Role.RoleID) {
					scope.WorkspaceRead = append(scope.WorkspaceRead, source)
				}
			}
			if feature == "search" {
				if len(scope.WorkspaceRead) == 0 {
					writeJSON(w, 403, ErrorResponse{Error: "Akses pencarian tidak diizinkan"})
					return
				}
				next(w, r.WithContext(models.WithAccessScope(r.Context(), scope)))
				return
			}
		}
		for _, item := range items {
			if item.Feature != feature || item.Action != action {
				continue
			}
			if feature == "system" && path == "/admin/login-security/config" && action == "edit" && item.Scope != "all" {
				break
			}
			scope.Permission = item
			// Operasi pada objek memakai pemilik dari database supaya ID yang ditebak tidak membuka akses.
			for _, resource := range []struct{ param, feature string }{
				{"todo_id", "todos"}, {"page_id", "pages"}, {"album_id", "albums"}, {"snippet_id", "snippets"}, {"event_id", "calendar"},
			} {
				value := r.PathValue(resource.param)
				if value == "" || strings.HasSuffix(path, "/favorite") || (feature == "snippets" && action == "read") {
					continue
				}
				id, parseErr := strconv.ParseInt(value, 10, 64)
				if parseErr != nil || id <= 0 {
					writeJSON(w, 400, ErrorResponse{Error: "ID tidak valid"})
					return
				}
				owner, role, lookupErr := owners.ResourceOwner(ctx, resource.feature, id, feature == "trash")
				if lookupErr != nil && !errors.Is(lookupErr, pgx.ErrNoRows) {
					writeJSON(w, 503, ErrorResponse{Error: "Pemilik data tidak dapat diperiksa"})
					return
				}
				if errors.Is(lookupErr, pgx.ErrNoRows) || !business.Allowed(items, feature, action, principal.UserID, owner, role) {
					writeJSON(w, 404, ErrorResponse{Error: "Data tidak ditemukan"})
					return
				}
				scope.OwnerID = owner
				break
			}
			if strings.HasSuffix(path, "/favorite") {
				value := r.PathValue("page_id")
				if feature == "snippets" {
					value = r.PathValue("snippet_id")
				}
				id, idErr := strconv.ParseInt(value, 10, 64)
				if idErr != nil || id <= 0 {
					writeJSON(w, 400, ErrorResponse{Error: "ID tidak valid"})
					return
				}
				owner, role, err := owners.ResourceOwner(ctx, feature, id, false)
				// Repository snippet memeriksa visibilitas berbagi ketika favorit disimpan.
				sharedFavorite := feature == "snippets" && business.Allowed(items, "snippets", "read_shared", principal.UserID, principal.UserID, principal.Role.RoleID)
				if !sharedFavorite && (err != nil || !business.Allowed(items, feature, "read", principal.UserID, owner, role)) {
					writeJSON(w, 404, ErrorResponse{Error: "Data tidak ditemukan"})
					return
				}
			}
			next(w, r.WithContext(models.WithAccessScope(r.Context(), scope)))
			return
		}
		writeJSON(w, http.StatusForbidden, ErrorResponse{Error: "Akses tidak diizinkan"})
	}
}

// resourceOwnerID menjaga identitas audit sebagai pelaku, sambil meneruskan pemilik ke repository.
func resourceOwnerID(ctx context.Context, actorID int64) int64 {
	if owner := models.RequestAccessScope(ctx).OwnerID; owner > 0 {
		return owner
	}
	return actorID
}

// featurePermission memetakan route fitur ke aksi. Query repository tetap memeriksa pemilik data.
func featurePermission(method, path string) (string, string) {
	var feature string
	switch {
	case strings.HasPrefix(path, gameAccountPath+"/"):
		return "minesweeper", "read"
	case path == "/api/admin/users/{user_id}/sessions":
		return "sessions", "revoke"
	case path == "/api/rbac/users" || path == "/api/rbac/users/{user_id}/role":
		return "roles", "assign"
	case path == "/api/rbac/permissions" || path == "/api/rbac/roles" || path == "/api/rbac/roles/{role_id}":
		feature = "roles"
	case path == "/api/calendar" || strings.HasPrefix(path, "/api/calendar/"):
		if method == http.MethodPost && strings.HasSuffix(path, "/attachments") {
			return "calendar", "edit"
		}
		feature = "calendar"
	case strings.HasPrefix(path, "/api/documents/"):
		if strings.HasPrefix(path, "/api/documents/templates") && method != http.MethodGet {
			return "documents", "templates"
		}
		feature = "documents"
	case path == "/api/trips/agenda" || path == "/api/trips" || path == "/api/trips/{trip_id}":
		feature = "trips"
	case path == "/api/resolutions/{year}" || path == "/api/resolutions/links/{kind}":
		feature = "resolutions"
	case strings.HasPrefix(path, "/api/exams/"):
		return "exams", "read"
	case path == "/todos" || strings.HasPrefix(path, "/todos/"):
		feature = "todos"
	case path == "/pages" || strings.HasPrefix(path, "/pages/"):
		feature = "pages"
	case path == "/albums" || strings.HasPrefix(path, "/albums/"):
		feature = "albums"
	case path == "/snippets" || strings.HasPrefix(path, "/snippets/") || path == "/snippet-languages":
		feature = "snippets"
	case strings.HasPrefix(path, "/trash/"):
		if method == http.MethodPost && strings.HasSuffix(path, "/restore") {
			return "trash", "restore"
		}
		return "trash", "read"
	case path == "/search":
		return "search", "read"
	case path == "/audit-logs":
		return "audit_logs", "read"
	case path == "/api/health":
		return "healthcheck_backend", "read"
	case path == "/api/health/minesweeper":
		return "healthcheck_minesweeper", "read"
	case path == "/api/health/frontend":
		return "healthcheck_frontend", "read"
	case path == "/api/health/traefik":
		return "healthcheck_traefik", "read"
	case path == "/api/health/nginx":
		return "healthcheck_nginx", "read"
	case path == "/api/dashboard/calendar":
		return "dashboard_calendar", "read"
	case path == "/api/dashboard/summary":
		return "dashboard", "read"
	case path == "/api/health/minio":
		return "healthcheck_minio", "read"
	case path == "/api/health/wazuh":
		return "healthcheck_wazuh", "read"
	case strings.HasPrefix(path, "/admin/login-security/"):
		feature = "system"
	default:
		return "", ""
	}
	if feature == "system" && method != http.MethodGet {
		return feature, "edit"
	}
	if strings.HasSuffix(path, "/favorite") {
		return feature, "edit"
	}
	switch method {
	case http.MethodGet, http.MethodHead:
		return feature, "read"
	case http.MethodPost:
		return feature, "create"
	case http.MethodPatch, http.MethodPut:
		return feature, "edit"
	case http.MethodDelete:
		return feature, "delete"
	default:
		return feature, "invalid"
	}
}
