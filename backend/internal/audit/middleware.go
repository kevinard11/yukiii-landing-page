package audit

import (
	"context"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"example.com/starter/backend/internal/models"
)

// Recorder menetapkan operasi penyimpanan yang dipakai middleware audit.
type Recorder interface {
	Record(context.Context, models.AuditEvent) error
}

// Middleware menangkap metadata request setelah handler selesai tanpa membaca body atau credential.
func Middleware(recorder Recorder, clientIP func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if recorder == nil || !shouldRecord(r) {
				next.ServeHTTP(w, r)
				return
			}

			request := r.WithContext(withRequestIdentity(r.Context()))
			writer := &statusWriter{ResponseWriter: w}
			defer func() {
				panicValue := recover()
				status := writer.status
				if panicValue != nil {
					status = http.StatusInternalServerError
				} else if status == 0 {
					if request.Context().Err() != nil {
						status = 499
					} else {
						status = http.StatusOK
					}
				}
				event := buildEvent(request, status, clientIP)
				// Audit disimpan dengan context mandiri agar client disconnect tidak membatalkan pencatatan.
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				if err := recorder.Record(ctx, event); err != nil {
					log.Printf("Gagal menyimpan audit log untuk %s %s: %v", event.HTTPMethod, event.RequestPath, err)
				}
				cancel()
				if panicValue != nil {
					panic(panicValue)
				}
			}()

			next.ServeHTTP(writer, request)
		})
	}
}

// shouldRecord membuang healthcheck, preflight, dan aset dokumentasi yang bukan aktivitas data user.
func shouldRecord(r *http.Request) bool {
	if r.Method == http.MethodOptions {
		return false
	}
	switch r.URL.Path {
	case "/api/health", "/api/health/minio", "/api/health/wazuh", "/api/health/frontend", "/api/health/nginx", "/api/health/traefik", "/api/rbac/me", "/session":
		return false
	}
	return r.URL.Path != "/swagger" && !strings.HasPrefix(r.URL.Path, "/swagger/") && !strings.HasPrefix(r.URL.Path, "/swagger-")
}

// buildEvent menyusun record audit dari route, status akhir, identitas, dan IP sumber.
func buildEvent(r *http.Request, status int, clientIP func(*http.Request) string) models.AuditEvent {
	identity := identityFromContext(r.Context())
	var userID *int64
	username, identifier := "", ""
	if identity != nil {
		identity.mu.RLock()
		userID = identity.userID
		username = identity.username
		identifier = identity.identifier
		identity.mu.RUnlock()
	}
	if clientIP == nil {
		clientIP = func(*http.Request) string { return "unknown" }
	}
	path := cleanRequestPath(r.URL.EscapedPath())
	entityType, entityID := requestEntity(path)
	outcome := "success"
	if status >= http.StatusBadRequest {
		outcome = "failure"
	}
	return models.AuditEvent{
		OccurredAt:      time.Now().UTC(),
		ActorUserID:     userID,
		ActorUsername:   username,
		ActorIdentifier: identifier,
		Action:          requestAction(r.Method, path, status),
		HTTPMethod:      strings.ToUpper(r.Method),
		RequestPath:     path,
		EntityType:      entityType,
		EntityID:        entityID,
		SourceIP:        clientIP(r),
		ResponseStatus:  status,
		Outcome:         outcome,
	}
}

