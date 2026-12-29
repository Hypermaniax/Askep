package peminjaman

import (
	"time"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"github.com/google/uuid"
)

const (
	StatusDijadwalkan = "dijadwalkan"
	StatusSelesai     = "selesai"
	StatusDibatalkan  = "dibatalkan"
)

func IsValidStatus(status string) bool {
	return status == StatusDijadwalkan || status == StatusSelesai || status == StatusDibatalkan
}

type Area struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey"`
	AsramaID  uuid.UUID      `gorm:"type:uuid;not null;index"`
	Asrama    *asrama.Asrama `gorm:"foreignKey:AsramaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Nama      string         `gorm:"size:120;not null"`
	Jenis     string         `gorm:"size:40;not null;index"`
	Kapasitas *int           `gorm:"type:integer"`
	Catatan   string         `gorm:"type:text"`
	IsActive  bool           `gorm:"not null;default:true;index"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Area) TableName() string { return "areas" }

type PeminjamanArea struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey"`
	AsramaID     uuid.UUID      `gorm:"type:uuid;not null;index"`
	Asrama       *asrama.Asrama `gorm:"foreignKey:AsramaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	AreaID       uuid.UUID      `gorm:"type:uuid;not null;index:idx_peminjaman_area_tanggal,priority:1"`
	Area         *Area          `gorm:"foreignKey:AreaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Tanggal      time.Time      `gorm:"type:date;not null;index:idx_peminjaman_area_tanggal,priority:2"`
	JamMulai     string         `gorm:"type:time without time zone;not null"`
	JamSelesai   string         `gorm:"type:time without time zone;not null"`
	PeminjamNama string         `gorm:"size:120;not null"`
	WargaID      *uuid.UUID     `gorm:"type:uuid;index"`
	Warga        *auth.User     `gorm:"foreignKey:WargaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Keperluan    string         `gorm:"type:text;not null"`
	Status       string         `gorm:"size:20;not null;default:dijadwalkan;index"`
	Catatan      string         `gorm:"type:text"`
	CreatedBy    uuid.UUID      `gorm:"type:uuid;not null"`
	Pembuat      *auth.User     `gorm:"foreignKey:CreatedBy;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (PeminjamanArea) TableName() string { return "peminjaman_areas" }
