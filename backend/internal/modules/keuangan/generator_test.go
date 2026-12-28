package keuangan

import (
	"testing"
	"time"
)

func TestPeriodFor(t *testing.T) {
	loc := time.FixedZone("WIB", 7*60*60)
	cases := []struct {
		name     string
		now      time.Time
		periode  string
		expected string
	}{
		{"bulanan desember", time.Date(2026, 12, 15, 10, 0, 0, 0, loc), "bulanan", "2026-12"},
		{"bulanan januari", time.Date(2027, 1, 1, 0, 5, 0, 0, loc), "bulanan", "2027-01"},
		{"triwulanan q1", time.Date(2026, 2, 20, 8, 0, 0, 0, loc), "triwulanan", "2026-Q1"},
		{"triwulanan q4", time.Date(2026, 11, 1, 8, 0, 0, 0, loc), "triwulanan", "2026-Q4"},
		{"semesteran s1", time.Date(2026, 6, 30, 23, 59, 0, 0, loc), "semesteran", "2026-S1"},
		{"semesteran s2", time.Date(2026, 7, 1, 0, 0, 0, 0, loc), "semesteran", "2026-S2"},
		{"tahunan", time.Date(2026, 12, 31, 23, 0, 0, 0, loc), "tahunan", "2026"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := periodFor(tc.now, tc.periode); got != tc.expected {
				t.Fatalf("periodFor(%s) = %q, want %q", tc.periode, got, tc.expected)
			}
		})
	}
}

func TestDueDateClampsDay(t *testing.T) {
	loc := time.FixedZone("WIB", 7*60*60)
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, loc)
	if got := dueDate(now, 0, loc).Format("2006-01-02"); got != "2026-12-01" {
		t.Fatalf("dueDate(0) = %s", got)
	}
	if got := dueDate(now, 40, loc).Format("2006-01-02"); got != "2026-12-28" {
		t.Fatalf("dueDate(40) = %s", got)
	}
	if got := dueDate(now, 10, loc).Format("2006-01-02"); got != "2026-12-10" {
		t.Fatalf("dueDate(10) = %s", got)
	}
}
