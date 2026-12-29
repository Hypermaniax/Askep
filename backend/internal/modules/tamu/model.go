package tamu

import (
	"time"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"github.com/google/uuid"
)

type Tamu struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey"`
	AsramaID    uuid.UUID      `gorm:"type:uuid;not null;index"`
	Asrama      *asrama.Asrama `gorm:"foreignKey:AsramaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Nama        string         `gorm:"size:120;not null"`
	NoHP        string         `gorm:"size:30;not null"`
	Asal        string         `gorm:"size:120;not null"`
	Tujuan      string         `gorm:"type:text;not null"`
	WargaID     *uuid.UUID     `gorm:"type:uuid;index"`
	Warga       *auth.User     `gorm:"foreignKey:WargaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	WaktuMasuk  time.Time      `gorm:"not null;index"`
	WaktuKeluar *time.Time
	Catatan     string     `gorm:"type:text"`
	DicatatOleh uuid.UUID  `gorm:"type:uuid;not null"`
	Pencatat    *auth.User `gorm:"foreignKey:DicatatOleh;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (Tamu) TableName() string { return "tamus" }
