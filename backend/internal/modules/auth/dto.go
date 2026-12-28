package auth

import (
	"time"

	"github.com/google/uuid"
)

type RegisterRequest struct {
	Nama          string `json:"nama" binding:"required,min=1,max=120"`
	Email         string `json:"email" binding:"required,email,max=160"`
	Password      string `json:"password" binding:"required,min=8,max=128"`
	NoHP          string `json:"no_hp" binding:"omitempty,max=30"`
	JenisKelamin  string `json:"jenis_kelamin" binding:"omitempty,oneof=L P"`
	AsalDaerah    string `json:"asal_daerah" binding:"omitempty,max=100"`
	StatusPelajar string `json:"status_pelajar" binding:"omitempty,oneof=pelajar mahasiswa lainnya"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email,max=160"`
	Password string `json:"password" binding:"required,max=128"`
}

type UpdateProfileRequest struct {
	Nama          *string `json:"nama" binding:"omitempty,min=1,max=120"`
	NoHP          *string `json:"no_hp" binding:"omitempty,max=30"`
	JenisKelamin  *string `json:"jenis_kelamin" binding:"omitempty,oneof=L P"`
	AsalDaerah    *string `json:"asal_daerah" binding:"omitempty,max=100"`
	StatusPelajar *string `json:"status_pelajar" binding:"omitempty,oneof=pelajar mahasiswa lainnya"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required,max=128"`
	NewPassword     string `json:"new_password" binding:"required,min=8,max=128"`
}

type UserResponse struct {
	ID            uuid.UUID `json:"id"`
	Nama          string    `json:"nama"`
	Email         string    `json:"email"`
	NoHP          string    `json:"no_hp"`
	JenisKelamin  string    `json:"jenis_kelamin"`
	AsalDaerah    string    `json:"asal_daerah"`
	StatusPelajar string    `json:"status_pelajar"`
	IsActive      bool      `json:"is_active"`
	IsSuperAdmin  bool      `json:"is_super_admin"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func toUserResponse(user *User, isSuperAdmin bool) UserResponse {
	return UserResponse{
		ID:            user.ID,
		Nama:          user.Nama,
		Email:         user.Email,
		NoHP:          user.NoHP,
		JenisKelamin:  user.JenisKelamin,
		AsalDaerah:    user.AsalDaerah,
		StatusPelajar: user.StatusPelajar,
		IsActive:      user.IsActive,
		IsSuperAdmin:  isSuperAdmin,
		CreatedAt:     user.CreatedAt,
		UpdatedAt:     user.UpdatedAt,
	}
}
