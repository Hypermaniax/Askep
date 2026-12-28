package pendaftaran

import (
	"time"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"github.com/google/uuid"
)

const (
	StatusPending  = "pending"
	StatusApproved = "approved"
	StatusRejected = "rejected"

	JenisDokumenKTP          = "ktp"
	JenisDokumenKK           = "kk"
	JenisDokumenKartuPelajar = "kartu_pelajar"
)

type Pendaftaran struct {
	ID              uuid.UUID      `gorm:"type:uuid;primaryKey"`
	AsramaID        uuid.UUID      `gorm:"type:uuid;not null;index;uniqueIndex:idx_pendaftaran_asrama_user,where:status <> 'rejected'"`
	Asrama          *asrama.Asrama `gorm:"foreignKey:AsramaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	UserID          uuid.UUID      `gorm:"type:uuid;not null;index;uniqueIndex:idx_pendaftaran_pending_user,where:status = 'pending';uniqueIndex:idx_pendaftaran_asrama_user,where:status <> 'rejected'"`
	User            *auth.User     `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Alamat          string         `gorm:"type:text"`
	Catatan         string         `gorm:"type:text"`
	Status          string         `gorm:"size:20;not null;default:pending;index"`
	AlasanPenolakan *string        `gorm:"type:text"`
	ReviewedBy      *uuid.UUID     `gorm:"type:uuid;index"`
	ReviewedAt      *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
	Dokumen         []DokumenPendaftaran `gorm:"foreignKey:PendaftaranID"`
}

func (Pendaftaran) TableName() string {
	return "pendaftarans"
}

type DokumenPendaftaran struct {
	ID            uuid.UUID    `gorm:"type:uuid;primaryKey"`
	PendaftaranID uuid.UUID    `gorm:"type:uuid;not null;index;uniqueIndex:idx_dokumen_pendaftaran_jenis,priority:1"`
	Pendaftaran   *Pendaftaran `gorm:"foreignKey:PendaftaranID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Jenis         string       `gorm:"size:30;not null;uniqueIndex:idx_dokumen_pendaftaran_jenis,priority:2"`
	FilePath      string       `gorm:"size:300;not null"`
	NamaAsli      string       `gorm:"size:200;not null"`
	Mime          string       `gorm:"size:100;not null"`
	UkuranBytes   int64        `gorm:"not null"`
	UploadedAt    time.Time    `gorm:"not null"`
}

func (DokumenPendaftaran) TableName() string {
	return "dokumen_pendaftarans"
}

func IsAllowedDokumenJenis(jenis string) bool {
	return jenis == JenisDokumenKTP || jenis == JenisDokumenKK || jenis == JenisDokumenKartuPelajar
}
