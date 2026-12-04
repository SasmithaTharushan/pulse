package main

import (
	"fmt"
	"strings"
	"time"
)

// maxIncidents is how many outages a card lists.
const maxIncidents = 5

// incidents describes runs of failed checks in the stored history, newest first.
func (s *Series) incidents() []string {
	const layout = "2 Jan 15:04 UTC"
	var out []string
	var start time.Time
	var failed int
	for _, r := range s.Results {
		if !r.OK {
			if failed == 0 {
				start = r.Time.UTC()
			}
			failed++
			continue
		}
		if failed > 0 {
			out = append(out, fmt.Sprintf("%s: recovered after %s", start.Format(layout), r.Time.Sub(start).Round(time.Minute)))
			failed = 0
		}
	}
	if failed > 0 {
		out = append(out, fmt.Sprintf("%s: still down (%d failed checks)", start.Format(layout), failed))
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	if len(out) > maxIncidents {
		out = out[:maxIncidents]
	}
	return out
}

// pageName is the file name of one site's own status page.
func pageName(id string) string {
	slug := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return r
		}
		return '-'
	}, strings.ToLower(id))
	return "status-" + strings.Trim(slug, "-") + ".html"
}
