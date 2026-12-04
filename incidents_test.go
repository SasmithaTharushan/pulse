package main

import (
	"strings"
	"testing"
	"time"
)

func TestIncidents(t *testing.T) {
	at := func(min int, ok bool) Result {
		return Result{Time: time.Date(2026, 12, 4, 10, min, 0, 0, time.UTC), OK: ok}
	}
	s := &Series{Results: []Result{at(0, true), at(15, false), at(30, false), at(45, true), at(50, false)}}
	got := s.incidents()
	if len(got) != 2 || !strings.Contains(got[0], "still down") || !strings.Contains(got[1], "recovered after 30m") {
		t.Fatalf("unexpected incidents: %q", got)
	}
}

func TestPageName(t *testing.T) {
	if got := pageName("site:https://Example.com/a"); strings.ContainsAny(got, "/:") || !strings.HasSuffix(got, ".html") {
		t.Fatalf("unsafe page name: %s", got)
	}
}
