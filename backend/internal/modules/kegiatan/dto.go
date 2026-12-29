package kegiatan

import (
	"time"

	"github.com/google/uuid"
)

type CreateRequest struct {
	Nama           string  `json:"nama" binding:"required,min=1,max=120"`
	Deskripsi      string  `json:"deskripsi" binding:"max=5000"`
	Tanggal        string  `json:"tanggal" binding:"required"`
	WaktuMulai     string  `json:"waktu_mulai" binding:"required"`
	WaktuSelesai   *string `json:"waktu_selesai"`
	Lokasi         *string `json:"lokasi"`
	TampilDiPublik *bool   `json:"tampil_di_publik"`
}

type UpdateRequest struct {
	Nama           *string `json:"nama" binding:"omitempty,min=1,max=120"`
	Deskripsi      *string `json:"deskripsi" binding:"omitempty,max=5000"`
	Tanggal        *string `json:"tanggal"`
	WaktuMulai     *string `json:"waktu_mulai"`
	WaktuSelesai   *string `json:"waktu_selesai"`
	Lokasi         *string `json:"lokasi"`
	TampilDiPublik *bool   `json:"tampil_di_publik"`
}

type UpsertAbsensiRequest struct {
	Status string `json:"status" binding:"required,oneof=hadir izin sakit alpa"`
}

type Filter struct {
	TanggalDari    string
	TanggalSampai  string
	Q              string
	TampilDiPublik *bool
	Page           int
	PerPage        int
}

type PublicFilter struct {
	Page    int
	PerPage int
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

type WargaOption struct {
	UserID    uuid.UUID `json:"user_id"`
	Nama      string    `json:"nama"`
	Email     string    `json:"email"`
	KamarKode string    `json:"kamar_kode"`
}

type AbsensiWargaItem struct {
	UserID    uuid.UUID  `json:"user_id"`
	Nama      string     `json:"nama"`
	Email     string     `json:"email"`
	KamarKode string     `json:"kamar_kode"`
	Status    *string    `json:"status"`
	DicatatAt *time.Time `json:"dicatat_at"`
}

type RekapResponse struct {
	TotalWarga          int           `json:"total_warga"`
	Hadir               int           `json:"hadir"`
	Izin                int           `json:"izin"`
	Sakit               int           `json:"sakit"`
	Alpa                int           `json:"alpa"`
	JumlahBelumDitandai int           `json:"jumlah_belum_ditandai"`
	BelumDitandai       []WargaOption `json:"belum_ditandai"`
}

type AbsensiResponse struct {
	ID           uuid.UUID `json:"id"`
	KegiatanID   uuid.UUID `json:"kegiatan_id"`
	UserID       uuid.UUID `json:"user_id"`
	UserNama     string    `json:"user_nama"`
	UserEmail    string    `json:"user_email"`
	Status       string    `json:"status"`
	DicatatOleh  uuid.UUID `json:"dicatat_oleh"`
	PencatatNama string    `json:"pencatat_nama"`
	DicatatAt    time.Time `json:"dicatat_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Response struct {
	ID             uuid.UUID          `json:"id"`
	AsramaID       uuid.UUID          `json:"asrama_id"`
	AsramaNama     string             `json:"asrama_nama"`
	Nama           string             `json:"nama"`
	Deskripsi      string             `json:"deskripsi"`
	Tanggal        string             `json:"tanggal"`
	WaktuMulai     string             `json:"waktu_mulai"`
	WaktuSelesai   *string            `json:"waktu_selesai"`
	Lokasi         *string            `json:"lokasi"`
	TampilDiPublik bool               `json:"tampil_di_publik"`
	CoverURL       *string            `json:"cover_url"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
	KehadiranSaya  *string            `json:"kehadiran_saya,omitempty"`
	Rekap          *RekapResponse     `json:"rekap,omitempty"`
	Warga          []AbsensiWargaItem `json:"warga,omitempty"`
	Absensi        []AbsensiResponse  `json:"absensi,omitempty"`
}

type ListResponse struct {
	Items []Response `json:"items"`
	Meta  ListMeta   `json:"meta"`
}

type PublicResponse struct {
	ID           uuid.UUID `json:"id"`
	AsramaNama   string    `json:"asrama_nama"`
	Nama         string    `json:"nama"`
	Deskripsi    string    `json:"deskripsi"`
	Tanggal      string    `json:"tanggal"`
	WaktuMulai   string    `json:"waktu_mulai"`
	WaktuSelesai *string   `json:"waktu_selesai"`
	Lokasi       *string   `json:"lokasi"`
	CoverURL     *string   `json:"cover_url"`
}

type PublicListResponse struct {
	Items []PublicResponse `json:"items"`
	Meta  ListMeta         `json:"meta"`
}

type DeleteResponse struct {
	ID      uuid.UUID `json:"id"`
	Deleted bool      `json:"deleted"`
}

func formatJam(value string) string {
	if len(value) >= 5 {
		return value[:5]
	}
	return value
}

func coverURL(kegiatanID uuid.UUID, hasCover bool, public bool) *string {
	if !hasCover {
		return nil
	}
	prefix := "/api/v1/kegiatan/"
	if public {
		prefix = "/api/v1/public/kegiatan/"
	}
	url := prefix + kegiatanID.String() + "/cover"
	return &url
}

func toResponse(item *Kegiatan) Response {
	response := Response{
		ID: item.ID, AsramaID: item.AsramaID, Nama: item.Nama, Deskripsi: item.Deskripsi,
		Tanggal: item.Tanggal.Format("2006-01-02"), WaktuMulai: formatJam(item.WaktuMulai),
		TampilDiPublik: item.TampilDiPublik,
		CoverURL:       coverURL(item.ID, item.CoverPath != nil, false),
		CreatedAt:      item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
	if item.Asrama != nil {
		response.AsramaNama = item.Asrama.Nama
	}
	if item.WaktuSelesai != nil {
		selesai := formatJam(*item.WaktuSelesai)
		response.WaktuSelesai = &selesai
	}
	if item.Lokasi != nil {
		lokasi := *item.Lokasi
		response.Lokasi = &lokasi
	}
	return response
}

func toPublicResponse(item *Kegiatan) PublicResponse {
	response := PublicResponse{
		ID: item.ID, Nama: item.Nama, Deskripsi: item.Deskripsi,
		Tanggal: item.Tanggal.Format("2006-01-02"), WaktuMulai: formatJam(item.WaktuMulai),
		CoverURL: coverURL(item.ID, item.CoverPath != nil, true),
	}
	if item.Asrama != nil {
		response.AsramaNama = item.Asrama.Nama
	}
	if item.WaktuSelesai != nil {
		selesai := formatJam(*item.WaktuSelesai)
		response.WaktuSelesai = &selesai
	}
	if item.Lokasi != nil {
		lokasi := *item.Lokasi
		response.Lokasi = &lokasi
	}
	return response
}

func toAbsensiResponse(item *AbsensiKegiatan) AbsensiResponse {
	response := AbsensiResponse{
		ID: item.ID, KegiatanID: item.KegiatanID, UserID: item.UserID,
		Status: item.Status, DicatatOleh: item.DicatatOleh,
		DicatatAt: item.DicatatAt, UpdatedAt: item.UpdatedAt,
	}
	if item.User != nil {
		response.UserNama = item.User.Nama
		response.UserEmail = item.User.Email
	}
	if item.Pencatat != nil {
		response.PencatatNama = item.Pencatat.Nama
	}
	return response
}
