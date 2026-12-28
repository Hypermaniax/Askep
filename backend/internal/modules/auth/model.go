package auth

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	Nama          string    `gorm:"size:120;not null"`
	Email         string    `gorm:"size:160;not null;uniqueIndex"`
	PasswordHash  string    `gorm:"size:255;not null"`
	NoHP          string    `gorm:"size:30"`
	JenisKelamin  string    `gorm:"size:1"`
	AsalDaerah    string    `gorm:"size:100"`
	StatusPelajar string    `gorm:"size:20;not null;default:lainnya"`
	IsActive      bool      `gorm:"not null;default:true"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (User) TableName() string {
	return "users"
}

type Session struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID  `gorm:"type:uuid;not null;index"`
	User      *User      `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	ExpiresAt time.Time  `gorm:"not null;index"`
	RevokedAt *time.Time `gorm:"index"`
	CreatedAt time.Time
}

func (Session) TableName() string {
	return "sessions"
}
