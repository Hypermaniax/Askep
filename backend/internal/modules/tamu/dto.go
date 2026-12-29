package tamu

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

type OptionalString struct {
	Set   bool
	Value *string
}

func (o *OptionalString) UnmarshalJSON(data []byte) error {
	o.Set = true
	if string(data) == "null" {
		o.Value = nil
		return nil
	}
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	o.Value = &value
	return nil
}

type CreateRequest struct {
	Nama        string     `json:"nama" binding:"required,min=1,max=120"`
	NoHP        string     `json:"no_hp" binding:"required,min=1,max=30"`
	Asal        string     `json:"asal" binding:"required,min=1,max=120"`
	Tujuan      string     `json:"tujuan" binding:"required,min=1,max=2000"`
	WargaID     *uuid.UUID `json:"warga_id"`
	WaktuMasuk  *string    `json:"waktu_masuk"`
	WaktuKeluar *string    `json:"waktu_keluar"`
	Catatan     string     `json:"catatan" binding:"max=2000"`
}

type UpdateRequest struct {
	Nama        *string        `json:"nama" binding:"omitempty,min=1,max=120"`
	NoHP        *string        `json:"no_hp" binding:"omitempty,min=1,max=30"`
	Asal        *string        `json:"asal" binding:"omitempty,min=1,max=120"`
	Tujuan      *string        `json:"tujuan" binding:"omitempty,min=1,max=2000"`
	WargaID     OptionalUUID   `json:"warga_id"`
	WaktuMasuk  OptionalString `json:"waktu_masuk"`
	WaktuKeluar OptionalString `json:"waktu_keluar"`
	Catatan     *string        `json:"catatan" binding:"omitempty,max=2000"`
}

type Filter struct {
	TanggalDari   string
	TanggalSampai string
	Q             string
	Page          int
	PerPage       int
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

type Response struct {
	ID           uuid.UUID  `json:"id"`
	AsramaID     uuid.UUID  `json:"asrama_id"`
	AsramaNama   string     `json:"asrama_nama"`
	Nama         string     `json:"nama"`
	NoHP         string     `json:"no_hp"`
	Asal         string     `json:"asal"`
	Tujuan       string     `json:"tujuan"`
	WargaID      *uuid.UUID `json:"warga_id"`
	WargaNama    string     `json:"warga_nama"`
	WaktuMasuk   time.Time  `json:"waktu_masuk"`
	WaktuKeluar  *time.Time `json:"waktu_keluar"`
	Catatan      string     `json:"catatan"`
	DicatatOleh  uuid.UUID  `json:"dicatat_oleh"`
	PencatatNama string     `json:"pencatat_nama"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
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

type WargaOption struct {
	UserID     uuid.UUID `json:"user_id"`
	Nama       string    `json:"nama"`
	Email      string    `json:"email"`
	KamarKode  string    `json:"kamar_kode"`
	AsramaID   uuid.UUID `json:"asrama_id"`
	AsramaNama string    `json:"asrama_nama"`
}

type WargaOptionResponse struct {
	Items []WargaOption `json:"items"`
}

func toResponse(item *Tamu) Response {
	response := Response{
		ID: item.ID, AsramaID: item.AsramaID, Nama: item.Nama, NoHP: item.NoHP,
		Asal: item.Asal, Tujuan: item.Tujuan, WargaID: item.WargaID,
		WaktuMasuk: item.WaktuMasuk, WaktuKeluar: item.WaktuKeluar,
		Catatan: item.Catatan, DicatatOleh: item.DicatatOleh,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
	if item.Asrama != nil {
		response.AsramaNama = item.Asrama.Nama
	}
	if item.Warga != nil {
		response.WargaNama = item.Warga.Nama
	}
	if item.Pencatat != nil {
		response.PencatatNama = item.Pencatat.Nama
	}
	return response
}
