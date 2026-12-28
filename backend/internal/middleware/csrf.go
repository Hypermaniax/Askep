package middleware

import (
	"net/http"
	"net/url"
	"strings"

	"askep/backend/internal/httpx"
	"github.com/gin-gonic/gin"
)

func CSRF(allowedOrigin string) gin.HandlerFunc {
	allowed := parseOrigin(allowedOrigin)
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}

		if origin := strings.TrimSpace(c.GetHeader("Origin")); origin != "" {
			if !sameOrigin(origin, allowed) {
				httpx.AbortError(c, http.StatusForbidden, "FORBIDDEN", "Origin permintaan tidak diizinkan.", nil)
				return
			}
			c.Next()
			return
		}

		if referer := strings.TrimSpace(c.GetHeader("Referer")); referer != "" {
			parsed, err := url.Parse(referer)
			if err != nil || allowed == nil || parsed.Scheme != allowed.Scheme || parsed.Host != allowed.Host {
				httpx.AbortError(c, http.StatusForbidden, "FORBIDDEN", "Origin permintaan tidak diizinkan.", nil)
				return
			}
			c.Next()
			return
		}

		c.Next()
	}
}

func parseOrigin(raw string) *url.URL {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil
	}
	return &url.URL{Scheme: parsed.Scheme, Host: parsed.Host}
}

func sameOrigin(raw string, allowed *url.URL) bool {
	if allowed == nil {
		return false
	}
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	return parsed.Scheme == allowed.Scheme && parsed.Host == allowed.Host
}
