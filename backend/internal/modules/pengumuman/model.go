package pengumuman

import (
	"time"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"github.com/google/uuid"
)

type Pengumuman struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey"`
	AsramaID    uuid.UUID      `gorm:"type:uuid;not null;index"`
	Asrama      *asrama.Asrama `gorm:"foreignKey:AsramaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Judul       string         `gorm:"size:160;not null"`
	Isi         string         `gorm:"type:text;not null"`
	IsPublished bool           `gorm:"not null;default:false;index"`
	PublishedAt *time.Time
	CreatedBy   uuid.UUID  `gorm:"type:uuid;not null;index"`
	Pembuat     *auth.User `gorm:"foreignKey:CreatedBy;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (Pengumuman) TableName() string { return "pengumumans" }
