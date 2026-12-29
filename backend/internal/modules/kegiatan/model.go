package kegiatan

import (
	"time"

	"askep/backend/internal/modules/asrama"
	"askep/backend/internal/modules/auth"
	"github.com/google/uuid"
)

const (
	StatusHadir = "hadir"
	StatusIzin  = "izin"
	StatusSakit = "sakit"
	StatusAlpa  = "alpa"
)

func IsValidStatusAbsensi(status string) bool {
	return status == StatusHadir || status == StatusIzin || status == StatusSakit || status == StatusAlpa
}

type Kegiatan struct {
	ID             uuid.UUID      `gorm:"type:uuid;primaryKey"`
	AsramaID       uuid.UUID      `gorm:"type:uuid;not null;index"`
	Asrama         *asrama.Asrama `gorm:"foreignKey:AsramaID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Nama           string         `gorm:"size:120;not null"`
	Deskripsi      string         `gorm:"type:text"`
	Tanggal        time.Time      `gorm:"type:date;not null;index:idx_kegiatan_publik,priority:2"`
	WaktuMulai     string         `gorm:"type:time without time zone;not null"`
	WaktuSelesai   *string        `gorm:"type:time without time zone"`
	Lokasi         *string        `gorm:"size:160"`
	CoverPath      *string        `gorm:"size:300"`
	TampilDiPublik bool           `gorm:"not null;default:false;index:idx_kegiatan_publik,priority:1"`
	CreatedBy      uuid.UUID      `gorm:"type:uuid;not null"`
	Pembuat        *auth.User     `gorm:"foreignKey:CreatedBy;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Absensi        []AbsensiKegiatan `gorm:"foreignKey:KegiatanID"`
}

func (Kegiatan) TableName() string { return "kegiatans" }

type AbsensiKegiatan struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey"`
	KegiatanID  uuid.UUID  `gorm:"type:uuid;not null;index;uniqueIndex:idx_absensi_kegiatan_user,priority:1"`
	Kegiatan    *Kegiatan  `gorm:"foreignKey:KegiatanID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	UserID      uuid.UUID  `gorm:"type:uuid;not null;index;uniqueIndex:idx_absensi_kegiatan_user,priority:2"`
	User        *auth.User `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Status      string     `gorm:"size:10;not null"`
	DicatatOleh uuid.UUID  `gorm:"type:uuid;not null"`
	Pencatat    *auth.User `gorm:"foreignKey:DicatatOleh;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	DicatatAt   time.Time  `gorm:"not null"`
	UpdatedAt   time.Time
}

func (AbsensiKegiatan) TableName() string { return "absensi_kegiatans" }
