package keuangan

import (
	"time"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"askep/backend/internal/modules/warga"
	"github.com/google/uuid"
)

const (
	StatusTagihanUnpaid              = "unpaid"
	StatusTagihanPendingVerification = "pending_verification"
	StatusTagihanPaid                = "paid"

	StatusPembayaranPending  = "pending"
	StatusPembayaranVerified = "verified"
	StatusPembayaranRejected = "rejected"
)

type Tagihan struct {
	ID         uuid.UUID       `gorm:"type:uuid;primaryKey"`
	AsramaID   uuid.UUID       `gorm:"type:uuid;not null;index"`
	Asrama     *asrama.Asrama  `gorm:"foreignKey:AsramaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	PenghuniID uuid.UUID       `gorm:"type:uuid;not null;uniqueIndex:idx_tagihan_penghuni_periode,priority:1"`
	Penghuni   *warga.Penghuni `gorm:"foreignKey:PenghuniID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Periode    string          `gorm:"size:20;not null;uniqueIndex:idx_tagihan_penghuni_periode,priority:2"`
	Nominal    int64           `gorm:"not null"`
	JatuhTempo time.Time       `gorm:"type:date;not null"`
	Status     string          `gorm:"size:30;not null;default:unpaid;index"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Pembayaran []Pembayaran `gorm:"foreignKey:TagihanID"`
}

func (Tagihan) TableName() string { return "tagihans" }

type Pembayaran struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey"`
	TagihanID         uuid.UUID  `gorm:"type:uuid;not null;index;uniqueIndex:idx_pembayaran_pending_tagihan,where:status = 'pending'"`
	Tagihan           *Tagihan   `gorm:"foreignKey:TagihanID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Nominal           int64      `gorm:"not null"`
	FilePath          string     `gorm:"size:300;not null"`
	NamaAsli          string     `gorm:"size:200;not null"`
	Mime              string     `gorm:"size:100;not null"`
	UkuranBytes       int64      `gorm:"not null"`
	Catatan           string     `gorm:"type:text"`
	Status            string     `gorm:"size:20;not null;default:pending;index"`
	CatatanVerifikasi *string    `gorm:"type:text"`
	VerifiedBy        *uuid.UUID `gorm:"type:uuid;index"`
	Verifier          *auth.User `gorm:"foreignKey:VerifiedBy;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	VerifiedAt        *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (Pembayaran) TableName() string { return "pembayarans" }
