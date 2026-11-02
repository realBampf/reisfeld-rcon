package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestAdminReportSharedCooldown(t *testing.T) {
	var requests atomic.Int32
	var replies atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			w.WriteHeader(http.StatusNoContent)
		},
	))
	defer server.Close()

	monitor := NewChatMonitor(
		server.URL,
		func(ctx context.Context, id, message string) error {
			replies.Add(1)
			return nil
		},
	)

	ctx := context.Background()

	// Initialisierung ohne historische Chatbefehle.
	monitor.ProcessLogs(ctx, "")

	first := "[2:52 min (1792668764)] CHAT[Team][ExamplePlayer(Allies/00000000000000000000000000000001)]: !admin test"
	second := "[2:53 min (1792668765)] CHAT[Team][ExamplePlayer(Allies/00000000000000000000000000000001)]: !report test"

	monitor.ProcessLogs(ctx, first)
	monitor.ProcessLogs(ctx, second)

	if got := requests.Load(); got != 1 {
		t.Fatalf("Erwartet 1 Discord-Alarm, erhalten %d", got)
	}

	if got := replies.Load(); got != 1 {
		t.Fatalf("Erwartet 1 Ingame-Antwort, erhalten %d", got)
	}
}
