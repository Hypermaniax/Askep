package pengguna

import (
	"time"

	"github.com/google/uuid"
)

type CreateRequest struct {
	Nama          string `json:"nama" binding:"required,max=120"`
	Email         string `json:"email" binding:"required,max=160"`
	NoHP          string `json:"no_hp" binding:"max=30"`
	JenisKelamin  string `json:"jenis_kelamin"`
	AsalDaerah    string `json:"asal_daerah"`
	StatusPelajar string `json:"status_pelajar"`
}

type Filter struct {
	Q        string
	IsActive *bool
	AsramaID string
	RoleID   string
	Page     int
	PerPage  int
}

type MembershipResponse struct {
	AsramaID   *uuid.UUID `json:"asrama_id"`
	AsramaNama string     `json:"asrama_nama"`
	RoleID     uuid.UUID  `json:"role_id"`
	RoleNama   string     `json:"role_nama"`
	RoleSlug   string     `json:"role_slug"`
}

type Response struct {
	ID            uuid.UUID            `json:"id"`
	Nama          string               `json:"nama"`
	Email         string               `json:"email"`
	NoHP          string               `json:"no_hp"`
	JenisKelamin  string               `json:"jenis_kelamin"`
	AsalDaerah    string               `json:"asal_daerah"`
	StatusPelajar string               `json:"status_pelajar"`
	IsActive      bool                 `json:"is_active"`
	IsSuperAdmin  bool                 `json:"is_super_admin"`
	Keanggotaan   []MembershipResponse `json:"keanggotaan"`
	CreatedAt     time.Time            `json:"created_at"`
	UpdatedAt     time.Time            `json:"updated_at"`
}

type CreateResponse struct {
	Response
	PasswordSementara string `json:"password_sementara"`
}

type ResetPasswordResponse struct {
	ID                uuid.UUID `json:"id"`
	PasswordSementara string    `json:"password_sementara"`
	RevokedSessions   int64     `json:"revoked_sessions"`
}

type RevokeSessionsResponse struct {
	ID              uuid.UUID `json:"id"`
	RevokedSessions int64     `json:"revoked_sessions"`
}

type ListMeta struct {
	Page    int   `json:"page"`
	PerPage int   `json:"per_page"`
	Total   int64 `json:"total"`
}

type ListResponse struct {
	Items []Response `json:"items"`
	Meta  ListMeta   `json:"meta"`
}
