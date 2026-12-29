package struktur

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
	Jabatan string         `json:"jabatan" binding:"required,max=100"`
	Nama    string         `json:"nama" binding:"required,max=120"`
	Periode OptionalString `json:"periode"`
	Kontak  OptionalString `json:"kontak"`
	Urutan  int            `json:"urutan" binding:"min=0"`
}

type UpdateRequest struct {
	Jabatan *string        `json:"jabatan" binding:"omitempty,max=100"`
	Nama    *string        `json:"nama" binding:"omitempty,max=120"`
	Periode OptionalString `json:"periode"`
	Kontak  OptionalString `json:"kontak"`
	Urutan  *int           `json:"urutan" binding:"omitempty,min=0"`
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

type Response struct {
	ID         uuid.UUID `json:"id"`
	AsramaID   uuid.UUID `json:"asrama_id"`
	AsramaNama string    `json:"asrama_nama"`
	Jabatan    string    `json:"jabatan"`
	Nama       string    `json:"nama"`
	Periode    *string   `json:"periode"`
	Kontak     *string   `json:"kontak"`
	Urutan     int       `json:"urutan"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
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

func toResponse(item *StrukturOrganisasi) Response {
	response := Response{
		ID: item.ID, AsramaID: item.AsramaID, Jabatan: item.Jabatan, Nama: item.Nama,
		Periode: item.Periode, Kontak: item.Kontak, Urutan: item.Urutan,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
	if item.Asrama != nil {
		response.AsramaNama = item.Asrama.Nama
	}
	return response
}
