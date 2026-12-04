package main

import (
	"testing"
	"time"
)

func TestUptimeWindows(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	s := &Series{}
	for i := 99; i >= 0; i-- {
		// Everything older than a week failed.
		s.count(Result{Time: now.AddDate(0, 0, -i), OK: i < 7})
	}
	if len(s.Days) != keepDays {
		t.Fatalf("kept %d days", len(s.Days))
	}
	if got, want := s.uptimeSummary(now), "7d 100.00% · 30d 23.33% · 90d 7.78%"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestUptimeShortHistory(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	s := &Series{}
	s.count(Result{Time: now, OK: true})
	s.count(Result{Time: now, OK: false})
	if got := s.uptimeSummary(now); got != "7d 50.00%" {
		t.Fatalf("got %q", got)
	}
}

func TestSiteStatusLabel(t *testing.T) {
	cases := []struct {
		r    Result
		want string
	}{{Result{OK: true, Value: 200}, "Up"}, {Result{OK: true, Value: slowMs + 1}, "Slow"}, {Result{}, "Down"}}
	for _, c := range cases {
		if got := siteStatus(c.r); got != c.want {
			t.Errorf("%+v: got %s, want %s", c.r, got, c.want)
		}
	}
}
