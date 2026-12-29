package peminjaman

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

type OptionalInt struct {
	Set     bool
	Value   *int
	Invalid bool
}

func (o *OptionalInt) UnmarshalJSON(data []byte) error {
	o.Set = true
	if strings.TrimSpace(string(data)) == "null" {
		return nil
	}
	var value int
	if err := json.Unmarshal(data, &value); err != nil {
		o.Invalid = true
		return nil
	}
	o.Value = &value
	return nil
}

type CreateAreaRequest struct {
	Nama      string      `json:"nama" binding:"required,max=120"`
	Jenis     string      `json:"jenis" binding:"required,max=40"`
	Kapasitas OptionalInt `json:"kapasitas"`
	Catatan   string      `json:"catatan" binding:"max=5000"`
	IsActive  *bool       `json:"is_active"`
}

type UpdateAreaRequest struct {
	Nama      *string     `json:"nama" binding:"omitempty,max=120"`
	Jenis     *string     `json:"jenis" binding:"omitempty,max=40"`
	Kapasitas OptionalInt `json:"kapasitas"`
	Catatan   *string     `json:"catatan" binding:"omitempty,max=5000"`
	IsActive  *bool       `json:"is_active"`
}

type AreaFilter struct {
	Jenis    string
	IsActive *bool
	Page     int
	PerPage  int
}

type CreatePeminjamanRequest struct {
	AreaID       OptionalUUID `json:"area_id"`
	Tanggal      string       `json:"tanggal" binding:"required"`
	JamMulai     string       `json:"jam_mulai" binding:"required"`
	JamSelesai   string       `json:"jam_selesai" binding:"required"`
	PeminjamNama string       `json:"peminjam_nama" binding:"required,max=120"`
	WargaID      OptionalUUID `json:"warga_id"`
	Keperluan    string       `json:"keperluan" binding:"required,max=5000"`
	Status       *string      `json:"status" binding:"omitempty,oneof=dijadwalkan selesai dibatalkan"`
	Catatan      string       `json:"catatan" binding:"max=5000"`
	Confirm      bool         `json:"confirm"`
}

type UpdatePeminjamanRequest struct {
	AreaID       OptionalUUID `json:"area_id"`
	Tanggal      *string      `json:"tanggal"`
	JamMulai     *string      `json:"jam_mulai"`
	JamSelesai   *string      `json:"jam_selesai"`
	PeminjamNama *string      `json:"peminjam_nama" binding:"omitempty,max=120"`
	WargaID      OptionalUUID `json:"warga_id"`
	Keperluan    *string      `json:"keperluan" binding:"omitempty,max=5000"`
	Status       *string      `json:"status" binding:"omitempty,oneof=dijadwalkan selesai dibatalkan"`
	Catatan      *string      `json:"catatan" binding:"omitempty,max=5000"`
	Confirm      bool         `json:"confirm"`
}

type PeminjamanFilter struct {
	Tanggal       string
	TanggalDari   string
	TanggalSampai string
	AreaID        *uuid.UUID
	Status        string
	Q             string
	Page          int
	PerPage       int
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

type AreaResponse struct {
	ID         uuid.UUID `json:"id"`
	AsramaID   uuid.UUID `json:"asrama_id"`
	AsramaNama string    `json:"asrama_nama"`
	Nama       string    `json:"nama"`
	Jenis      string    `json:"jenis"`
	Kapasitas  *int      `json:"kapasitas"`
	Catatan    string    `json:"catatan"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type PeminjamanResponse struct {
	ID           uuid.UUID  `json:"id"`
	AsramaID     uuid.UUID  `json:"asrama_id"`
	AsramaNama   string     `json:"asrama_nama"`
	AreaID       uuid.UUID  `json:"area_id"`
	AreaNama     string     `json:"area_nama"`
	Tanggal      string     `json:"tanggal"`
	JamMulai     string     `json:"jam_mulai"`
	JamSelesai   string     `json:"jam_selesai"`
	PeminjamNama string     `json:"peminjam_nama"`
	WargaID      *uuid.UUID `json:"warga_id"`
	WargaNama    string     `json:"warga_nama"`
	Keperluan    string     `json:"keperluan"`
	Status       string     `json:"status"`
	Catatan      string     `json:"catatan"`
	CreatedBy    uuid.UUID  `json:"created_by"`
	PembuatNama  string     `json:"pembuat_nama"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type BentrokResponse struct {
	ID           uuid.UUID `json:"id"`
	AreaID       uuid.UUID `json:"area_id"`
	AreaNama     string    `json:"area_nama"`
	Tanggal      string    `json:"tanggal"`
	JamMulai     string    `json:"jam_mulai"`
	JamSelesai   string    `json:"jam_selesai"`
	PeminjamNama string    `json:"peminjam_nama"`
	Keperluan    string    `json:"keperluan"`
	Status       string    `json:"status"`
}

type PeminjamanMutationResponse struct {
	*PeminjamanResponse
	Bentrok         []BentrokResponse `json:"bentrok"`
	ButuhKonfirmasi bool              `json:"butuh_konfirmasi"`
}

type ListMeta struct {
	Page    int   `json:"page"`
	PerPage int   `json:"per_page"`
	Total   int64 `json:"total"`
}

type AreaListResponse struct {
	Items []AreaResponse `json:"items"`
	Meta  ListMeta       `json:"meta"`
}

type PeminjamanListResponse struct {
	Items []PeminjamanResponse `json:"items"`
	Meta  ListMeta             `json:"meta"`
}

func formatJam(value string) string {
	if len(value) >= 5 {
		return value[:5]
	}
	return value
}

func toAreaResponse(item *Area) AreaResponse {
	response := AreaResponse{
		ID: item.ID, AsramaID: item.AsramaID, Nama: item.Nama, Jenis: item.Jenis,
		Kapasitas: item.Kapasitas, Catatan: item.Catatan, IsActive: item.IsActive,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
	if item.Asrama != nil {
		response.AsramaNama = item.Asrama.Nama
	}
	return response
}

func toPeminjamanResponse(item *PeminjamanArea) PeminjamanResponse {
	response := PeminjamanResponse{
		ID: item.ID, AsramaID: item.AsramaID, AreaID: item.AreaID,
		Tanggal: item.Tanggal.Format("2006-01-02"), JamMulai: formatJam(item.JamMulai),
		JamSelesai: formatJam(item.JamSelesai), PeminjamNama: item.PeminjamNama,
		WargaID: item.WargaID, Keperluan: item.Keperluan, Status: item.Status,
		Catatan: item.Catatan, CreatedBy: item.CreatedBy,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
	if item.Asrama != nil {
		response.AsramaNama = item.Asrama.Nama
	}
	if item.Area != nil {
		response.AreaNama = item.Area.Nama
	}
	if item.Warga != nil {
		response.WargaNama = item.Warga.Nama
	}
	if item.Pembuat != nil {
		response.PembuatNama = item.Pembuat.Nama
	}
	return response
}

func toBentrokResponses(items []PeminjamanArea) []BentrokResponse {
	result := make([]BentrokResponse, 0, len(items))
	for i := range items {
		item := &items[i]
		response := BentrokResponse{
			ID: item.ID, AreaID: item.AreaID, Tanggal: item.Tanggal.Format("2006-01-02"),
			JamMulai: formatJam(item.JamMulai), JamSelesai: formatJam(item.JamSelesai),
			PeminjamNama: item.PeminjamNama, Keperluan: item.Keperluan, Status: item.Status,
		}
		if item.Area != nil {
			response.AreaNama = item.Area.Nama
		}
		result = append(result, response)
	}
	return result
}
