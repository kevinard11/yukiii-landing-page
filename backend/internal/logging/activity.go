package logging

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// requestMessage Menyusun kalimat log aktivitas berisi IP, user, aksi, method, path, status, dan durasi.
func requestMessage(actor, sourceIP string, request *http.Request, status int, durationMS int64, panicOccurred bool) string {
	if actor == "" {
		actor = "user"
	} else if !strings.HasPrefix(actor, "user ") {
		actor = safeActor(actor)
	}
	path := safeRequestPath(request.URL.EscapedPath())
	verb := strings.ToUpper(request.Method)
	action := describeActivity(verb, path)

	result := "berhasil"
	if status >= http.StatusInternalServerError || panicOccurred {
		result = "gagal di server"
	} else if status >= http.StatusBadRequest {
		result = "gagal"
	} else if status >= http.StatusMultipleChoices {
		result = "dialihkan"
	}
	if panicOccurred {
		result = "terhenti karena panic"
	}

	return fmt.Sprintf("%s %s %s melalui %s %s; request %s dengan HTTP %d dalam %d ms.",
		sourceIP, actor, action, verb, strconv.Quote(path), result, status, durationMS)
}

// describeActivity Menerjemahkan method dan path menjadi deskripsi aktivitas yang mudah dibaca.
func describeActivity(method, path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	first := ""
	if len(parts) > 0 {
		first = parts[0]
	}

	switch {
	case path == "/api/dashboard/calendar" && method == http.MethodGet:
		return "melihat agenda kalender di Dashboard"
	case path == "/trash/calendar" && method == http.MethodGet:
		return "melihat acara kalender di Trash"
	case len(parts) == 4 && parts[0] == "trash" && parts[1] == "calendar" && parts[3] == "restore" && method == http.MethodPost:
		return "memulihkan acara kalender dari Trash"
	case path == "/api/calendar" && method == http.MethodGet:
		return "melihat agenda kalender"
	case path == "/api/calendar/events" && method == http.MethodPost:
		return "membuat acara kalender"
	case len(parts) >= 4 && parts[0] == "api" && parts[1] == "calendar" && parts[2] == "events":
		if len(parts) == 4 && method == http.MethodPut {
			return "memperbarui acara kalender"
		}
		if len(parts) == 4 && method == http.MethodDelete {
			return "menghapus acara kalender"
		}
		if len(parts) > 4 && parts[4] == "attachments" {
			switch method {
			case http.MethodPost:
				return "mengunggah lampiran acara"
			case http.MethodDelete:
				return "menghapus lampiran acara"
			case http.MethodGet:
				return "mengakses lampiran acara"
			}
		}
		return "mengakses kalender"
	case path == "/login/totp" && method == http.MethodPost:
		return "memverifikasi kode TOTP"
	case method == http.MethodPatch && (path == "/api/profile/totp" || strings.HasPrefix(path, "/api/rbac/users/") && strings.HasSuffix(path, "/totp")):
		return "mengubah kebijakan TOTP akun"
	case path == "/login" && method == http.MethodPost:
		return "melakukan login"
	case path == "/logout" && method == http.MethodPost:
		return "keluar dari sesi"
	case path == "/sessions" && method == http.MethodGet:
		return "melihat daftar sesi"
	case path == "/sessions" && method == http.MethodDelete:
		return "mencabut semua sesi sendiri"
	case method == http.MethodDelete && (path == "/sessions/{session_id}" || strings.HasPrefix(path, "/api/admin/users/") && strings.HasSuffix(path, "/sessions")):
		return "mencabut sesi"
	case path == "/signup" && method == http.MethodPost:
		return "mendaftar akun"
	case path == "/reset-password" && method == http.MethodPost:
		return "meminta reset password"
	case path == "/reset-password" && method == http.MethodPatch:
		return "mengonfirmasi reset password"
	case path == "/password/change" && method == http.MethodPatch:
		return "mengganti password"
	case path == "/api/health" && method == http.MethodGet:
		return "memeriksa kesehatan API"
	case strings.HasPrefix(path, "/swagger"):
		return "mengakses dokumentasi API"
	case first == "todos" && len(parts) == 1 && method == http.MethodPost:
		return "membuat task To-Do"
	case first == "todos" && len(parts) == 1 && method == http.MethodGet:
		return "mengambil daftar task To-Do"
	case first == "todos" && len(parts) == 2 && method == http.MethodPatch:
		return "memperbarui task To-Do"
	case first == "todos" && len(parts) == 2 && method == http.MethodDelete:
		return "menghapus task To-Do"
	case first == "todos" && len(parts) == 2 && method == http.MethodGet:
		return "mengambil detail task To-Do"
	case first == "albums" && len(parts) == 1 && method == http.MethodPost:
		return "membuat album"
	case first == "albums" && len(parts) == 1 && method == http.MethodGet:
		return "mengambil daftar album"
	case first == "albums" && len(parts) == 2 && method == http.MethodPatch:
		return "memperbarui album"
	case first == "albums" && len(parts) == 2 && method == http.MethodDelete:
		return "menghapus album"
	case first == "albums" && len(parts) == 2 && method == http.MethodGet:
		return "mengambil detail album"
	case first == "albums" && len(parts) == 3 && parts[2] == "photos" && method == http.MethodPost:
		return "mengunggah foto ke album"
	case first == "albums" && len(parts) == 4 && parts[2] == "photos" && method == http.MethodDelete:
		return "menghapus foto dari album"
	case first == "albums" && len(parts) == 4 && parts[2] == "photos" && method == http.MethodGet:
		return "mengambil foto dari album"
	case first == "pages" && len(parts) == 1 && method == http.MethodPost:
		return "membuat halaman"
	case first == "pages" && len(parts) == 1 && method == http.MethodGet:
		return "mengambil daftar halaman"
	case first == "pages" && len(parts) == 2 && method == http.MethodGet:
		return "mengambil detail halaman"
	case first == "pages" && len(parts) == 2 && method == http.MethodPatch:
		return "memperbarui halaman"
	case first == "pages" && len(parts) == 2 && method == http.MethodDelete:
		return "menghapus halaman"
	case first == "pages" && len(parts) == 3 && parts[2] == "images" && method == http.MethodPost:
		return "mengunggah gambar ke halaman"
	case first == "pages" && len(parts) == 4 && parts[2] == "images" && method == http.MethodGet:
		return "mengakses gambar halaman"
	case first == "pages" && len(parts) == 4 && parts[2] == "images" && method == http.MethodDelete:
		return "menghapus gambar dari halaman"
	case first == "user" && len(parts) == 1 && method == http.MethodPost:
		return "membuat akun pengguna"
	case first == "user" && len(parts) == 1 && method == http.MethodGet:
		return "mengambil daftar pengguna"
	case first == "user" && len(parts) == 2 && method == http.MethodPatch:
		return "memperbarui akun pengguna"
	case first == "user" && len(parts) == 2 && method == http.MethodGet:
		return "mengambil detail pengguna"
	case first == "admin" && len(parts) >= 3 && parts[1] == "login-security" && parts[2] == "config" && method == http.MethodGet:
		return "melihat konfigurasi keamanan login"
	case first == "admin" && len(parts) >= 3 && parts[1] == "login-security" && parts[2] == "config" && method == http.MethodPatch:
		return "mengubah konfigurasi keamanan login"
	case first == "admin" && len(parts) == 3 && parts[1] == "login-security" && parts[2] == "locked-users":
		return "melihat daftar akun terkunci"
	case first == "admin" && len(parts) == 5 && parts[1] == "login-security" && parts[2] == "users" && parts[4] == "unlock" && method == http.MethodPost:
		return "membuka kunci akun pengguna"
	case path == "/notifications" && method == http.MethodGet:
		return "mengambil daftar notifikasi"
	case first == "notifications" && len(parts) == 3 && parts[2] == "read" && method == http.MethodPatch:
		return "menandai notifikasi sudah dibaca"
	default:
		return "mengakses layanan"
	}
}

// safeActor Membersihkan username atau identifier agar aman dicetak sebagai aktor log.
func safeActor(username string) string {
	var builder strings.Builder
	for _, character := range username {
		if character < 0x20 || character == 0x7f {
			continue
		}
		builder.WriteRune(character)
		if builder.Len() >= 80 {
			break
		}
	}
	if builder.Len() == 0 {
		return "pengguna terautentikasi"
	}
	return builder.String()
}

// syslogSeverity Memilih tingkat severity syslog berdasarkan status HTTP atau panic.
func syslogSeverity(status int, panicOccurred bool) int {
	if panicOccurred || status >= http.StatusInternalServerError {
		return 3 // error
	}
	if status >= http.StatusBadRequest {
		return 4 // warning
	}
	if status >= http.StatusMultipleChoices {
		return 5 // notice
	}
	return 6 // informational
}
