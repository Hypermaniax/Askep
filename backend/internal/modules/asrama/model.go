package asrama

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

const (
	JenisPutra = "putra"
	JenisPutri = "putri"

	PeriodeBulanan    = "bulanan"
	PeriodeTriwulanan = "triwulanan"
	PeriodeSemesteran = "semesteran"
	PeriodeTahunan    = "tahunan"
)

type StringList []string

func (s StringList) Value() (driver.Value, error) {
	if s == nil {
		return "[]", nil
	}
	encoded, err := json.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("marshal dokumen wajib: %w", err)
	}
	return string(encoded), nil
}

func (s *StringList) Scan(value any) error {
	if value == nil {
		*s = StringList{}
		return nil
	}
	var raw []byte
	switch typed := value.(type) {
	case []byte:
		raw = typed
	case string:
		raw = []byte(typed)
	default:
		return fmt.Errorf("scan dokumen wajib: tipe %T tidak didukung", value)
	}
	if len(raw) == 0 {
		*s = StringList{}
		return nil
	}
	return json.Unmarshal(raw, s)
}

type Asrama struct {
	ID                 uuid.UUID  `gorm:"type:uuid;primaryKey"`
	Nama               string     `gorm:"size:120;not null"`
	Jenis              string     `gorm:"size:10;not null"`
	Alamat             string     `gorm:"type:text"`
	AturanKeanggotaan  string     `gorm:"type:text"`
	IuranNominal       int64      `gorm:"not null;default:0"`
	PeriodeTagihan     string     `gorm:"size:20;not null;default:bulanan"`
	TanggalJatuhTempo  int        `gorm:"not null;default:1"`
	SyaratAsalDaerah   *string    `gorm:"size:100"`
	WajibStatusPelajar bool       `gorm:"not null;default:true"`
	DokumenWajib       StringList `gorm:"type:jsonb"`
	PendaftaranDibuka  bool       `gorm:"not null;default:true"`
	IsActive           bool       `gorm:"not null;default:true"`
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (Asrama) TableName() string {
	return "asramas"
}
