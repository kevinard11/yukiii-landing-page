package api

import (
	"bytes"
	"context"
	"errors"
	"example.com/starter/backend/internal/documents"
	"github.com/jackc/pgx/v5"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type DocumentHandler struct {
	Store               documents.Store
	AllowTemplateUpload bool
}

func labelOK(s string) bool {
	return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= 120 && !strings.ContainsRune(s, 0)
}

func (h DocumentHandler) serve(w http.ResponseWriter, r *http.Request) {
	p, ok := requireUserPrincipal(w, r)
	if !ok {
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	uid := p.UserID
	fail := func(code int, msg string) { writeJSON(w, code, ErrorResponse{Error: msg}) }
	var id int64
	var err error
	var result any
	status := 200
	file := strings.HasSuffix(r.Pattern, "/file")
	if raw := r.PathValue("document_id"); raw != "" {
		id, err = strconv.ParseInt(raw, 10, 64)
		if err != nil || id < 0 || id == 0 && !file {
			fail(400, "ID dokumen tidak valid.")
			return
		}
	}
	if strings.Contains(r.Pattern, "/api/documents/templates") {
		switch r.Method {
		case "GET":
			if file {
				var data []byte
				data, err = h.Store.File(ctx, uid, id)
				if err == nil {
					w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
					w.Header().Set("Content-Disposition", "attachment; filename=template.docx")
					w.Header().Set("X-Content-Type-Options", "nosniff")
					http.ServeContent(w, r, "template.docx", time.Time{}, bytes.NewReader(data))
					return
				}
			} else {
				result, err = h.Store.Templates(ctx, uid)
			}
		case "POST":
			// Tolak sebelum membaca berkas atau membuat file sementara multipart.
			if !h.AllowTemplateUpload {
				fail(http.StatusForbidden, "Unggah template dinonaktifkan.")
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, documents.MaxSize+16384)
			if r.ParseMultipartForm(documents.MaxSize+16384) != nil {
				fail(400, "Gunakan DOCX hingga 5 MiB.")
				return
			}
			defer r.MultipartForm.RemoveAll()
			t := documents.Template{Kind: strings.TrimSpace(r.PostFormValue("kind"))}
			f, header, e := r.FormFile("file")
			if e != nil {
				fail(400, "Pilih template.")
				return
			}
			defer f.Close()
			b, e := io.ReadAll(f)
			if e != nil || !labelOK(t.Kind) || !strings.HasSuffix(strings.ToLower(header.Filename), ".docx") || !documents.Valid(b) {
				fail(400, "Gunakan DOCX valid hingga 5 MiB tanpa makro, objek tertanam atau field aktif.")
				return
			}
			err = h.Store.Add(ctx, uid, &t, b)
			result = t
			status = 201
		case "DELETE":
			err = h.Store.Remove(ctx, uid, id)
			status = 204
		}
	} else {
		switch r.Method {
		case "GET":
			if id == 0 {
				result, err = h.Store.List(ctx, uid)
			} else {
				result, err = h.Store.Read(ctx, uid, id)
			}
		case "POST", "PUT":
			var d documents.Draft
			if !decodeJSONBody(w, r, &d) {
				return
			}
			if d.ID != id || !labelOK(d.Title) || len(d.State) == 0 || d.State[0] != '{' || d.TemplateID < 0 {
				fail(400, "Periksa nama acara dan isi draft.")
				return
			}
			err = h.Store.Save(ctx, uid, &d)
			result = d
			if id == 0 {
				status = 201
			}
		case "DELETE":
			rev, _ := strconv.ParseInt(r.URL.Query().Get("revision"), 10, 64)
			err = h.Store.Delete(ctx, uid, id, rev)
			status = 204
		}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		if r.Method == "PUT" || r.Method == "DELETE" {
			fail(409, "Versi sudah berubah atau tidak tersedia. Buka ulang draft.")
			return
		}
		fail(404, "Dokumen atau template tidak tersedia.")
		return
	}
	if err != nil {
		fail(500, "Dokumen belum dapat diproses.")
		return
	}
	if status == 204 {
		w.WriteHeader(status)
		return
	}
	writeJSON(w, status, result)
}

// @Summary Daftar template pribadi
// @Tags Draft Dokumen
// @Security BearerAuth
// @Success 200 {array} documents.Template
// @Router /api/documents/templates [get]
func (h DocumentHandler) Templates(w http.ResponseWriter, r *http.Request) { h.serve(w, r) }

// @Summary Unggah template DOCX pribadi (dinonaktifkan)
// @Failure 403 {object} ErrorResponse "Unggah template dinonaktifkan"
// @Tags Draft Dokumen
// @Security BearerAuth
// @Accept multipart/form-data
// @Param kind formData string true "Jenis draft"
// @Param file formData file true "DOCX maksimal 5 MiB"
// @Success 201 {object} documents.Template
// @Router /api/documents/templates [post]
func (h DocumentHandler) Upload(w http.ResponseWriter, r *http.Request) { h.serve(w, r) }

// @Summary Ambil DOCX sumber, ID 0 untuk undangan bawaan
// @Tags Draft Dokumen
// @Security BearerAuth
// @Param document_id path int true "ID"
// @Success 200 {file} binary
// @Router /api/documents/templates/{document_id}/file [get]
func (h DocumentHandler) File(w http.ResponseWriter, r *http.Request) { h.serve(w, r) }

// @Summary Arsipkan template
// @Tags Draft Dokumen
// @Security BearerAuth
// @Param document_id path int true "ID"
// @Success 204
// @Router /api/documents/templates/{document_id} [delete]
func (h DocumentHandler) Archive(w http.ResponseWriter, r *http.Request) { h.serve(w, r) }

// @Summary Daftar draft pribadi
// @Tags Draft Dokumen
// @Security BearerAuth
// @Success 200 {array} documents.Draft
// @Router /api/documents/drafts [get]
func (h DocumentHandler) Drafts(w http.ResponseWriter, r *http.Request) { h.serve(w, r) }

// @Summary Buat draft pribadi
// @Tags Draft Dokumen
// @Security BearerAuth
// @Param draft body documents.Draft true "Isi draft"
// @Success 201 {object} documents.Draft
// @Router /api/documents/drafts [post]
func (h DocumentHandler) Create(w http.ResponseWriter, r *http.Request) { h.serve(w, r) }

// @Summary Buka draft pribadi
// @Tags Draft Dokumen
// @Security BearerAuth
// @Param document_id path int true "ID"
// @Success 200 {object} documents.Draft
// @Router /api/documents/drafts/{document_id} [get]
func (h DocumentHandler) Read(w http.ResponseWriter, r *http.Request) { h.serve(w, r) }

// @Summary Simpan revisi draft
// @Tags Draft Dokumen
// @Security BearerAuth
// @Param document_id path int true "ID"
// @Param draft body documents.Draft true "Isi draft"
// @Success 200 {object} documents.Draft
// @Router /api/documents/drafts/{document_id} [put]
func (h DocumentHandler) Update(w http.ResponseWriter, r *http.Request) { h.serve(w, r) }

// @Summary Hapus draft pribadi
// @Tags Draft Dokumen
// @Security BearerAuth
// @Param document_id path int true "ID"
// @Param revision query int true "Revisi"
// @Success 204
// @Router /api/documents/drafts/{document_id} [delete]
func (h DocumentHandler) Delete(w http.ResponseWriter, r *http.Request) { h.serve(w, r) }
