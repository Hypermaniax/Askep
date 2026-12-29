package pengaduan

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
)

type OptionalUUID struct {
	Set     bool
	Value   *uuid.UUID
	Invalid bool
}

func (o *OptionalUUID) UnmarshalJSON(data []byte) error {
	o.Set = true
	if strings.TrimSpace(string(data)) == "null" {
		return nil
	}
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		o.Invalid = true
		return nil
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		o.Invalid = true
		return nil
	}
	o.Value = &id
	return nil
}

type CreateRequest struct {
	KamarID   *string `json:"kamar_id"`
	Judul     string  `json:"judul" binding:"required,max=160"`
	Kategori  string  `json:"kategori" binding:"required,max=60"`
	Deskripsi string  `json:"deskripsi" binding:"required,max=5000"`
}

type UpdateRequest struct {
	KamarID   OptionalUUID `json:"kamar_id"`
	Judul     *string      `json:"judul" binding:"omitempty,max=160"`
	Kategori  *string      `json:"kategori" binding:"omitempty,max=60"`
	Deskripsi *string      `json:"deskripsi" binding:"omitempty,max=5000"`
	Status    *string      `json:"status" binding:"omitempty,oneof=baru diproses selesai ditolak"`
	Tanggapan *string      `json:"tanggapan" binding:"omitempty,max=5000"`
}

type UpdateStatusRequest struct {
	Status    string  `json:"status" binding:"required,oneof=baru diproses selesai ditolak"`
	Tanggapan *string `json:"tanggapan" binding:"omitempty,max=5000"`
}

type UpdateTanggapanRequest struct {
	Tanggapan *string `json:"tanggapan" binding:"omitempty,max=5000"`
}

type Filter struct {
	Status        string
	Kategori      string
	KamarID       *uuid.UUID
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
	ID                 uuid.UUID  `json:"id"`
	AsramaID           uuid.UUID  `json:"asrama_id"`
	AsramaNama         string     `json:"asrama_nama"`
	KamarID            *uuid.UUID `json:"kamar_id"`
	KamarKode          string     `json:"kamar_kode"`
	Judul              string     `json:"judul"`
	Kategori           string     `json:"kategori"`
	Deskripsi          string     `json:"deskripsi"`
	Status             string     `json:"status"`
	Tanggapan          *string    `json:"tanggapan"`
	FotoURL            *string    `json:"foto_url"`
	DilaporkanOleh     uuid.UUID  `json:"dilaporkan_oleh"`
	DilaporkanOlehNama string     `json:"dilaporkan_oleh_nama"`
	DitanganiOleh      *uuid.UUID `json:"ditangani_oleh"`
	DitanganiOlehNama  string     `json:"ditangani_oleh_nama"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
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

func fotoURL(id uuid.UUID, hasFoto bool) *string {
	if !hasFoto {
		return nil
	}
	url := "/api/v1/pengaduan/" + id.String() + "/foto"
	return &url
}

func toResponse(item *Pengaduan) Response {
	response := Response{
		ID: item.ID, AsramaID: item.AsramaID, KamarID: item.KamarID,
		Judul: item.Judul, Kategori: item.Kategori, Deskripsi: item.Deskripsi,
		Status: item.Status, Tanggapan: item.Tanggapan,
		FotoURL:        fotoURL(item.ID, item.FotoPath != nil),
		DilaporkanOleh: item.DilaporkanOleh, DitanganiOleh: item.DitanganiOleh,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
	if item.Asrama != nil {
		response.AsramaNama = item.Asrama.Nama
	}
	if item.Kamar != nil {
		response.KamarKode = item.Kamar.Kode
	}
	if item.Pelapor != nil {
		response.DilaporkanOlehNama = item.Pelapor.Nama
	}
	if item.Penangan != nil {
		response.DitanganiOlehNama = item.Penangan.Nama
	}
	return response
}
