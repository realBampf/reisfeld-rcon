package main

import (
	"encoding/json"
	"github.com/Sledro/hllrcon/internal/monitorconfig"
	"github.com/Sledro/hllrcon/internal/testsupport"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunningSeedingMonitorReadsPanelChanges(t *testing.T) {
	oldLimit, oldGrace, oldTolerance := playerLimit, gracePeriod, zoneTolerance
	defer func() { playerLimit, gracePeriod, zoneTolerance = oldLimit, oldGrace, oldTolerance }()
	t.Setenv("MONITOR_CONFIG_DIR", t.TempDir())
	t.Setenv("SEEDING_CONFIG_PATH", "")
	t.Setenv("VIP_REWARD_DIR", "")
	t.Setenv("VIP_REWARD_ENGINE", "")
	path := filepath.Join(t.TempDir(), "status.json")
	t.Setenv("SEEDING_STATUS_PATH", path)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := testsupport.NewGameServer(listener)
	host, portText, _ := net.SplitHostPort(listener.Addr().String())
	port := listener.Addr().(*net.TCPAddr).Port
	t.Setenv("RCON_HOST", host)
	t.Setenv("RCON_PORT", portText)
	done := make(chan struct{})
	go func() { monitor(Config{Host: host, Port: port, Password: "test", DryRun: true}); close(done) }()
	defer func() {
		server.Close()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("monitor did not stop")
		}
	}()
	wait := func(limit, grace int, state string) {
		t.Helper()
		deadline := time.Now().Add(8 * time.Second)
		for time.Now().Before(deadline) {
			data, _ := os.ReadFile(path)
			var s LiveStatus
			if json.Unmarshal(data, &s) == nil && s.PlayerLimit == limit && s.GraceSeconds == grace && (state == "" || s.State == state) {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("runtime did not apply %d/%d/%s", limit, grace, state)
	}
	wait(40, 10, "")
	cfg := monitorconfig.Defaults("seeding")
	cfg.PlayerLimit = 55
	cfg.GraceSeconds = 25
	cfg.Mode = "warn_only"
	cfg.SendWarnings = true
	data, _ := json.Marshal(cfg)
	if err = os.WriteFile(monitorconfig.Path("seeding"), data, 0600); err != nil {
		t.Fatal(err)
	}
	wait(55, 25, "")
	if applied, _ := monitorconfig.Applied("seeding", cfg, time.Now()); !applied {
		t.Fatal("no process acknowledgement")
	}
	text := configuredSeedingWarning(cfg, false)
	if !strings.Contains(text, "55") || !strings.Contains(text, "25 Sekunden") {
		t.Fatal(text)
	}
	cfg.Enabled = false
	data, _ = json.Marshal(cfg)
	_ = os.WriteFile(monitorconfig.Path("seeding"), data, 0600)
	wait(55, 25, "disabled")
}
