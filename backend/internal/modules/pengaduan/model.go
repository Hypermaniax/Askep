package pengaduan

import (
	"time"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/kamar"
	"github.com/google/uuid"
)

const (
	StatusBaru     = "baru"
	StatusDiproses = "diproses"
	StatusSelesai  = "selesai"
	StatusDitolak  = "ditolak"
)

func IsValidStatus(status string) bool {
	return status == StatusBaru || status == StatusDiproses || status == StatusSelesai || status == StatusDitolak
}

type Pengaduan struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey"`
	AsramaID       uuid.UUID      `gorm:"type:uuid;not null;index"`
	Asrama         *asrama.Asrama `gorm:"foreignKey:AsramaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	KamarID        *uuid.UUID     `gorm:"type:uuid;index"`
	Kamar          *kamar.Kamar   `gorm:"foreignKey:KamarID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Judul          string         `gorm:"size:160;not null"`
	Kategori       string         `gorm:"size:60;not null;index"`
	Deskripsi      string         `gorm:"type:text;not null"`
	FotoPath       *string        `gorm:"size:300"`
	Status         string         `gorm:"size:20;not null;default:baru;index"`
	Tanggapan      *string        `gorm:"type:text"`
	DilaporkanOleh uuid.UUID      `gorm:"type:uuid;not null;index"`
	Pelapor        *auth.User     `gorm:"foreignKey:DilaporkanOleh;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	DitanganiOleh  *uuid.UUID     `gorm:"type:uuid;index"`
	Penangan       *auth.User     `gorm:"foreignKey:DitanganiOleh;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (Pengaduan) TableName() string { return "pengaduans" }
