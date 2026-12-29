package pelanggaran

import (
	"time"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"github.com/google/uuid"
)

type Pelanggaran struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey"`
	AsramaID    uuid.UUID      `gorm:"type:uuid;not null;index"`
	Asrama      *asrama.Asrama `gorm:"foreignKey:AsramaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	UserID      uuid.UUID      `gorm:"type:uuid;not null;index"`
	User        *auth.User     `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Jenis       string         `gorm:"size:120;not null;index"`
	Tanggal     time.Time      `gorm:"type:date;not null;index"`
	Deskripsi   string         `gorm:"type:text;not null"`
	Sanksi      *string        `gorm:"type:text"`
	DicatatOleh uuid.UUID      `gorm:"type:uuid;not null"`
	Pencatat    *auth.User     `gorm:"foreignKey:DicatatOleh;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (Pelanggaran) TableName() string { return "pelanggarans" }
