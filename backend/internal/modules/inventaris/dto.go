package inventaris

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type OptionalUUID struct {
	Set   bool
	Value *uuid.UUID
}

func (o *OptionalUUID) UnmarshalJSON(data []byte) error {
	o.Set = true
	if string(data) == "null" {
		o.Value = nil
		return nil
	}
	var id uuid.UUID
	if err := json.Unmarshal(data, &id); err != nil {
		return err
	}
	o.Value = &id
	return nil
}

type CreateRequest struct {
	KamarID  *uuid.UUID `json:"kamar_id"`
	Nama     string     `json:"nama" binding:"required,min=1,max=120"`
	Kategori string     `json:"kategori" binding:"required,min=1,max=80"`
	Jumlah   int        `json:"jumlah" binding:"required,gt=0"`
	Kondisi  string     `json:"kondisi" binding:"required,oneof=baik rusak_ringan rusak_berat"`
	Catatan  string     `json:"catatan" binding:"max=2000"`
}

type UpdateRequest struct {
	KamarID  OptionalUUID `json:"kamar_id"`
	Nama     *string      `json:"nama" binding:"omitempty,min=1,max=120"`
	Kategori *string      `json:"kategori" binding:"omitempty,min=1,max=80"`
	Jumlah   *int         `json:"jumlah" binding:"omitempty,gt=0"`
	Kondisi  *string      `json:"kondisi" binding:"omitempty,oneof=baik rusak_ringan rusak_berat"`
	Catatan  *string      `json:"catatan" binding:"omitempty,max=2000"`
}

type Filter struct {
	KamarID  *uuid.UUID
	Lokasi   string
	Kategori string
	Kondisi  string
	Q        string
	Sort     string
	Page     int
	PerPage  int
}

type Response struct {
	ID         uuid.UUID  `json:"id"`
	AsramaID   uuid.UUID  `json:"asrama_id"`
	AsramaNama string     `json:"asrama_nama"`
	KamarID    *uuid.UUID `json:"kamar_id"`
	KamarKode  string     `json:"kamar_kode"`
	Nama       string     `json:"nama"`
	Kategori   string     `json:"kategori"`
	Jumlah     int        `json:"jumlah"`
	Kondisi    string     `json:"kondisi"`
	Catatan    string     `json:"catatan"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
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

type KamarOption struct {
	ID         uuid.UUID `json:"id"`
	AsramaID   uuid.UUID `json:"asrama_id"`
	AsramaNama string    `json:"asrama_nama"`
	Kode       string    `json:"kode"`
	Kapasitas  int       `json:"kapasitas"`
}

type KamarOptionResponse struct {
	Items []KamarOption `json:"items"`
}

type DeleteResponse struct {
	ID      uuid.UUID `json:"id"`
	Deleted bool      `json:"deleted"`
}

func toResponse(item *Inventaris) Response {
	response := Response{
		ID: item.ID, AsramaID: item.AsramaID, KamarID: item.KamarID,
		Nama: item.Nama, Kategori: item.Kategori, Jumlah: item.Jumlah,
		Kondisi: item.Kondisi, Catatan: item.Catatan,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
	if item.Asrama != nil {
		response.AsramaNama = item.Asrama.Nama
	}
	if item.Kamar != nil {
		response.KamarKode = item.Kamar.Kode
	}
	return response
}
