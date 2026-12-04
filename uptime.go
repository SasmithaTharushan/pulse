package main

import (
	"fmt"
	"strings"
	"time"
)

// keepDays is how many days of daily totals are stored per series.
const keepDays = 90

// Day is one day's check totals. Daily totals keep long-range uptime cheap:
// 90 small records instead of thousands of individual results.
type Day struct {
	Date string `json:"d"` // YYYY-MM-DD, UTC
	OK   int    `json:"ok"`
	N    int    `json:"n"`
}

func (s *Series) count(r Result) {
	date := r.Time.UTC().Format(time.DateOnly)
	if len(s.Days) == 0 || s.Days[len(s.Days)-1].Date != date {
		s.Days = append(s.Days, Day{Date: date})
	}
	d := &s.Days[len(s.Days)-1]
	d.N++
	if r.OK {
		d.OK++
	}
	if len(s.Days) > keepDays {
		s.Days = append([]Day(nil), s.Days[len(s.Days)-keepDays:]...)
	}
}

// uptime returns the share of successful checks over the last n days up to now.
func (s *Series) uptime(n int, now time.Time) (float64, bool) {
	from := now.UTC().AddDate(0, 0, -(n - 1)).Format(time.DateOnly)
	var ok, total int
	for _, d := range s.Days {
		if d.Date >= from {
			ok += d.OK
			total += d.N
		}
	}
	if total == 0 {
		return 0, false
	}
	return float64(ok) / float64(total) * 100, true
}

// uptimeSummary lists 7, 30 and 90 day uptime. A longer window appears only once
// there is history older than the shorter one, so figures are never repeated.
func (s *Series) uptimeSummary(now time.Time) string {
	var parts []string
	shorter := 0
	for _, n := range []int{7, 30, 90} {
		if shorter > 0 {
			edge := now.UTC().AddDate(0, 0, -(shorter - 1)).Format(time.DateOnly)
			if len(s.Days) == 0 || s.Days[0].Date >= edge {
				break
			}
		}
		if p, ok := s.uptime(n, now); ok {
			parts = append(parts, fmt.Sprintf("%dd %.2f%%", n, p))
		}
		shorter = n
	}
	return strings.Join(parts, " · ")
}
