package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"example.com/starter/backend/internal/exams"
	"github.com/jackc/pgx/v5"
)

type ExamHandler struct{ Service exams.Service }

// Handle mengikat semua aksi ujian ke pengguna sesi KevInside.
// @Summary Ujian Soal untuk peserta dan admin
// @Tags Ujian Soal
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param action path string true "Aksi" Enums(home,start,run,save,submit,question,exam,assign,grade,import,image)
// @Param body body object true "Data aksi. Kirim objek kosong untuk home dan string base64 PNG untuk image."
// @Success 200 {object} object
// @Failure 400,401,403,404,500 {object} ErrorResponse
// @Router /api/exams/{action} [post]
func (h ExamHandler) Handle(w http.ResponseWriter, r *http.Request) {
	p, ok := requireUserPrincipal(w, r)
	if !ok {
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	actor := exams.Actor{ID: p.UserID, Name: p.Username, Admin: p.Role.RoleName == "admin"}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1000000))
	if err != nil || !json.Valid(body) {
		examError(w, exams.ErrInvalid)
		return
	}
	result, err := h.Service.Execute(ctx, actor, r.PathValue("action"), body)
	if err != nil {
		examError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func examError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		writeJSON(w, 404, ErrorResponse{Error: "Ujian tidak ditemukan"})
	case errors.Is(err, exams.ErrDenied):
		writeJSON(w, 403, ErrorResponse{Error: err.Error()})
	case errors.Is(err, exams.ErrInvalid), errors.Is(err, exams.ErrExhausted), errors.Is(err, exams.ErrEmpty):
		writeJSON(w, 400, ErrorResponse{Error: err.Error()})
	default:
		writeJSON(w, 500, ErrorResponse{Error: "Ujian belum dapat diproses"})
	}
}

// Image menyajikan diagram privat untuk admin atau peserta pemilik percobaan.
// @Summary Diagram soal
// @Tags Ujian Soal
// @Security BearerAuth
// @Produce png
// @Param digest path string true "ID diagram"
// @Success 200 {file} file
// @Failure 401,403,404,500 {object} ErrorResponse
// @Router /api/exams/images/{digest} [get]
func (h ExamHandler) Image(w http.ResponseWriter, r *http.Request) {
	p, ok := requireUserPrincipal(w, r)
	if !ok {
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	actor := exams.Actor{ID: p.UserID, Admin: p.Role.RoleName == "admin"}
	data, err := h.Service.Image(ctx, actor, r.PathValue("digest"))
	if err != nil {
		examError(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, "diagram.png", time.Time{}, bytes.NewReader(data))
}
