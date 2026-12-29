package laporan

import (
	"time"

	"github.com/google/uuid"
)

type InventarisReport struct {
	Jenis      string              `json:"jenis"`
	Lingkup    string              `json:"lingkup"`
	Asrama     *AsramaInfo         `json:"asrama,omitempty"`
	Filter     Filter              `json:"filter"`
	DibuatPada time.Time           `json:"dibuat_pada"`
	Ringkasan  InventarisRingkasan `json:"ringkasan"`
	Daftar     []InventarisRow     `json:"daftar"`
}

type AbsensiRekapRow struct {
	KegiatanID   uuid.UUID `json:"kegiatan_id"`
	KegiatanNama string    `json:"kegiatan_nama"`
	AsramaID     uuid.UUID `json:"asrama_id"`
	AsramaNama   string    `json:"asrama_nama"`
	Tanggal      string    `json:"tanggal"`
	WaktuMulai   string    `json:"waktu_mulai"`
	Hadir        int       `json:"hadir"`
	Izin         int       `json:"izin"`
	Sakit        int       `json:"sakit"`
	Alpa         int       `json:"alpa"`
	Total        int       `json:"total"`
}

type AbsensiHadirRow struct {
	KegiatanID   uuid.UUID `json:"kegiatan_id"`
	KegiatanNama string    `json:"kegiatan_nama"`
	AsramaID     uuid.UUID `json:"asrama_id"`
	AsramaNama   string    `json:"asrama_nama"`
	Tanggal      string    `json:"tanggal"`
	UserID       uuid.UUID `json:"user_id"`
	Nama         string    `json:"nama"`
	Status       string    `json:"status"`
	DicatatAt    time.Time `json:"dicatat_at"`
}

type AbsensiRingkasan struct {
	JumlahKegiatan int `json:"jumlah_kegiatan"`
	TotalHadir     int `json:"total_hadir"`
	TotalIzin      int `json:"total_izin"`
	TotalSakit     int `json:"total_sakit"`
	TotalAlpa      int `json:"total_alpa"`
	TotalAbsensi   int `json:"total_absensi"`
}

type AbsensiReport struct {
	Jenis       string            `json:"jenis"`
	Lingkup     string            `json:"lingkup"`
	Asrama      *AsramaInfo       `json:"asrama,omitempty"`
	Filter      Filter            `json:"filter"`
	DibuatPada  time.Time         `json:"dibuat_pada"`
	Ringkasan   AbsensiRingkasan  `json:"ringkasan"`
	Rekap       []AbsensiRekapRow `json:"rekap"`
	DaftarHadir []AbsensiHadirRow `json:"daftar_hadir"`
}

type TamuRow struct {
	ID          uuid.UUID  `json:"id"`
	AsramaID    uuid.UUID  `json:"asrama_id"`
	AsramaNama  string     `json:"asrama_nama"`
	Nama        string     `json:"nama"`
	NoHP        string     `json:"no_hp"`
	Asal        string     `json:"asal"`
	Tujuan      string     `json:"tujuan"`
	WargaDituju string     `json:"warga_dituju"`
	WaktuMasuk  time.Time  `json:"waktu_masuk"`
	WaktuKeluar *time.Time `json:"waktu_keluar"`
	Catatan     string     `json:"catatan"`
}

type TamuRingkasan struct {
	TotalTamu    int `json:"total_tamu"`
	MasihDiDalam int `json:"masih_di_dalam"`
	SudahKeluar  int `json:"sudah_keluar"`
}

type TamuReport struct {
	Jenis      string        `json:"jenis"`
	Lingkup    string        `json:"lingkup"`
	Asrama     *AsramaInfo   `json:"asrama,omitempty"`
	Filter     Filter        `json:"filter"`
	DibuatPada time.Time     `json:"dibuat_pada"`
	Ringkasan  TamuRingkasan `json:"ringkasan"`
	Daftar     []TamuRow     `json:"daftar"`
}

type ExportFile struct {
	Nama        string
	ContentType string
	Data        []byte
}
