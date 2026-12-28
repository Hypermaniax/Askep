package kamar

import (
	"time"

	"github.com/google/uuid"
)

type CreateKamarRequest struct {
	Kode       string `json:"kode" binding:"required,min=1,max=40"`
	Kapasitas  int    `json:"kapasitas" binding:"required,min=1,max=100"`
	Keterangan string `json:"keterangan" binding:"max=1000"`
	IsActive   *bool  `json:"is_active"`
}

type UpdateKamarRequest struct {
	Kode       *string `json:"kode" binding:"omitempty,min=1,max=40"`
	Kapasitas  *int    `json:"kapasitas" binding:"omitempty,min=1,max=100"`
	Keterangan *string `json:"keterangan" binding:"omitempty,max=1000"`
	IsActive   *bool   `json:"is_active"`
}

type KamarFilter struct {
	Aktif   *bool
	Q       string
	Page    int
	PerPage int
}

type KamarResponse struct {
	ID             uuid.UUID `json:"id"`
	AsramaID       uuid.UUID `json:"asrama_id"`
	Kode           string    `json:"kode"`
	Kapasitas      int       `json:"kapasitas"`
	Keterangan     string    `json:"keterangan"`
	IsActive       bool      `json:"is_active"`
	JumlahPenghuni int64     `json:"jumlah_penghuni"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ListMeta struct {
	Page    int   `json:"page"`
	PerPage int   `json:"per_page"`
	Total   int64 `json:"total"`
}

type ListResponse struct {
	Items []KamarResponse `json:"items"`
	Meta  ListMeta        `json:"meta"`
}
