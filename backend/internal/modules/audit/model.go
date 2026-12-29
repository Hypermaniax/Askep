package audit

import "errors"

const (
	defaultPage      = 1
	defaultPageSize  = 20
	maxPageSize      = 100
	dateLayout       = "2006-01-02"
	maxAksiLength    = 80
	maxEntitasLength = 60
)

var (
	ErrForbidden = errors.New("akses audit tidak diizinkan")
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string { return e.Message }
