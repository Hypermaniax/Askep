package warga

import (
	"time"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/kamar"
	"github.com/google/uuid"
)

const (
	StatusPenghuniAktif    = "active"
	StatusPenghuniMovedOut = "moved_out"
)

type Penghuni struct {
	ID         uuid.UUID      `gorm:"type:uuid;primaryKey"`
	AsramaID   uuid.UUID      `gorm:"type:uuid;not null;index;uniqueIndex:idx_penghuni_active_asrama_user,where:status = 'active'"`
	Asrama     *asrama.Asrama `gorm:"foreignKey:AsramaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	UserID     uuid.UUID      `gorm:"type:uuid;not null;index;uniqueIndex:idx_penghuni_active_asrama_user,where:status = 'active'"`
	User       *auth.User     `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	KamarID    *uuid.UUID     `gorm:"type:uuid;index"`
	Kamar      *kamar.Kamar   `gorm:"foreignKey:KamarID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Status     string         `gorm:"size:20;not null;default:active"`
	CheckInAt  time.Time      `gorm:"not null"`
	CheckOutAt *time.Time
	CreatedBy  uuid.UUID `gorm:"type:uuid;not null"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (Penghuni) TableName() string { return "penghuni" }

type MutasiKamar struct {
	ID              uuid.UUID      `gorm:"type:uuid;primaryKey"`
	AsramaID        uuid.UUID      `gorm:"type:uuid;not null;index"`
	Asrama          *asrama.Asrama `gorm:"foreignKey:AsramaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	PenghuniID      uuid.UUID      `gorm:"type:uuid;not null;index"`
	Penghuni        *Penghuni      `gorm:"foreignKey:PenghuniID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	KamarAsalID     uuid.UUID      `gorm:"type:uuid;not null;index"`
	KamarAsal       *kamar.Kamar   `gorm:"foreignKey:KamarAsalID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	KamarTujuanID   uuid.UUID      `gorm:"type:uuid;not null;index"`
	KamarTujuan     *kamar.Kamar   `gorm:"foreignKey:KamarTujuanID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Alasan          string         `gorm:"type:text;not null"`
	DipindahkanOleh uuid.UUID      `gorm:"type:uuid;not null"`
	Pelaku          *auth.User     `gorm:"foreignKey:DipindahkanOleh;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	CreatedAt       time.Time
}

func (MutasiKamar) TableName() string { return "mutasi_kamars" }
