package berita

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	maxJudulLength     = 180
	maxRingkasanLength = 300
	maxKategoriLength  = 60
	maxIsiLength       = 50000
	maxSlugLength      = 200
	maxSlugBaseLength  = 180
)

type CreateRequest struct {
	Judul     string  `json:"judul" binding:"required,min=1,max=180"`
	Ringkasan *string `json:"ringkasan" binding:"omitempty,max=300"`
	Isi       string  `json:"isi" binding:"required,min=1,max=50000"`
	Kategori  *string `json:"kategori" binding:"omitempty,max=60"`
}

type UpdateRequest struct {
	Judul     *string      `json:"judul" binding:"omitempty,min=1,max=180"`
	Slug      *string      `json:"slug"`
	Ringkasan OptionalText `json:"ringkasan"`
	Isi       *string      `json:"isi" binding:"omitempty,min=1,max=50000"`
	Kategori  OptionalText `json:"kategori"`
}

type OptionalText struct {
	Set   bool
	Value *string
}

func (o *OptionalText) UnmarshalJSON(data []byte) error {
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

type Filter struct {
	Kategori    string
	Q           string
	IsPublished *bool
	Status      string
	Page        int
	PerPage     int
}

type PublicFilter struct {
	Kategori string
	AsramaID *uuid.UUID
	Page     int
	PerPage  int
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

type ListMeta struct {
	Page    int   `json:"page"`
	PerPage int   `json:"per_page"`
	Total   int64 `json:"total"`
}

type Response struct {
	ID          uuid.UUID  `json:"id"`
	AsramaID    uuid.UUID  `json:"asrama_id"`
	AsramaNama  string     `json:"asrama_nama"`
	AsramaJenis string     `json:"asrama_jenis"`
	Judul       string     `json:"judul"`
	Slug        string     `json:"slug"`
	Ringkasan   *string    `json:"ringkasan"`
	Isi         string     `json:"isi"`
	Kategori    *string    `json:"kategori"`
	CoverURL    *string    `json:"cover_url"`
	IsPublished bool       `json:"is_published"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedBy   uuid.UUID  `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type ListResponse struct {
	Items []Response `json:"items"`
	Meta  ListMeta   `json:"meta"`
}

type PublicResponse struct {
	ID          uuid.UUID  `json:"id"`
	Judul       string     `json:"judul"`
	Slug        string     `json:"slug"`
	Ringkasan   *string    `json:"ringkasan"`
	Isi         string     `json:"isi"`
	Kategori    *string    `json:"kategori"`
	AsramaNama  string     `json:"asrama_nama"`
	AsramaJenis string     `json:"asrama_jenis"`
	PublishedAt *time.Time `json:"published_at"`
	CoverURL    *string    `json:"cover_url"`
}

type PublicListResponse struct {
	Items []PublicResponse `json:"items"`
	Meta  ListMeta         `json:"meta"`
}

type PublicAsramaOption struct {
	ID    uuid.UUID `json:"id"`
	Nama  string    `json:"nama"`
	Jenis string    `json:"jenis"`
}

type PublicFilterOptions struct {
	Kategori []string             `json:"kategori"`
	Asrama   []PublicAsramaOption `json:"asrama"`
}

type DeleteResponse struct {
	ID      uuid.UUID `json:"id"`
	Deleted bool      `json:"deleted"`
}

func coverURL(item *Berita, public bool) *string {
	if item.CoverPath == nil {
		return nil
	}
	if public {
		url := "/api/v1/public/berita/" + item.Slug + "/cover"
		return &url
	}
	url := "/api/v1/berita/" + item.ID.String() + "/cover"
	return &url
}

func toResponse(item *Berita) Response {
	response := Response{
		ID: item.ID, AsramaID: item.AsramaID, Judul: item.Judul, Slug: item.Slug,
		Ringkasan: item.Ringkasan, Isi: item.Isi, Kategori: item.Kategori,
		CoverURL: coverURL(item, false), IsPublished: item.IsPublished,
		PublishedAt: item.PublishedAt, CreatedBy: item.CreatedBy,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
	if item.Asrama != nil {
		response.AsramaNama = item.Asrama.Nama
		response.AsramaJenis = item.Asrama.Jenis
	}
	return response
}

func toPublicResponse(item *Berita) PublicResponse {
	response := PublicResponse{
		ID: item.ID, Judul: item.Judul, Slug: item.Slug, Ringkasan: item.Ringkasan,
		Isi: item.Isi, Kategori: item.Kategori,
		PublishedAt: item.PublishedAt, CoverURL: coverURL(item, true),
	}
	if item.Asrama != nil {
		response.AsramaNama = item.Asrama.Nama
		response.AsramaJenis = item.Asrama.Jenis
	}
	return response
}
