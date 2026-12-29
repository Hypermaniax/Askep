package laporan

import (
	"time"

	"github.com/google/uuid"
)

type Filter struct {
	Periode       string `form:"periode" json:"periode,omitempty" binding:"max=7"`
	Status        string `form:"status" json:"status,omitempty" binding:"max=20"`
	TanggalDari   string `form:"tanggal_dari" json:"tanggal_dari,omitempty" binding:"max=10"`
	TanggalSampai string `form:"tanggal_sampai" json:"tanggal_sampai,omitempty" binding:"max=10"`
	Kondisi       string `form:"kondisi" json:"kondisi,omitempty" binding:"max=20"`
	KegiatanID    string `form:"kegiatan_id" json:"kegiatan_id,omitempty" binding:"max=36"`
}

type AsramaInfo struct {
	ID   uuid.UUID `json:"id"`
	Nama string    `json:"nama"`
}

type PenghuniRow struct {
	UserID        uuid.UUID  `json:"user_id"`
	Nama          string     `json:"nama"`
	Email         string     `json:"email"`
	NoHP          string     `json:"no_hp"`
	AsalDaerah    string     `json:"asal_daerah"`
	JenisKelamin  string     `json:"jenis_kelamin"`
	StatusPelajar string     `json:"status_pelajar"`
	AsramaID      uuid.UUID  `json:"asrama_id"`
	AsramaNama    string     `json:"asrama_nama"`
	KamarID       *uuid.UUID `json:"kamar_id"`
	KamarKode     string     `json:"kamar_kode"`
	Status        string     `json:"status"`
	CheckInAt     time.Time  `json:"check_in_at"`
	CheckOutAt    *time.Time `json:"check_out_at"`
}

type PenghuniRingkasan struct {
	Total    int `json:"total"`
	Aktif    int `json:"aktif"`
	MovedOut int `json:"moved_out"`
}

type PenghuniReport struct {
	Jenis      string            `json:"jenis"`
	Lingkup    string            `json:"lingkup"`
	Asrama     *AsramaInfo       `json:"asrama,omitempty"`
	Filter     Filter            `json:"filter"`
	DibuatPada time.Time         `json:"dibuat_pada"`
	Ringkasan  PenghuniRingkasan `json:"ringkasan"`
	Daftar     []PenghuniRow     `json:"daftar"`
}

type StatusVerifikasi struct {
	Status  string `json:"status"`
	Jumlah  int    `json:"jumlah"`
	Nominal int64  `json:"nominal"`
}

type KeuanganRingkasan struct {
	TotalTagihan            int64              `json:"total_tagihan"`
	TotalTerbayar           int64              `json:"total_terbayar"`
	TotalBelumLunas         int64              `json:"total_belum_lunas"`
	JumlahTagihan           int                `json:"jumlah_tagihan"`
	JumlahTagihanLunas      int                `json:"jumlah_tagihan_lunas"`
	JumlahTagihanBelumLunas int                `json:"jumlah_tagihan_belum_lunas"`
	StatusVerifikasi        []StatusVerifikasi `json:"status_verifikasi"`
}

type KeuanganTagihanRow struct {
	TagihanID    uuid.UUID `json:"tagihan_id"`
	AsramaID     uuid.UUID `json:"asrama_id"`
	AsramaNama   string    `json:"asrama_nama"`
	PenghuniID   uuid.UUID `json:"penghuni_id"`
	NamaPenghuni string    `json:"nama_penghuni"`
	KamarKode    string    `json:"kamar_kode"`
	Periode      string    `json:"periode"`
	Nominal      int64     `json:"nominal"`
	JatuhTempo   string    `json:"jatuh_tempo"`
	Status       string    `json:"status"`
}

type KeuanganPembayaranRow struct {
	PembayaranID      uuid.UUID  `json:"pembayaran_id"`
	TagihanID         uuid.UUID  `json:"tagihan_id"`
	AsramaID          uuid.UUID  `json:"asrama_id"`
	AsramaNama        string     `json:"asrama_nama"`
	NamaPenghuni      string     `json:"nama_penghuni"`
	Periode           string     `json:"periode"`
	Nominal           int64      `json:"nominal"`
	Status            string     `json:"status"`
	CatatanVerifikasi string     `json:"catatan_verifikasi"`
	DibuatPada        time.Time  `json:"dibuat_pada"`
	DiverifikasiPada  *time.Time `json:"diverifikasi_pada"`
}

type KeuanganReport struct {
	Jenis            string                  `json:"jenis"`
	Lingkup          string                  `json:"lingkup"`
	Asrama           *AsramaInfo             `json:"asrama,omitempty"`
	Filter           Filter                  `json:"filter"`
	DibuatPada       time.Time               `json:"dibuat_pada"`
	Ringkasan        KeuanganRingkasan       `json:"ringkasan"`
	DaftarTagihan    []KeuanganTagihanRow    `json:"daftar_tagihan"`
	DaftarPembayaran []KeuanganPembayaranRow `json:"daftar_pembayaran"`
}

type InventarisRingkasan struct {
	TotalItem   int64 `json:"total_item"`
	Baik        int64 `json:"baik"`
	RusakRingan int64 `json:"rusak_ringan"`
	RusakBerat  int64 `json:"rusak_berat"`
	JumlahBaris int   `json:"jumlah_baris"`
}

type InventarisRow struct {
	ID         uuid.UUID  `json:"id"`
	AsramaID   uuid.UUID  `json:"asrama_id"`
	AsramaNama string     `json:"asrama_nama"`
	KamarID    *uuid.UUID `json:"kamar_id"`
	KamarKode  string     `json:"kamar_kode"`
	Lokasi     string     `json:"lokasi"`
	Nama       string     `json:"nama"`
	Kategori   string     `json:"kategori"`
	Jumlah     int        `json:"jumlah"`
	Kondisi    string     `json:"kondisi"`
	Catatan    string     `json:"catatan"`
}
