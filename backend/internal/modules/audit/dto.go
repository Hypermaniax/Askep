package audit

import (
	"time"

	"github.com/google/uuid"
)

type Filter struct {
	From     string
	To       string
	UserID   string
	Aksi     string
	Entitas  string
	AsramaID string
	Page     int
	PageSize int
}

type Response struct {
	ID         uuid.UUID      `json:"id"`
	AsramaID   *uuid.UUID     `json:"asrama_id"`
	AsramaNama string         `json:"asrama_nama"`
	UserID     *uuid.UUID     `json:"user_id"`
	UserNama   string         `json:"user_nama"`
	Aksi       string         `json:"aksi"`
	Entitas    string         `json:"entitas"`
	EntitasID  *uuid.UUID     `json:"entitas_id"`
	Detail     map[string]any `json:"detail"`
	CreatedAt  time.Time      `json:"created_at"`
}

type ListMeta struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

type ListResponse struct {
	Items []Response `json:"items"`
	Meta  ListMeta   `json:"meta"`
}
