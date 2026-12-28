package httpx

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type ErrorDetail struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ErrorBody struct {
	Code    string        `json:"code"`
	Message string        `json:"message"`
	Details []ErrorDetail `json:"details"`
}

type ErrorEnvelope struct {
	Error ErrorBody `json:"error"`
}

func WriteError(c *gin.Context, status int, code, message string, details []ErrorDetail) {
	c.JSON(status, ErrorEnvelope{
		Error: ErrorBody{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}

func AbortError(c *gin.Context, status int, code, message string, details []ErrorDetail) {
	WriteError(c, status, code, message, details)
	c.Abort()
}

func ValidationError(c *gin.Context, err error) bool {
	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return false
	}

	details := make([]ErrorDetail, 0, len(validationErrors))
	for _, fieldError := range validationErrors {
		details = append(details, ErrorDetail{
			Field:   fieldError.Field(),
			Message: validationMessage(fieldError),
		})
	}

	WriteError(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim tidak valid.", details)
	return true
}

func validationMessage(fieldError validator.FieldError) string {
	switch fieldError.Tag() {
	case "required":
		return fmt.Sprintf("%s wajib diisi.", fieldError.Field())
	case "email":
		return "Format email tidak valid."
	case "min":
		return fmt.Sprintf("%s minimal %s karakter.", fieldError.Field(), fieldError.Param())
	case "max":
		return fmt.Sprintf("%s maksimal %s karakter.", fieldError.Field(), fieldError.Param())
	case "oneof":
		return fmt.Sprintf("%s harus salah satu dari: %s.", fieldError.Field(), fieldError.Param())
	case "uuid":
		return fmt.Sprintf("%s harus berupa UUID yang valid.", fieldError.Field())
	case "url":
		return fmt.Sprintf("%s harus berupa URL yang valid.", fieldError.Field())
	default:
		return fmt.Sprintf("%s tidak valid.", fieldError.Field())
	}
}
