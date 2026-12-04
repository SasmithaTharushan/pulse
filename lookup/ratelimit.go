package lookup

import (
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	ratePerWindow = 30
	rateWindow    = time.Minute
	maxClients    = 10000
)

// limiter counts requests per client in fixed windows. It lives in memory, so on
// serverless hosting each warm instance counts separately: it slows down a
// single noisy client but is not a global quota.
type limiter struct {
	mu      sync.Mutex
	started time.Time
	count   map[string]int
}

func (l *limiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.count == nil || now.Sub(l.started) >= rateWindow {
		l.started, l.count = now, map[string]int{}
	}
	if _, seen := l.count[key]; !seen && len(l.count) >= maxClients {
		return false
	}
	l.count[key]++
	return l.count[key] <= ratePerWindow
}

var requests limiter

// clientIP trusts the forwarding header only on Vercel, which overwrites it.
// Elsewhere a visitor could set it to dodge the limit.
func clientIP(r *http.Request) string {
	if os.Getenv("VERCEL") != "" {
		if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
			return ip
		}
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}
