package models

import "time"

// ServiceHealth menyimpan hasil pemeriksaan satu dependency aplikasi.
type ServiceHealth struct {
	Service   string    `json:"service" example:"minio"`
	Status    string    `json:"status" example:"ok"`
	Message   string    `json:"message" example:"Service berjalan"`
	CheckedAt time.Time `json:"checked_at" example:"2026-11-29T12:00:00Z"`
}
