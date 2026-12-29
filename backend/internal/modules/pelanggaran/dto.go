package pelanggaran

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
)

type OptionalString struct {
	Set     bool
	Value   *string
	Invalid bool
}

func (o *OptionalString) UnmarshalJSON(data []byte) error {
	o.Set = true
	if strings.TrimSpace(string(data)) == "null" {
		return nil
	}
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		o.Invalid = true
		return nil
	}
	o.Value = &raw
	return nil
}

type CreateRequest struct {
	UserID    string  `json:"user_id" binding:"required"`
	Jenis     string  `json:"jenis" binding:"required,max=120"`
	Tanggal   string  `json:"tanggal" binding:"required"`
	Deskripsi string  `json:"deskripsi" binding:"required,max=5000"`
	Sanksi    *string `json:"sanksi" binding:"omitempty,max=5000"`
}

type UpdateRequest struct {
	UserID    *string        `json:"user_id"`
	Jenis     *string        `json:"jenis" binding:"omitempty,max=120"`
	Tanggal   *string        `json:"tanggal"`
	Deskripsi *string        `json:"deskripsi" binding:"omitempty,max=5000"`
	Sanksi    OptionalString `json:"sanksi"`
}

type Filter struct {
	UserID        *uuid.UUID
	Jenis         string
	Q             string
	TanggalDari   string
	TanggalSampai string
	Page          int
	PerPage       int
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

type Response struct {
	ID              uuid.UUID `json:"id"`
	AsramaID        uuid.UUID `json:"asrama_id"`
	AsramaNama      string    `json:"asrama_nama"`
	UserID          uuid.UUID `json:"user_id"`
	WargaNama       string    `json:"warga_nama"`
	Jenis           string    `json:"jenis"`
	Tanggal         string    `json:"tanggal"`
	Deskripsi       string    `json:"deskripsi"`
	Sanksi          *string   `json:"sanksi"`
	DicatatOleh     uuid.UUID `json:"dicatat_oleh"`
	DicatatOlehNama string    `json:"dicatat_oleh_nama"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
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

func toResponse(item *Pelanggaran) Response {
	response := Response{
		ID: item.ID, AsramaID: item.AsramaID, UserID: item.UserID,
		Jenis: item.Jenis, Tanggal: item.Tanggal.Format("2006-01-02"),
		Deskripsi: item.Deskripsi, Sanksi: item.Sanksi,
		DicatatOleh: item.DicatatOleh,
		CreatedAt:   item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
	if item.Asrama != nil {
		response.AsramaNama = item.Asrama.Nama
	}
	if item.User != nil {
		response.WargaNama = item.User.Nama
	}
	if item.Pencatat != nil {
		response.DicatatOlehNama = item.Pencatat.Nama
	}
	return response
}
