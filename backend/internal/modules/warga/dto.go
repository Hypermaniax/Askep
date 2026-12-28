package warga

import (
	"time"

	"github.com/google/uuid"
)

type CheckInRequest struct {
	KamarID uuid.UUID `json:"kamar_id" binding:"required,uuid"`
}

type PindahKamarRequest struct {
	KamarTujuanID uuid.UUID `json:"kamar_tujuan_id" binding:"required,uuid"`
	Alasan        string    `json:"alasan" binding:"required,min=1,max=1000"`
}

type StatusRequest struct {
	IsActive *bool `json:"is_active" binding:"required"`
}

type Filter struct {
	Status  string
	KamarID *uuid.UUID
	Q       string
	Page    int
	PerPage int
}

type WargaResponse struct {
	ID            uuid.UUID  `json:"id"`
	AsramaID      uuid.UUID  `json:"asrama_id"`
	UserID        uuid.UUID  `json:"user_id"`
	Nama          string     `json:"nama"`
	Email         string     `json:"email"`
	NoHP          string     `json:"no_hp"`
	JenisKelamin  string     `json:"jenis_kelamin"`
	AsalDaerah    string     `json:"asal_daerah"`
	StatusPelajar string     `json:"status_pelajar"`
	IsActive      bool       `json:"is_active"`
	KamarID       *uuid.UUID `json:"kamar_id"`
	KamarKode     string     `json:"kamar_kode"`
	Status        string     `json:"status"`
	CheckInAt     time.Time  `json:"check_in_at"`
	CheckOutAt    *time.Time `json:"check_out_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type MutasiResponse struct {
	ID              uuid.UUID `json:"id"`
	PenghuniID      uuid.UUID `json:"penghuni_id"`
	KamarAsalID     uuid.UUID `json:"kamar_asal_id"`
	KamarAsalKode   string    `json:"kamar_asal_kode"`
	KamarTujuanID   uuid.UUID `json:"kamar_tujuan_id"`
	KamarTujuanKode string    `json:"kamar_tujuan_kode"`
	Alasan          string    `json:"alasan"`
	DipindahkanOleh uuid.UUID `json:"dipindahkan_oleh"`
	NamaPelaku      string    `json:"nama_pelaku"`
	CreatedAt       time.Time `json:"created_at"`
}

type WargaDetailResponse struct {
	WargaResponse
	RiwayatMutasi []MutasiResponse `json:"riwayat_mutasi"`
}

type ListMeta struct {
	Page    int   `json:"page"`
	PerPage int   `json:"per_page"`
	Total   int64 `json:"total"`
}

type ListResponse struct {
	Items []WargaResponse `json:"items"`
	Meta  ListMeta        `json:"meta"`
}

func toWargaResponse(item *Penghuni) WargaResponse {
	response := WargaResponse{
		ID: item.ID, AsramaID: item.AsramaID, UserID: item.UserID,
		KamarID: item.KamarID, Status: item.Status, CheckInAt: item.CheckInAt,
		CheckOutAt: item.CheckOutAt, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
	if item.Kamar != nil {
		response.KamarKode = item.Kamar.Kode
	}
	if item.User != nil {
		response.Nama = item.User.Nama
		response.Email = item.User.Email
		response.NoHP = item.User.NoHP
		response.JenisKelamin = item.User.JenisKelamin
		response.AsalDaerah = item.User.AsalDaerah
		response.StatusPelajar = item.User.StatusPelajar
		response.IsActive = item.User.IsActive
	}
	return response
}

func toMutasiResponse(item *MutasiKamar) MutasiResponse {
	response := MutasiResponse{
		ID: item.ID, PenghuniID: item.PenghuniID, KamarAsalID: item.KamarAsalID,
		KamarTujuanID: item.KamarTujuanID, Alasan: item.Alasan,
		DipindahkanOleh: item.DipindahkanOleh, CreatedAt: item.CreatedAt,
	}
	if item.KamarAsal != nil {
		response.KamarAsalKode = item.KamarAsal.Kode
	}
	if item.KamarTujuan != nil {
		response.KamarTujuanKode = item.KamarTujuan.Kode
	}
	if item.Pelaku != nil {
		response.NamaPelaku = item.Pelaku.Nama
	}
	return response
}
