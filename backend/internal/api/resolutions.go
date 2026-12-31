package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"example.com/starter/backend/internal/business"
	"example.com/starter/backend/internal/models"
	"example.com/starter/backend/internal/resolutions"
	"github.com/jackc/pgx/v5"
)

type ResolutionHandler struct{ Store resolutions.Store }

// Read memuat resolusi pribadi.
// @Summary Baca resolusi tahunan dan kapsul waktu mulai 31 Desember WIB
// @Tags Resolusi
// @Security BearerAuth
// @Param year path int true "Tahun 2000–2100"
// @Success 200 {object} resolutions.Plan
// @Router /api/resolutions/{year} [get]
func (h ResolutionHandler) Read(w http.ResponseWriter, r *http.Request) { h.run(w, r, nil) }

// Save menyimpan versi baru.
// @Summary Simpan resolusi pribadi dengan revision terbaru. Kirim letter hanya saat menyegel surat.
// @Tags Resolusi
// @Security BearerAuth
// @Param year path int true "Tahun 2000–2100"
// @Param plan body resolutions.Plan true "Maksimal 40 target"
// @Success 200 {object} resolutions.Plan
// @Failure 400,401,403,409,500 {object} ErrorResponse
// @Router /api/resolutions/{year} [put]
func (h ResolutionHandler) Save(w http.ResponseWriter, r *http.Request) {
	var input resolutions.Plan
	r.Body = http.MaxBytesReader(w, r.Body, 262144)
	if !decodeJSONBody(w, r, &input) {
		return
	}
	if !input.Valid() {
		writeJSON(w, 400, ErrorResponse{Error: "Periksa target dan isi resolusi."})
		return
	}
	h.run(w, r, &input)
}
func (h ResolutionHandler) run(w http.ResponseWriter, r *http.Request, input *resolutions.Plan) {
	p, ok := requireUserPrincipal(w, r)
	if !ok {
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	year, err := strconv.Atoi(r.PathValue("year"))
	if err != nil || year < 2000 || year > 2100 {
		writeJSON(w, 400, ErrorResponse{Error: "Tahun tidak valid"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	plan, err := h.Store.Plan(ctx, p.UserID, year, input)
	if errors.Is(err, pgx.ErrNoRows) {
		if input != nil {
			writeJSON(w, 409, ErrorResponse{Error: "Data atau tanggal sudah berubah. Muat ulang terlebih dahulu."})
			return
		}
		plan.Goals = []resolutions.Goal{}
		plan.Open = !time.Now().Before(time.Date(year, 12, 31, 0, 0, 0, 0, time.FixedZone("WIB", 7*3600)))
	} else if err != nil {
		writeJSON(w, 500, ErrorResponse{Error: "Resolusi belum dapat diproses."})
		return
	}
	writeJSON(w, 200, plan)
}

// Links mengisi pemilih jadwal dan catatan pribadi.
// @Summary Daftar judul milik sendiri untuk misi Resolusi
// @Tags Resolusi
// @Security BearerAuth
// @Param kind path string true "Fitur" Enums(calendar,pages)
// @Param ids query string false "Maksimal 100 ID dipisah koma"
// @Param offset query int false "Posisi awal, 100 hasil per permintaan"
// @Success 200 {array} resolutions.Link
// @Failure 400,401,403,500 {object} ErrorResponse
// @Router /api/resolutions/links/{kind} [get]
func (h ResolutionHandler) Links(w http.ResponseWriter, r *http.Request) {
	p, ok := requireUserPrincipal(w, r)
	if !ok {
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	kind := r.PathValue("kind")
	scope := models.RequestAccessScope(r.Context())
	if (kind != "calendar" && kind != "pages") || !business.Allowed(scope.Permissions, kind, "read", p.UserID, p.UserID, p.Role.RoleID) {
		writeJSON(w, 403, ErrorResponse{Error: "Akses tidak diizinkan"})
		return
	}
	q := r.URL.Query()
	offset := 0
	var err error
	if q.Has("offset") {
		offset, err = strconv.Atoi(q.Get("offset"))
	}
	if err != nil || offset < 0 {
		writeJSON(w, 400, ErrorResponse{Error: "Offset tidak valid"})
		return
	}
	var ids []int64
	if q.Has("ids") {
		for _, part := range strings.Split(q.Get("ids"), ",") {
			id, err := strconv.ParseInt(part, 10, 64)
			if err != nil || id < 1 || len(ids) >= 100 {
				writeJSON(w, 400, ErrorResponse{Error: "Daftar ID tidak valid"})
				return
			}
			ids = append(ids, id)
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	links, err := h.Store.Links(ctx, p.UserID, kind, ids, offset)
	if err != nil {
		writeJSON(w, 500, ErrorResponse{Error: "Tautan belum dapat dimuat"})
		return
	}
	writeJSON(w, 200, links)
}
