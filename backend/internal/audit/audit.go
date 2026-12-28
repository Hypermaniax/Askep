package audit

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	ActionLogin          = "auth.login"
	ActionLogout         = "auth.logout"
	ActionPasswordChange = "auth.password_change"
)

type JSONMap map[string]any

func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return "{}", nil
	}
	encoded, err := json.Marshal(j)
	if err != nil {
		return nil, fmt.Errorf("marshal audit detail: %w", err)
	}
	return string(encoded), nil
}

func (j *JSONMap) Scan(value any) error {
	if value == nil {
		*j = nil
		return nil
	}

	var raw []byte
	switch typed := value.(type) {
	case []byte:
		raw = typed
	case string:
		raw = []byte(typed)
	default:
		return fmt.Errorf("scan audit detail: tipe %T tidak didukung", value)
	}

	if len(raw) == 0 {
		*j = JSONMap{}
		return nil
	}
	return json.Unmarshal(raw, j)
}

type Log struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey"`
	AsramaID  *uuid.UUID `gorm:"type:uuid;index:idx_audit_logs_asrama_created,priority:1"`
	UserID    *uuid.UUID `gorm:"type:uuid;index:idx_audit_logs_user_created,priority:1"`
	Aksi      string     `gorm:"size:80;not null"`
	Entitas   string     `gorm:"size:60;not null"`
	EntitasID *uuid.UUID `gorm:"type:uuid"`
	Detail    JSONMap    `gorm:"type:jsonb;not null"`
	CreatedAt time.Time  `gorm:"index:idx_audit_logs_asrama_created,priority:2;index:idx_audit_logs_user_created,priority:2"`
}

func (Log) TableName() string {
	return "audit_logs"
}

type Event struct {
	AsramaID  *uuid.UUID
	UserID    *uuid.UUID
	Aksi      string
	Entitas   string
	EntitasID *uuid.UUID
	Detail    map[string]any
}

func Record(ctx context.Context, db *gorm.DB, event Event) error {
	if db == nil {
		return errors.New("audit: koneksi database nil")
	}
	if event.Aksi == "" || event.Entitas == "" {
		return errors.New("audit: aksi dan entitas wajib diisi")
	}

	detail := JSONMap(event.Detail)
	if detail == nil {
		detail = JSONMap{}
	}

	entry := Log{
		ID:        uuid.New(),
		AsramaID:  event.AsramaID,
		UserID:    event.UserID,
		Aksi:      event.Aksi,
		Entitas:   event.Entitas,
		EntitasID: event.EntitasID,
		Detail:    detail,
		CreatedAt: time.Now().UTC(),
	}

	if err := db.WithContext(ctx).Create(&entry).Error; err != nil {
		return fmt.Errorf("menulis audit log: %w", err)
	}
	return nil
}
