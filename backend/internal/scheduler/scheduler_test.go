package scheduler

import (
	"context"
	"testing"
	"time"
)

func TestAddDailyRejectsNilJob(t *testing.T) {
	s := New(false, time.UTC)
	if err := s.AddDaily(nil); err == nil {
		t.Fatal("AddDaily(nil) harus gagal")
	}
	if err := s.AddDaily(func(context.Context) error { return nil }); err != nil {
		t.Fatalf("AddDaily job valid: %v", err)
	}
	if err := s.Stop(context.Background()); err != nil {
		t.Fatalf("Stop disabled: %v", err)
	}
}
