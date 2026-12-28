package kamar

import (
	"time"

	"askep/backend/internal/modules/asrama"
	"github.com/google/uuid"
)

type Kamar struct {
	ID         uuid.UUID      `gorm:"type:uuid;primaryKey"`
	AsramaID   uuid.UUID      `gorm:"type:uuid;not null;index;uniqueIndex:idx_kamars_asrama_kode,priority:1"`
	Asrama     *asrama.Asrama `gorm:"foreignKey:AsramaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Kode       string         `gorm:"size:40;not null;uniqueIndex:idx_kamars_asrama_kode,priority:2"`
	Kapasitas  int            `gorm:"not null"`
	Keterangan string         `gorm:"type:text"`
	IsActive   bool           `gorm:"not null;default:true"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (Kamar) TableName() string {
	return "kamars"
}
