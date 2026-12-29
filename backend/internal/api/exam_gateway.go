package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"time"

	"example.com/starter/backend/internal/exams"
	"github.com/jackc/pgx/v5"
)

const participantsSQL = `SELECT user_id AS id,username AS name FROM public."user" u
JOIN public."role" r USING(role_id) WHERE u.is_active AND NOT u.is_deleted
AND NOT r.is_deleted AND r.role_name!='admin'`

type examParticipant struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Participants hanya mengirim ID dan nama akun aktif ke admin.
// @Summary Daftar peserta Ujian Soal untuk admin
// @Tags Ujian Soal
// @Security BearerAuth
// @Success 200 {array} examParticipant
// @Router /api/exams/participants [get]
func (h ExamHandler) Participants(w http.ResponseWriter, r *http.Request) {
	p, ok := requireUserPrincipal(w, r)
	if !ok {
		return
	}
	if p.Role.RoleName != "admin" {
		writeJSON(w, 403, ErrorResponse{Error: "Khusus admin"})
		return
	}
	rows, err := h.Service.DB.Query(r.Context(), participantsSQL+" ORDER BY username")
	if err != nil {
		examError(w, err)
		return
	}
	users, err := pgx.CollectRows(rows, pgx.RowToStructByPos[examParticipant])
	if err != nil {
		examError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	writeJSON(w, 200, users)
}

// Assignment divalidasi dan diserialisasi ulang agar parser Go dan Python melihat ID yang sama.
func (h ExamHandler) assignment(r *http.Request, body []byte) ([]byte, error) {
	var d struct {
		User int64 `json:"user"`
		Exam int64 `json:"exam"`
		On   *bool `json:"on"`
	}
	if err := json.Unmarshal(body, &d); err != nil {
		return nil, err
	}
	if d.On == nil || d.Exam < 1 {
		return nil, pgx.ErrNoRows
	}
	var participant examParticipant
	if err := h.Service.DB.QueryRow(r.Context(), participantsSQL+" AND user_id=$1", d.User).Scan(&participant.ID, &participant.Name); err != nil {
		return nil, err
	}
	return json.Marshal(d)
}

// Gateway hanya meneruskan identitas sesi tervalidasi. Cookie, CSRF dan header dari klien tidak diteruskan.
func (h ExamHandler) Gateway(origin string) http.HandlerFunc {
	target, parseErr := url.Parse(origin)
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := requireUserPrincipal(w, r)
		if !ok {
			return
		}
		unavailable := func() { writeJSON(w, 503, ErrorResponse{Error: "Layanan Ujian Soal belum tersedia. Coba lagi."}) }
		if parseErr != nil || target.Host == "" || (target.Scheme != "http" && target.Scheme != "https") {
			unavailable()
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		admin := p.Role.RoleName == "admin"
		if r.Method == http.MethodPost {
			switch r.PathValue("action") {
			case "home", "start", "save", "submit", "run":
			case "grade", "import", "image", "assign", "exam", "question":
				if !admin {
					writeJSON(w, 403, ErrorResponse{Error: "Khusus admin"})
					return
				}
			default:
				http.NotFound(w, r)
				return
			}
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1000000))
			if err != nil {
				writeJSON(w, 413, ErrorResponse{Error: "Data terlalu besar"})
				return
			}
			if r.PathValue("action") == "image" {
				if _, err = exams.DecodeDiagram(body); err != nil {
					examError(w, err)
					return
				}
			}
			if r.PathValue("action") == "assign" {
				body, err = h.assignment(r, body)
				if err != nil {
					writeJSON(w, 400, ErrorResponse{Error: "Periksa akun peserta"})
					return
				}
			}
			r.Body = io.NopCloser(bytes.NewReader(body))
			r.ContentLength = int64(len(body))
		}
		var token string
		if err := h.Service.DB.QueryRow(ctx, "SELECT token FROM exam_bridge WHERE ready").Scan(&token); err != nil || len(token) != 64 {
			unavailable()
			return
		}
		proxy := httputil.ReverseProxy{
			Rewrite: func(req *httputil.ProxyRequest) {
				req.SetURL(target)
				req.Out.URL.Path = strings.TrimPrefix(r.URL.Path, "/api/exams")
				req.Out.URL.RawPath = ""
				req.Out.URL.RawQuery = ""
				req.Out.Header = make(http.Header)
				req.Out.Header.Set("X-Exam-Token", token)
				req.Out.Header.Set("X-Exam-Id", strconv.FormatInt(p.UserID, 10))
				req.Out.Header.Set("X-Exam-Name", base64.StdEncoding.EncodeToString([]byte(p.Username)))
				req.Out.Header.Set("X-Exam-Admin", strconv.FormatBool(admin))
				if r.Method == http.MethodPost {
					req.Out.Header.Set("Content-Type", "application/json")
				}
			},
			ModifyResponse: func(res *http.Response) error {
				res.Header.Del("Set-Cookie")
				res.Header.Set("Cache-Control", "private, no-store")
				res.Header.Set("X-Content-Type-Options", "nosniff")
				res.Header.Set("X-Frame-Options", "SAMEORIGIN")
				return nil
			},
			ErrorHandler: func(http.ResponseWriter, *http.Request, error) { unavailable() },
		}
		proxy.ServeHTTP(w, r.WithContext(ctx))
	}
}
