package keuangan

import (
	"time"

	"github.com/google/uuid"
)

type TagihanFilter struct {
	Status  string
	Periode string
	Warga   string
	Page    int
	PerPage int
}

type PembayaranFilter struct {
	Status  string
	Periode string
	Warga   string
	Page    int
	PerPage int
}

type TagihanListMeta struct {
	Page    int   `json:"page"`
	PerPage int   `json:"per_page"`
	Total   int64 `json:"total"`
}

type PembayaranSummary struct {
	ID                uuid.UUID  `json:"id"`
	Nominal           int64      `json:"nominal"`
	Status            string     `json:"status"`
	Catatan           string     `json:"catatan"`
	CatatanVerifikasi *string    `json:"catatan_verifikasi"`
	NamaAsli          string     `json:"nama_asli"`
	Mime              string     `json:"mime"`
	UkuranBytes       int64      `json:"ukuran_bytes"`
	VerifiedBy        *uuid.UUID `json:"verified_by"`
	VerifiedAt        *time.Time `json:"verified_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	DownloadURL       string     `json:"download_url"`
}

type TagihanResponse struct {
	ID         uuid.UUID           `json:"id"`
	AsramaID   uuid.UUID           `json:"asrama_id"`
	AsramaNama string              `json:"asrama_nama"`
	PenghuniID uuid.UUID           `json:"penghuni_id"`
	UserID     uuid.UUID           `json:"user_id"`
	UserNama   string              `json:"user_nama"`
	UserEmail  string              `json:"user_email"`
	KamarKode  string              `json:"kamar_kode"`
	Periode    string              `json:"periode"`
	Nominal    int64               `json:"nominal"`
	JatuhTempo string              `json:"jatuh_tempo"`
	Status     string              `json:"status"`
	CreatedAt  time.Time           `json:"created_at"`
	UpdatedAt  time.Time           `json:"updated_at"`
	Pembayaran []PembayaranSummary `json:"pembayaran"`
}

type TagihanListResponse struct {
	Items []TagihanResponse `json:"items"`
	Meta  TagihanListMeta   `json:"meta"`
}

type PembayaranResponse struct {
	ID                uuid.UUID  `json:"id"`
	TagihanID         uuid.UUID  `json:"tagihan_id"`
	AsramaID          uuid.UUID  `json:"asrama_id"`
	AsramaNama        string     `json:"asrama_nama"`
	PenghuniID        uuid.UUID  `json:"penghuni_id"`
	UserID            uuid.UUID  `json:"user_id"`
	UserNama          string     `json:"user_nama"`
	UserEmail         string     `json:"user_email"`
	KamarKode         string     `json:"kamar_kode"`
	Periode           string     `json:"periode"`
	Nominal           int64      `json:"nominal"`
	JatuhTempo        string     `json:"jatuh_tempo"`
	TagihanStatus     string     `json:"tagihan_status"`
	FilePath          string     `json:"-"` // never exposed
	Status            string     `json:"status"`
	Catatan           string     `json:"catatan"`
	CatatanVerifikasi *string    `json:"catatan_verifikasi"`
	NamaAsli          string     `json:"nama_asli"`
	Mime              string     `json:"mime"`
	UkuranBytes       int64      `json:"ukuran_bytes"`
	VerifiedBy        *uuid.UUID `json:"verified_by"`
	VerifiedAt        *time.Time `json:"verified_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	DownloadURL       string     `json:"download_url"`
}

type PembayaranListResponse struct {
	Items []PembayaranResponse `json:"items"`
	Meta  TagihanListMeta      `json:"meta"`
}

type RejectRequest struct {
	Catatan string `json:"catatan" binding:"required,min=1,max=1000"`
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func toPembayaranSummary(item *Pembayaran) PembayaranSummary {
	return PembayaranSummary{
		ID: item.ID, Nominal: item.Nominal, Status: item.Status, Catatan: item.Catatan,
		CatatanVerifikasi: item.CatatanVerifikasi, NamaAsli: item.NamaAsli, Mime: item.Mime,
		UkuranBytes: item.UkuranBytes, VerifiedBy: item.VerifiedBy, VerifiedAt: item.VerifiedAt,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
		DownloadURL: "/api/v1/pembayaran/" + item.ID.String() + "/bukti",
	}
}

func toTagihanResponse(item *Tagihan) TagihanResponse {
	response := TagihanResponse{
		ID: item.ID, AsramaID: item.AsramaID, PenghuniID: item.PenghuniID,
		Periode: item.Periode, Nominal: item.Nominal,
		JatuhTempo: item.JatuhTempo.Format("2006-01-02"), Status: item.Status,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
		Pembayaran: make([]PembayaranSummary, 0),
	}
	if item.Asrama != nil {
		response.AsramaNama = item.Asrama.Nama
	}
	if item.Penghuni != nil {
		response.UserID = item.Penghuni.UserID
		if item.Penghuni.User != nil {
			response.UserNama = item.Penghuni.User.Nama
			response.UserEmail = item.Penghuni.User.Email
		}
		if item.Penghuni.Kamar != nil {
			response.KamarKode = item.Penghuni.Kamar.Kode
		}
	}
	for i := range item.Pembayaran {
		response.Pembayaran = append(response.Pembayaran, toPembayaranSummary(&item.Pembayaran[i]))
	}
	return response
}

func toPembayaranResponse(item *Pembayaran) PembayaranResponse {
	response := PembayaranResponse{
		ID: item.ID, TagihanID: item.TagihanID, Nominal: item.Nominal,
		Status: item.Status, Catatan: item.Catatan, CatatanVerifikasi: item.CatatanVerifikasi,
		NamaAsli: item.NamaAsli, Mime: item.Mime, UkuranBytes: item.UkuranBytes,
		VerifiedBy: item.VerifiedBy, VerifiedAt: item.VerifiedAt,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
		DownloadURL: "/api/v1/pembayaran/" + item.ID.String() + "/bukti",
	}
	if item.Tagihan != nil {
		response.AsramaID = item.Tagihan.AsramaID
		response.PenghuniID = item.Tagihan.PenghuniID
		response.Periode = item.Tagihan.Periode
		response.Nominal = item.Nominal
		response.JatuhTempo = item.Tagihan.JatuhTempo.Format("2006-01-02")
		response.TagihanStatus = item.Tagihan.Status
		if item.Tagihan.Asrama != nil {
			response.AsramaNama = item.Tagihan.Asrama.Nama
		}
		if item.Tagihan.Penghuni != nil {
			response.UserID = item.Tagihan.Penghuni.UserID
			if item.Tagihan.Penghuni.User != nil {
				response.UserNama = item.Tagihan.Penghuni.User.Nama
				response.UserEmail = item.Tagihan.Penghuni.User.Email
			}
			if item.Tagihan.Penghuni.Kamar != nil {
				response.KamarKode = item.Tagihan.Penghuni.Kamar.Kode
			}
		}
	}
	return response
}
