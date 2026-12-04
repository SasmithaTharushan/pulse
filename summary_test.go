package main

import (
	"strings"
	"testing"
	"time"
)

func TestWeeklySummary(t *testing.T) {
	start := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	st := &Store{Series: map[string]*Series{"a": {Kind: "site", Label: "Shop", Days: []Day{{Date: "2026-03-07", OK: 3, N: 4}}}}}

	if got := st.weeklySummary(start); got != "" {
		t.Fatalf("first run should only start the clock, got %q", got)
	}
	if got := st.weeklySummary(start.AddDate(0, 0, 6)); got != "" {
		t.Fatalf("too early, got %q", got)
	}
	if got := st.weeklySummary(start.AddDate(0, 0, 7)); !strings.Contains(got, "Shop: 75.00% up") {
		t.Fatalf("unexpected summary %q", got)
	}
	if got := st.weeklySummary(start.AddDate(0, 0, 8)); got != "" {
		t.Fatalf("should wait another week, got %q", got)
	}
}