// cleanRequestPath menghapus data identifier dari path user dan karakter kontrol yang tidak aman.
func cleanRequestPath(path string) string {
	decoded, err := url.PathUnescape(path)
	if err == nil {
		path = decoded
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 2 && parts[0] == "user" {
		path = "/user/{identifier}"
	}
	if len(parts) == 2 && parts[0] == "sessions" {
		path = "/sessions/{session_id}"
	}
	path = strings.Map(func(character rune) rune {
		if character < 0x20 || character == 0x7f {
			return -1
		}
		return character
	}, path)
	if path == "" {
		return "/"
	}
	runes := []rune(path)
	if len(runes) > 512 {
		return string(runes[:512])
	}
	return path
}

// requestAction menerjemahkan method dan route menjadi aksi yang dapat difilter admin.
func requestAction(method, path string, status int) string {
	switch {
	case path == "/login/totp":
		return "verify_totp"
	case (path == "/api/profile/totp" && method == http.MethodPatch) || (strings.HasPrefix(path, "/api/rbac/users/") && strings.HasSuffix(path, "/totp")):
		return "update_totp_policy"
	case path == "/login":
		return "login"
	case path == "/logout":
		return "logout"
	case method == http.MethodDelete && path == "/sessions":
		return "revoke_all_sessions"
	case method == http.MethodDelete && (path == "/sessions/{session_id}" || strings.HasPrefix(path, "/api/admin/users/") && strings.HasSuffix(path, "/sessions")):
		return "revoke_session"
	case path == "/signup":
		return "signup"
	case path == "/password/change":
		return "change_password"
	case path == "/reset-password" && method == http.MethodPost:
		return "request_password_reset"
	case path == "/reset-password" && method == http.MethodPatch:
		return "reset_password"
	case strings.HasPrefix(path, "/trash/") && strings.HasSuffix(path, "/restore"):
		return "restore"
	case method == http.MethodGet:
		return "read"
	case method == http.MethodPost:
		return "create"
	case method == http.MethodPut || method == http.MethodPatch:
		return "update"
	case method == http.MethodDelete:
		return "delete"
	default:
		return "request_" + strconv.Itoa(status)
	}
}

// requestEntity mengambil tipe resource dan ID numerik yang tersedia pada path API.
func requestEntity(path string) (string, *int64) {
	if path == "/api/profile/totp" {
		return "user_totp", nil
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		return "", nil
	}
	if len(parts) == 5 && parts[0] == "api" && parts[1] == "admin" && parts[2] == "users" && parts[4] == "sessions" {
		if id, err := strconv.ParseInt(parts[3], 10, 64); err == nil && id > 0 {
			return "sessions", &id
		}
	}
	if len(parts) >= 3 && parts[0] == "api" && parts[1] == "documents" {
		entity := "document_" + parts[2]
		if len(parts) >= 4 {
			if id, err := strconv.ParseInt(parts[3], 10, 64); err == nil {
				return entity, &id
			}
		}
		return entity, nil
	}
	// API role memakai prefix /api/rbac. Simpan ID target dari route untuk penelusuran audit.
	if len(parts) >= 3 && parts[0] == "api" && parts[1] == "rbac" {
		switch parts[2] {
		case "roles":
			if len(parts) == 4 {
				if id, err := strconv.ParseInt(parts[3], 10, 64); err == nil && id > 0 {
					return "roles", &id
				}
			}
			return "roles", nil
		case "users":
			if len(parts) == 5 && parts[4] == "totp" {
				if id, err := strconv.ParseInt(parts[3], 10, 64); err == nil && id > 0 {
					return "user_totp", &id
				}
			}
			if len(parts) == 5 && parts[4] == "role" {
				if id, err := strconv.ParseInt(parts[3], 10, 64); err == nil && id > 0 {
					return "user_roles", &id
				}
			}
		}
	}
	// Catat ID acara untuk tindakan pada acara dan lampirannya tanpa menyimpan URL bertanda tangan.
	if len(parts) >= 2 && parts[0] == "api" && parts[1] == "calendar" {
		if len(parts) >= 4 {
			if id, err := strconv.ParseInt(parts[3], 10, 64); err == nil && id > 0 {
				return "calendar", &id
			}
		}
		return "calendar", nil
	}
	resourceIndex := 0
	if parts[0] == "trash" && len(parts) > 1 {
		resourceIndex = 1
	}
	resource := parts[resourceIndex]
	if resource == "audit-logs" {
		return "audit_logs", nil
	}
	if resource == "api" || resource == "login" || resource == "logout" || resource == "signup" || resource == "session" || resource == "password" || resource == "reset-password" {
		return "", nil
	}
	if len(parts) > resourceIndex+2 && (parts[resourceIndex+2] == "photos" || parts[resourceIndex+2] == "images") {
		resource = parts[resourceIndex+2]
		if len(parts) > resourceIndex+3 {
			if id, err := strconv.ParseInt(parts[resourceIndex+3], 10, 64); err == nil && id > 0 {
				return resource, &id
			}
		}
		return resource, nil
	}
	if len(parts) > resourceIndex+1 {
		if id, err := strconv.ParseInt(parts[resourceIndex+1], 10, 64); err == nil && id > 0 {
			return resource, &id
		}
	}
	return resource, nil
}

// statusWriter mengingat status HTTP tanpa mengubah response body yang diterima client.
type statusWriter struct {
	http.ResponseWriter
	status int
}

// WriteHeader menyimpan status pertama sesuai aturan ResponseWriter.
func (w *statusWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

// Write memastikan response yang menulis body tanpa WriteHeader tercatat sebagai HTTP 200.
func (w *statusWriter) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}

// Unwrap memungkinkan http.ResponseController mencapai writer asli untuk fitur HTTP lanjutan.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
