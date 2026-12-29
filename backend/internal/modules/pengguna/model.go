package pengguna

import "errors"

const (
	defaultPage          = 1
	defaultPerPage       = 20
	maxPerPage           = 100
	maxNamaLength        = 120
	maxEmailLength       = 160
	maxNoHPLength        = 30
	maxAsalLength        = 100
	statusPelajarDefault = "lainnya"
	auditEntityPengguna  = "pengguna"
)

var (
	ErrNotFound       = errors.New("pengguna tidak ditemukan")
	ErrEmailTaken     = errors.New("email sudah terdaftar")
	ErrLastSuperAdmin = errors.New("super admin aktif terakhir tidak dapat dinonaktifkan")
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Message }
