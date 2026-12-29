package middleware

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"askep/backend/internal/httpx"
	"github.com/gin-gonic/gin"
)

const (
	defaultPublicRateLimit  = 60
	defaultPublicRateWindow = time.Minute
	rateLimitCleanupLimit   = 10000
)

type rateLimitEntry struct {
	count int
	reset time.Time
}

type rateLimiter struct {
	mu      sync.Mutex
	entries map[string]*rateLimitEntry
	max     int
	window  time.Duration
	now     func() time.Time
}

func newRateLimiter(max int, window time.Duration) *rateLimiter {
	return &rateLimiter{
		entries: make(map[string]*rateLimitEntry),
		max:     max,
		window:  window,
		now:     time.Now,
	}
}

func (l *rateLimiter) allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.entries) > rateLimitCleanupLimit {
		for existingKey, entry := range l.entries {
			if !now.Before(entry.reset) {
				delete(l.entries, existingKey)
			}
		}
	}
	entry, exists := l.entries[key]
	if !exists || !now.Before(entry.reset) {
		l.entries[key] = &rateLimitEntry{count: 1, reset: now.Add(l.window)}
		return true, 0
	}
	if entry.count >= l.max {
		return false, entry.reset.Sub(now)
	}
	entry.count++
	return true, 0
}

func NewRateLimiter(max int, window time.Duration) gin.HandlerFunc {
	limiter := newRateLimiter(max, window)
	return func(c *gin.Context) {
		key := c.ClientIP()
		if key == "" {
			key = "unknown"
		}
		allowed, retryAfter := limiter.allow(key)
		if !allowed {
			seconds := int(math.Ceil(retryAfter.Seconds()))
			if seconds < 1 {
				seconds = 1
			}
			c.Header("Retry-After", strconv.Itoa(seconds))
			httpx.AbortError(c, http.StatusTooManyRequests, "RATE_LIMITED", "Terlalu banyak permintaan. Coba lagi nanti.", nil)
			return
		}
		c.Next()
	}
}

func PublicRateLimit() gin.HandlerFunc {
	return NewRateLimiter(defaultPublicRateLimit, defaultPublicRateWindow)
}
