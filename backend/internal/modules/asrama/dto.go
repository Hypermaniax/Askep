package asrama

import (
	"time"

	"github.com/google/uuid"
)

type CreateAsramaRequest struct {
	Nama               string   `json:"nama" binding:"required,min=1,max=120"`
	Jenis              string   `json:"jenis" binding:"required,oneof=putra putri"`
	Alamat             string   `json:"alamat" binding:"max=2000"`
	AturanKeanggotaan  string   `json:"aturan_keanggotaan" binding:"max=5000"`
	IuranNominal       int64    `json:"iuran_nominal" binding:"gte=0"`
	PeriodeTagihan     string   `json:"periode_tagihan" binding:"omitempty,oneof=bulanan triwulanan semesteran tahunan"`
	TanggalJatuhTempo  *int     `json:"tanggal_jatuh_tempo" binding:"omitempty,min=1,max=28"`
	SyaratAsalDaerah   *string  `json:"syarat_asal_daerah" binding:"omitempty,max=100"`
	WajibStatusPelajar *bool    `json:"wajib_status_pelajar"`
	DokumenWajib       []string `json:"dokumen_wajib" binding:"max=10,dive,max=30"`
	PendaftaranDibuka  *bool    `json:"pendaftaran_dibuka"`
	IsActive           *bool    `json:"is_active"`
}

type UpdateAsramaRequest struct {
	Nama               *string  `json:"nama" binding:"omitempty,min=1,max=120"`
	Jenis              *string  `json:"jenis" binding:"omitempty,oneof=putra putri"`
	Alamat             *string  `json:"alamat" binding:"omitempty,max=2000"`
	AturanKeanggotaan  *string  `json:"aturan_keanggotaan" binding:"omitempty,max=5000"`
	IuranNominal       *int64   `json:"iuran_nominal" binding:"omitempty,gte=0"`
	PeriodeTagihan     *string  `json:"periode_tagihan" binding:"omitempty,oneof=bulanan triwulanan semesteran tahunan"`
	TanggalJatuhTempo  *int     `json:"tanggal_jatuh_tempo" binding:"omitempty,min=1,max=28"`
	SyaratAsalDaerah   *string  `json:"syarat_asal_daerah" binding:"omitempty,max=100"`
	WajibStatusPelajar *bool    `json:"wajib_status_pelajar"`
	DokumenWajib       []string `json:"dokumen_wajib" binding:"max=10,dive,max=30"`
	PendaftaranDibuka  *bool    `json:"pendaftaran_dibuka"`
	IsActive           *bool    `json:"is_active"`
}

type AsramaResponse struct {
	ID                 uuid.UUID `json:"id"`
	Nama               string    `json:"nama"`
	Jenis              string    `json:"jenis"`
	Alamat             string    `json:"alamat"`
	AturanKeanggotaan  string    `json:"aturan_keanggotaan"`
	IuranNominal       int64     `json:"iuran_nominal"`
	PeriodeTagihan     string    `json:"periode_tagihan"`
	TanggalJatuhTempo  int       `json:"tanggal_jatuh_tempo"`
	SyaratAsalDaerah   *string   `json:"syarat_asal_daerah"`
	WajibStatusPelajar bool      `json:"wajib_status_pelajar"`
	DokumenWajib       []string  `json:"dokumen_wajib"`
	PendaftaranDibuka  bool      `json:"pendaftaran_dibuka"`
	IsActive           bool      `json:"is_active"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func toResponse(item *Asrama) AsramaResponse {
	dokumen := item.DokumenWajib
	if dokumen == nil {
		dokumen = []string{}
	}
	return AsramaResponse{
		ID:                 item.ID,
		Nama:               item.Nama,
		Jenis:              item.Jenis,
		Alamat:             item.Alamat,
		AturanKeanggotaan:  item.AturanKeanggotaan,
		IuranNominal:       item.IuranNominal,
		PeriodeTagihan:     item.PeriodeTagihan,
		TanggalJatuhTempo:  item.TanggalJatuhTempo,
		SyaratAsalDaerah:   item.SyaratAsalDaerah,
		WajibStatusPelajar: item.WajibStatusPelajar,
		DokumenWajib:       []string(dokumen),
		PendaftaranDibuka:  item.PendaftaranDibuka,
		IsActive:           item.IsActive,
		CreatedAt:          item.CreatedAt,
		UpdatedAt:          item.UpdatedAt,
	}
}
