package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNotifyTest(t *testing.T) {
	status := http.StatusNoContent
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
	}))
	defer srv.Close()
	t.Setenv("TELEGRAM_BOT_TOKEN", "")
	t.Setenv("DISCORD_WEBHOOK_URL", "")
	if NotifyTest(context.Background(), srv.Client()) == nil {
		t.Fatal("want error when nothing is configured")
	}
	t.Setenv("DISCORD_WEBHOOK_URL", srv.URL)
	if err := NotifyTest(context.Background(), srv.Client()); err != nil {
		t.Fatal(err)
	}
	status = http.StatusNotFound
	if NotifyTest(context.Background(), srv.Client()) == nil {
		t.Fatal("want error when the webhook rejects the message")
	}
}
