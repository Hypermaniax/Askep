package struktur

import (
	"time"

	"askep/backend/internal/modules/asrama"
	"github.com/google/uuid"
)

type StrukturOrganisasi struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey"`
	AsramaID  uuid.UUID      `gorm:"type:uuid;not null;index"`
	Asrama    *asrama.Asrama `gorm:"foreignKey:AsramaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Jabatan   string         `gorm:"size:100;not null;index"`
	Nama      string         `gorm:"size:120;not null"`
	Periode   *string        `gorm:"size:100"`
	Kontak    *string        `gorm:"size:100"`
	Urutan    int            `gorm:"not null;default:0;index"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (StrukturOrganisasi) TableName() string { return "struktur_organisasis" }
