package auth

import (
	"sync"
	"time"
)

const (
	defaultLoginAttempts = 5
	defaultLoginWindow   = time.Minute
	limiterCleanupLimit  = 10000
)

type loginAttempt struct {
	count       int
	windowStart time.Time
}

type loginLimiter struct {
	mu      sync.Mutex
	max     int
	window  time.Duration
	now     func() time.Time
	entries map[string]loginAttempt
}

func newLoginLimiter(max int, window time.Duration, now func() time.Time) *loginLimiter {
	return &loginLimiter{
		max:     max,
		window:  window,
		now:     now,
		entries: make(map[string]loginAttempt),
	}
}

func (l *loginLimiter) allow(key string) (bool, time.Duration) {
	if l == nil || l.max <= 0 {
		return true, 0
	}

	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.entries) > limiterCleanupLimit {
		l.cleanup(now)
	}

	attempt, exists := l.entries[key]
	if !exists || now.Sub(attempt.windowStart) >= l.window {
		attempt = loginAttempt{windowStart: now}
	}
	if attempt.count >= l.max {
		retryAfter := l.window - now.Sub(attempt.windowStart)
		if retryAfter < 0 {
			retryAfter = 0
		}
		l.entries[key] = attempt
		return false, retryAfter
	}

	attempt.count++
	l.entries[key] = attempt
	return true, 0
}

func (l *loginLimiter) cleanup(now time.Time) {
	for key, attempt := range l.entries {
		if now.Sub(attempt.windowStart) >= l.window {
			delete(l.entries, key)
		}
	}
}
