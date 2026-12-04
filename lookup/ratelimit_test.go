package lookup

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLimiterWindow(t *testing.T) {
	var l limiter
	now := time.Unix(1000, 0)
	for i := 0; i < ratePerWindow; i++ {
		if !l.allow("a", now) {
			t.Fatalf("request %d refused", i+1)
		}
	}
	if l.allow("a", now) {
		t.Fatal("request over the limit allowed")
	}
	if !l.allow("b", now) {
		t.Fatal("another client was blocked")
	}
	if !l.allow("a", now.Add(rateWindow)) {
		t.Fatal("new window still blocked")
	}
}

func TestServeReturns429(t *testing.T) {
	requests = limiter{}
	defer func() { requests = limiter{} }()
	ok := func(context.Context, *http.Request) (any, error) { return "ok", nil }
	var last *httptest.ResponseRecorder
	for i := 0; i <= ratePerWindow; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/check", nil)
		// A forged header must not give each request a fresh identity.
		req.Header.Set("X-Real-IP", time.Duration(i).String())
		last = httptest.NewRecorder()
		Serve(last, req, 1, ok)
	}
	if last.Code != http.StatusTooManyRequests || last.Header().Get("Retry-After") == "" {
		t.Fatalf("got %d, headers %v", last.Code, last.Header())
	}
}
