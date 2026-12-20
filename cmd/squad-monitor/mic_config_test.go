package main

import (
	"encoding/json"
	"github.com/Sledro/hllrcon/internal/monitorconfig"
	"github.com/Sledro/hllrcon/internal/testsupport"
	"net"
	"os"
	"testing"
	"time"
)

func TestMicConfigLoadsWhileSquadleadDisabled(t *testing.T) {
	t.Setenv("MONITOR_CONFIG_DIR", t.TempDir())
	t.Setenv("SEEDING_CONFIG_PATH", "")
	t.Setenv("SQUAD_DRY_RUN", "true")
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := testsupport.NewGameServer(listener)
	host, port, _ := net.SplitHostPort(listener.Addr().String())
	t.Setenv("RCON_HOST", host)
	t.Setenv("RCON_PORT", port)
	t.Setenv("RCON_PASSWORD", "test")
	done := make(chan error, 1)
	go func() { done <- run() }()
	defer func() {
		server.Close()
		select {
		case <-done:
		case <-time.After(7 * time.Second):
			t.Error("squad did not stop")
		}
	}()
	mic := monitorconfig.Defaults("mic")
	mic.FirstReminder = 2
	mic.RepeatInterval = 3
	mic.Message = "Live mic text"
	data, _ := json.Marshal(mic)
	if err = os.WriteFile(monitorconfig.Path("mic"), data, 0600); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(12 * time.Second)
	for time.Now().Before(deadline) {
		applied, _ := monitorconfig.Applied("mic", mic, time.Now())
		squad, _ := monitorconfig.Load("squadlead")
		if applied && !squad.Enabled {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("independent mic configuration not acknowledged")
}
