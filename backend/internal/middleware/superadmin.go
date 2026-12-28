package middleware

import (
	"net/http"

	"askep/backend/internal/httpx"
	"github.com/gin-gonic/gin"
)

func RequireSuperAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		principal, ok := PrincipalFromContext(c)
		if !ok {
			httpx.AbortError(c, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi tidak valid atau telah berakhir.", nil)
			return
		}
		if !principal.IsSuperAdmin {
			httpx.AbortError(c, http.StatusForbidden, "FORBIDDEN", "Aksi ini khusus Super Admin.", nil)
			return
		}
		c.Next()
	}
}
