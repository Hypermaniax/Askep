package auth

import (
	"testing"
	"time"
)

func TestLoginLimiterBlocksAfterMaxAttempts(t *testing.T) {
	now := time.Date(2026, 12, 29, 3, 0, 0, 0, time.UTC)
	limiter := newLoginLimiter(2, time.Minute, func() time.Time { return now })

	if allowed, _ := limiter.allow("ip|email"); !allowed {
		t.Fatal("percobaan pertama harus diizinkan")
	}
	if allowed, _ := limiter.allow("ip|email"); !allowed {
		t.Fatal("percobaan kedua harus diizinkan")
	}
	allowed, retryAfter := limiter.allow("ip|email")
	if allowed {
		t.Fatal("percobaan ketiga harus diblokir")
	}
	if retryAfter <= 0 || retryAfter > time.Minute {
		t.Fatalf("retryAfter = %v", retryAfter)
	}
}

func TestLoginLimiterUsesSeparateKeysAndResetsWindow(t *testing.T) {
	now := time.Date(2026, 12, 29, 3, 0, 0, 0, time.UTC)
	limiter := newLoginLimiter(1, time.Minute, func() time.Time { return now })

	if allowed, _ := limiter.allow("ip-a|email"); !allowed {
		t.Fatal("percobaan pertama harus diizinkan")
	}
	if allowed, _ := limiter.allow("ip-b|email"); !allowed {
		t.Fatal("key berbeda harus punya kuota sendiri")
	}
	if allowed, _ := limiter.allow("ip-a|email"); allowed {
		t.Fatal("key yang sama harus diblokir")
	}

	now = now.Add(time.Minute)
	if allowed, _ := limiter.allow("ip-a|email"); !allowed {
		t.Fatal("setelah window berakhir harus diizinkan lagi")
	}
}
