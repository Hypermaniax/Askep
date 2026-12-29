package pengumuman

import (
	"time"

	"github.com/google/uuid"
)

type CreateRequest struct {
	Judul string `json:"judul" binding:"required,min=1,max=160"`
	Isi   string `json:"isi" binding:"required,min=1,max=10000"`
}

type UpdateRequest struct {
	Judul *string `json:"judul" binding:"omitempty,min=1,max=160"`
	Isi   *string `json:"isi" binding:"omitempty,min=1,max=10000"`
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

type Response struct {
	ID          uuid.UUID  `json:"id"`
	AsramaID    uuid.UUID  `json:"asrama_id"`
	AsramaNama  string     `json:"asrama_nama"`
	Judul       string     `json:"judul"`
	Isi         string     `json:"isi"`
	IsPublished bool       `json:"is_published"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedBy   uuid.UUID  `json:"created_by"`
	PembuatNama string     `json:"pembuat_nama"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type ListMeta struct {
	Page    int   `json:"page"`
	PerPage int   `json:"per_page"`
	Total   int64 `json:"total"`
}

type ListResponse struct {
	Items []Response `json:"items"`
	Meta  ListMeta   `json:"meta"`
}

type DeleteResponse struct {
	ID      uuid.UUID `json:"id"`
	Deleted bool      `json:"deleted"`
}

func toResponse(item *Pengumuman) Response {
	response := Response{
		ID: item.ID, AsramaID: item.AsramaID, Judul: item.Judul, Isi: item.Isi,
		IsPublished: item.IsPublished, PublishedAt: item.PublishedAt,
		CreatedBy: item.CreatedBy, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
	if item.Asrama != nil {
		response.AsramaNama = item.Asrama.Nama
	}
	if item.Pembuat != nil {
		response.PembuatNama = item.Pembuat.Nama
	}
	return response
}
