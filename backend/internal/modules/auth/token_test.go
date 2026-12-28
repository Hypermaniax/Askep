package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestTokenIssueAndParse(t *testing.T) {
	now := time.Date(2026, 12, 29, 3, 0, 0, 0, time.UTC)
	userID := uuid.New()
	sessionID := uuid.New()
	manager := NewTokenManager("secret-yang-cukup-panjang-untuk-test", time.Hour)

	token, expiresAt, err := manager.Issue(userID, sessionID, now)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	if !expiresAt.Equal(now.Add(time.Hour)) {
		t.Fatalf("expiresAt = %v, want %v", expiresAt, now.Add(time.Hour))
	}

	claims, err := manager.Parse(token, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if claims.UserID != userID || claims.SessionID != sessionID {
		t.Fatalf("claims = %+v", claims)
	}
}

func TestTokenRejectsExpired(t *testing.T) {
	now := time.Date(2026, 12, 29, 3, 0, 0, 0, time.UTC)
	manager := NewTokenManager("secret-yang-cukup-panjang-untuk-test", time.Hour)

	token, _, err := manager.Issue(uuid.New(), uuid.New(), now)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	if _, err := manager.Parse(token, now.Add(2*time.Hour)); err == nil {
		t.Fatal("token kedaluwarsa harus ditolak")
	}
}

func TestTokenRejectsTamperedAndWrongSecret(t *testing.T) {
	now := time.Date(2026, 12, 29, 3, 0, 0, 0, time.UTC)
	manager := NewTokenManager("secret-yang-cukup-panjang-untuk-test", time.Hour)
	token, _, err := manager.Issue(uuid.New(), uuid.New(), now)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	if _, err := manager.Parse(token+"x", now); err == nil {
		t.Fatal("token yang diubah harus ditolak")
	}

	other := NewTokenManager("secret-lain-yang-cukup-panjang-untuk-test", time.Hour)
	if _, err := other.Parse(token, now); err == nil {
		t.Fatal("token dengan secret berbeda harus ditolak")
	}
}
