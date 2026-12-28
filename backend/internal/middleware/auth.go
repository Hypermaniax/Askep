package middleware

import (
	"errors"
	"log/slog"
	"net/http"

	"askep/backend/internal/httpx"
	"github.com/gin-gonic/gin"
)

const authErrorLogMessage = "permintaan tidak dapat diautentikasi"

func Auth(authenticator Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(SessionCookieName)
		if err != nil || token == "" {
			httpx.AbortError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
			return
		}

		principal, err := authenticator.Authenticate(c.Request.Context(), token)
		if err != nil {
			if errors.Is(err, ErrUnauthenticated) {
				httpx.AbortError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
				return
			}
			slog.Error(authErrorLogMessage)
			httpx.AbortError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server.", nil)
			return
		}

		SetPrincipal(c, principal)
		c.Next()
	}
}
