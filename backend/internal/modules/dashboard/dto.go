package dashboard

import (
	"time"

	"github.com/google/uuid"
)

const (
	ModeAsrama      = "asrama"
	ModeSemuaAsrama = "semua_asrama"
	ModeCalonWarga  = "calon_warga"

	CakupanAsrama  = "asrama"
	CakupanPribadi = "pribadi"
)

type AsramaInfo struct {
	ID    uuid.UUID `json:"id"`
	Nama  string    `json:"nama"`
	Jenis string    `json:"jenis"`
}

type Ringkasan struct {
	PendaftaranPending *int64 `json:"pendaftaran_pending,omitempty"`
	PenghuniAktif      *int64 `json:"penghuni_aktif,omitempty"`
	KamarAktif         *int64 `json:"kamar_aktif,omitempty"`
	KamarTerpakai      *int64 `json:"kamar_terpakai,omitempty"`
	KapasitasKamar     *int64 `json:"kapasitas_kamar,omitempty"`
	PenghuniBerkamar   *int64 `json:"penghuni_berkamar,omitempty"`
	TagihanBelumLunas  *int64 `json:"tagihan_belum_lunas,omitempty"`
	CakupanTagihan     string `json:"cakupan_tagihan,omitempty"`
	PembayaranPending  *int64 `json:"pembayaran_pending,omitempty"`
	InventarisRusak    *int64 `json:"inventaris_rusak,omitempty"`
	KegiatanTerdekat   *int64 `json:"kegiatan_terdekat,omitempty"`
}

type PerAsramaRingkasan struct {
	Asrama    AsramaInfo `json:"asrama"`
	Ringkasan Ringkasan  `json:"ringkasan"`
}

type PendaftaranStatus struct {
	ID              uuid.UUID  `json:"id"`
	AsramaID        uuid.UUID  `json:"asrama_id"`
	AsramaNama      string     `json:"asrama_nama"`
	Status          string     `json:"status"`
	Catatan         string     `json:"catatan"`
	AlasanPenolakan *string    `json:"alasan_penolakan"`
	ReviewedAt      *time.Time `json:"reviewed_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type Response struct {
	Mode        string               `json:"mode"`
	Asrama      *AsramaInfo          `json:"asrama,omitempty"`
	Ringkasan   *Ringkasan           `json:"ringkasan,omitempty"`
	PerAsrama   []PerAsramaRingkasan `json:"per_asrama,omitempty"`
	Pendaftaran *PendaftaranStatus   `json:"pendaftaran,omitempty"`
}
