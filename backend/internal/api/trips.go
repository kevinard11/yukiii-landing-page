package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"example.com/starter/backend/internal/trips"
	"github.com/jackc/pgx/v5"
)

type TripHandler struct{ Store trips.Store }

// @Summary Daftar itinerary pribadi
// @Tags Itinerary
// @Security BearerAuth
// @Param offset query int false "Lewati sejumlah itinerary"
// @Success 200 {array} trips.Trip
// @Router /api/trips [get]
func (h TripHandler) List(w http.ResponseWriter, r *http.Request) { h.run(w, r) }

// @Summary Buka agenda itinerary
// @Tags Itinerary
// @Security BearerAuth
// @Param trip_id path int true "ID"
// @Success 200 {object} trips.Trip
// @Router /api/trips/{trip_id} [get]
func (h TripHandler) Read(w http.ResponseWriter, r *http.Request) { h.run(w, r) }

// @Summary Buat itinerary
// @Tags Itinerary
// @Security BearerAuth
// @Param trip body trips.Trip true "Itinerary dan agenda"
// @Success 201 {object} trips.Trip
// @Router /api/trips [post]
func (h TripHandler) Create(w http.ResponseWriter, r *http.Request) { h.run(w, r) }

// @Summary Simpan itinerary dan agenda
// @Tags Itinerary
// @Security BearerAuth
// @Param trip_id path int true "ID"
// @Param trip body trips.Trip true "Itinerary dengan revisi terbaru"
// @Success 200 {object} trips.Trip
// @Failure 409 {object} ErrorResponse
// @Router /api/trips/{trip_id} [put]
func (h TripHandler) Update(w http.ResponseWriter, r *http.Request) { h.run(w, r) }

// @Summary Hapus itinerary
// @Tags Itinerary
// @Security BearerAuth
// @Param trip_id path int true "ID"
// @Param revision query int true "Revisi terakhir"
// @Success 204
// @Router /api/trips/{trip_id} [delete]
func (h TripHandler) Delete(w http.ResponseWriter, r *http.Request) { h.run(w, r) }

func (h TripHandler) run(w http.ResponseWriter, r *http.Request) {
	p, ok := requireUserPrincipal(w, r)
	if !ok {
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	invalid := func() {
		writeJSON(w, 400, ErrorResponse{Error: "Periksa nama, tanggal kegiatan dan biaya itinerary."})
	}
	var id int64
	var err error
	if path := r.PathValue("trip_id"); path != "" {
		id, err = strconv.ParseInt(path, 10, 64)
		if err != nil || id < 1 {
			invalid()
			return
		}
	}
	var trip trips.Trip
	var result any = &trip
	status := 200
	switch r.Method {
	case http.MethodGet:
		if id == 0 {
			var offset int64
			if raw := r.URL.Query().Get("offset"); raw != "" {
				offset, err = strconv.ParseInt(raw, 10, 64)
				if err != nil || offset < 0 {
					invalid()
					return
				}
			}
			result, err = h.Store.List(ctx, p.UserID, offset)
		} else {
			trip, err = h.Store.Read(ctx, p.UserID, id)
		}
	case http.MethodPost, http.MethodPut:
		r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
		if !decodeJSONBody(w, r, &trip) {
			return
		}
		if !trip.Plan.Valid() || trip.ID != id {
			invalid()
			return
		}
		if r.Method == http.MethodPost {
			status = 201
			err = h.Store.Create(ctx, p.UserID, &trip)
		} else {
			err = h.Store.Update(ctx, p.UserID, &trip)
		}
	case http.MethodDelete:
		rev, e := strconv.ParseInt(r.URL.Query().Get("revision"), 10, 64)
		if e != nil || rev < 1 {
			invalid()
			return
		}
		err = h.Store.Delete(ctx, p.UserID, id, rev)
		if err == nil {
			w.WriteHeader(204)
			return
		}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		if r.Method == http.MethodGet {
			writeJSON(w, 404, ErrorResponse{Error: "Itinerary tidak ditemukan."})
		} else {
			writeJSON(w, 409, ErrorResponse{Error: "Itinerary telah berubah atau dihapus. Buka ulang dari daftar."})
		}
		return
	}
	if err != nil {
		writeJSON(w, 500, ErrorResponse{Error: "Itinerary belum dapat diproses."})
		return
	}
	writeJSON(w, status, result)
}

// @Summary Agenda itinerary pribadi berdasarkan tanggal lokal, termasuk hari sebelumnya untuk lintas tengah malam
// @Tags Itinerary
// @Security BearerAuth
// @Param from query string true "Tanggal mulai YYYY-MM-DD"
// @Param until query string true "Tanggal akhir eksklusif YYYY-MM-DD"
// @Success 200 {array} trips.Entry
// @Router /api/trips/agenda [get]
func (h TripHandler) Agenda(w http.ResponseWriter, r *http.Request) {
	p, ok := requireUserPrincipal(w, r)
	if !ok {
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	from, e1 := time.Parse(time.DateOnly, r.URL.Query().Get("from"))
	until, e2 := time.Parse(time.DateOnly, r.URL.Query().Get("until"))
	if e1 != nil || e2 != nil || !until.After(from) || until.Sub(from) > 42*24*time.Hour {
		writeJSON(w, 400, ErrorResponse{Error: "Rentang kalender tidak valid."})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	rows, err := h.Store.Agenda(ctx, p.UserID, from.AddDate(0, 0, -1).Format(time.DateOnly), until.Format(time.DateOnly))
	if err != nil {
		writeJSON(w, 500, ErrorResponse{Error: "Agenda itinerary gagal dimuat."})
		return
	}
	writeJSON(w, 200, rows)
}
