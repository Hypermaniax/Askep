package berita

import (
	"time"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"github.com/google/uuid"
)

type Berita struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey"`
	AsramaID    uuid.UUID      `gorm:"type:uuid;not null;index:idx_berita_asrama_publik,priority:1"`
	Asrama      *asrama.Asrama `gorm:"foreignKey:AsramaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Judul       string         `gorm:"size:180;not null"`
	Slug        string         `gorm:"size:200;not null;uniqueIndex"`
	Ringkasan   *string        `gorm:"size:300"`
	Isi         string         `gorm:"type:text;not null"`
	Kategori    *string        `gorm:"size:60"`
	CoverPath   *string        `gorm:"size:300"`
	IsPublished bool           `gorm:"not null;default:false;index:idx_berita_asrama_publik,priority:2;index:idx_berita_publik,priority:1"`
	PublishedAt *time.Time     `gorm:"type:timestamptz;index:idx_berita_asrama_publik,priority:3;index:idx_berita_publik,priority:2"`
	CreatedBy   uuid.UUID      `gorm:"type:uuid;not null"`
	Pembuat     *auth.User     `gorm:"foreignKey:CreatedBy;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (Berita) TableName() string { return "beritas" }
