package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

const summaryEvery = 7 * 24 * time.Hour

// weeklySummary returns a report of 7 day site uptime once a week, or "" when
// none is due. The first run only starts the clock, so there is a week to report.
func (st *Store) weeklySummary(now time.Time) string {
	if st.LastSummary.IsZero() {
		st.LastSummary = now
		return ""
	}
	if now.Sub(st.LastSummary) < summaryEvery {
		return ""
	}
	var lines []string
	for _, s := range st.Series {
		if s.Kind != "site" {
			continue
		}
		if p, ok := s.uptime(7, now); ok {
			lines = append(lines, fmt.Sprintf("%s: %.2f%% up", s.Label, p))
		}
	}
	st.LastSummary = now
	if len(lines) == 0 {
		return ""
	}
	sort.Strings(lines)
	return "Weekly summary (last 7 days)\n" + strings.Join(lines, "\n")
}
