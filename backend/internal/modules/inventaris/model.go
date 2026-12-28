package inventaris

import (
	"time"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/kamar"
	"github.com/google/uuid"
)

const (
	KondisiBaik        = "baik"
	KondisiRusakRingan = "rusak_ringan"
	KondisiRusakBerat  = "rusak_berat"
)

func IsValidKondisi(kondisi string) bool {
	return kondisi == KondisiBaik || kondisi == KondisiRusakRingan || kondisi == KondisiRusakBerat
}

type Inventaris struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey"`
	AsramaID  uuid.UUID      `gorm:"type:uuid;not null;index"`
	Asrama    *asrama.Asrama `gorm:"foreignKey:AsramaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	KamarID   *uuid.UUID     `gorm:"type:uuid;index"`
	Kamar     *kamar.Kamar   `gorm:"foreignKey:KamarID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Nama      string         `gorm:"size:120;not null"`
	Kategori  string         `gorm:"size:80;not null"`
	Jumlah    int            `gorm:"not null"`
	Kondisi   string         `gorm:"size:20;not null;default:baik;index"`
	Catatan   string         `gorm:"type:text"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Inventaris) TableName() string { return "inventaris" }
