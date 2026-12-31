package api

import (
	"context"

	"errors"
	"example.com/starter/backend/internal/resolutions"
	"github.com/jackc/pgx/v5"
	"net/http"
	"strconv"
	"time"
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
	r.Body = http.MaxBytesReader(w, r.Body, 65536)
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
