package pendaftaran

import (
	"time"

	"askep/backend/internal/modules/asrama"
	"github.com/google/uuid"
)

type SubmitRequest struct {
	AsramaID uuid.UUID `json:"asrama_id" binding:"required,uuid"`
	Alamat   string    `json:"alamat" binding:"max=1000"`
	Catatan  string    `json:"catatan" binding:"max=1000"`
}

type ChangeAsramaRequest struct {
	AsramaID uuid.UUID `json:"asrama_id" binding:"required,uuid"`
}

type RejectRequest struct {
	AlasanPenolakan string `json:"alasan_penolakan" binding:"required,min=1,max=1000"`
}

type DocumentUpload struct {
	Jenis    string
	NamaAsli string
	Data     []byte
}

type SubmitInput struct {
	AsramaID uuid.UUID
	Alamat   string
	Catatan  string
	Dokumen  []DocumentUpload
}

type DokumenResponse struct {
	ID          uuid.UUID `json:"id"`
	Jenis       string    `json:"jenis"`
	NamaAsli    string    `json:"nama_asli"`
	Mime        string    `json:"mime"`
	UkuranBytes int64     `json:"ukuran_bytes"`
	UploadedAt  time.Time `json:"uploaded_at"`
	DownloadURL string    `json:"download_url"`
}

type PendaftaranResponse struct {
	ID                uuid.UUID         `json:"id"`
	AsramaID          uuid.UUID         `json:"asrama_id"`
	AsramaNama        string            `json:"asrama_nama"`
	AsramaJenis       string            `json:"asrama_jenis"`
	UserID            uuid.UUID         `json:"user_id"`
	UserNama          string            `json:"user_nama"`
	UserEmail         string            `json:"user_email"`
	UserNoHP          string            `json:"user_no_hp"`
	UserJenisKelamin  string            `json:"user_jenis_kelamin"`
	UserAsalDaerah    string            `json:"user_asal_daerah"`
	UserStatusPelajar string            `json:"user_status_pelajar"`
	Alamat            string            `json:"alamat"`
	Catatan           string            `json:"catatan"`
	Status            string            `json:"status"`
	AlasanPenolakan   *string           `json:"alasan_penolakan"`
	ReviewedBy        *uuid.UUID        `json:"reviewed_by"`
	ReviewedAt        *time.Time        `json:"reviewed_at"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
	Dokumen           []DokumenResponse `json:"dokumen"`
}

type AsramaOption struct {
	ID                 uuid.UUID `json:"id"`
	Nama               string    `json:"nama"`
	Jenis              string    `json:"jenis"`
	Alamat             string    `json:"alamat"`
	AturanKeanggotaan  string    `json:"aturan_keanggotaan"`
	IuranNominal       int64     `json:"iuran_nominal"`
	PeriodeTagihan     string    `json:"periode_tagihan"`
	SyaratAsalDaerah   *string   `json:"syarat_asal_daerah"`
	WajibStatusPelajar bool      `json:"wajib_status_pelajar"`
	DokumenWajib       []string  `json:"dokumen_wajib"`
	PendaftaranDibuka  bool      `json:"pendaftaran_dibuka"`
}

type SayaResponse struct {
	Pendaftaran *PendaftaranResponse  `json:"pendaftaran"`
	Riwayat     []PendaftaranResponse `json:"riwayat"`
	Asramas     []AsramaOption        `json:"asramas"`
}

type ListFilter struct {
	Status  string
	Page    int
	PerPage int
}

type ListMeta struct {
	Page    int   `json:"page"`
	PerPage int   `json:"per_page"`
	Total   int64 `json:"total"`
}

type ListResponse struct {
	Items []PendaftaranResponse `json:"items"`
	Meta  ListMeta              `json:"meta"`
}

func toDokumenResponse(doc *DokumenPendaftaran) DokumenResponse {
	return DokumenResponse{
		ID: doc.ID, Jenis: doc.Jenis, NamaAsli: doc.NamaAsli, Mime: doc.Mime,
		UkuranBytes: doc.UkuranBytes, UploadedAt: doc.UploadedAt,
		DownloadURL: "/api/v1/pendaftaran/dokumen/" + doc.ID.String(),
	}
}

func toResponse(item *Pendaftaran) PendaftaranResponse {
	response := PendaftaranResponse{
		ID: item.ID, AsramaID: item.AsramaID, UserID: item.UserID,
		Alamat: item.Alamat, Catatan: item.Catatan, Status: item.Status,
		AlasanPenolakan: item.AlasanPenolakan, ReviewedBy: item.ReviewedBy, ReviewedAt: item.ReviewedAt,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt, Dokumen: make([]DokumenResponse, 0),
	}
	if item.Asrama != nil {
		response.AsramaNama = item.Asrama.Nama
		response.AsramaJenis = item.Asrama.Jenis
	}
	if item.User != nil {
		response.UserNama = item.User.Nama
		response.UserEmail = item.User.Email
		response.UserNoHP = item.User.NoHP
		response.UserJenisKelamin = item.User.JenisKelamin
		response.UserAsalDaerah = item.User.AsalDaerah
		response.UserStatusPelajar = item.User.StatusPelajar
	}
	for i := range item.Dokumen {
		response.Dokumen = append(response.Dokumen, toDokumenResponse(&item.Dokumen[i]))
	}
	return response
}

func toAsramaOption(item *asrama.Asrama) AsramaOption {
	docs := item.DokumenWajib
	if docs == nil {
		docs = []string{}
	}
	return AsramaOption{
		ID: item.ID, Nama: item.Nama, Jenis: item.Jenis, Alamat: item.Alamat,
		AturanKeanggotaan: item.AturanKeanggotaan, IuranNominal: item.IuranNominal,
		PeriodeTagihan: item.PeriodeTagihan, SyaratAsalDaerah: item.SyaratAsalDaerah,
		WajibStatusPelajar: item.WajibStatusPelajar, DokumenWajib: []string(docs), PendaftaranDibuka: item.PendaftaranDibuka,
	}
}
