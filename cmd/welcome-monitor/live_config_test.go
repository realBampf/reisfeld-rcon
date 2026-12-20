package main

import (
	"encoding/json"
	"github.com/Sledro/hllrcon/internal/monitorconfig"
	"github.com/Sledro/hllrcon/internal/testsupport"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

func TestRunningWelcomeUsesLivePanelMessageAndSeedingLimit(t *testing.T) {
	t.Setenv("MONITOR_CONFIG_DIR", t.TempDir())
	t.Setenv("SEEDING_CONFIG_PATH", "")
	t.Setenv("WELCOME_DRY_RUN", "false")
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
			t.Error("welcome did not stop")
		}
	}()
	write := func(name string, c monitorconfig.Config) {
		t.Helper()
		data, _ := json.Marshal(c)
		if err := os.WriteFile(monitorconfig.Path(name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	cfg := monitorconfig.Defaults("welcome")
	cfg.WelcomeDelay = 0
	cfg.ReminderEnabled = false
	cfg.Message = "Live welcome"
	seed := monitorconfig.Defaults("seeding")
	seed.PlayerLimit = 55
	write("seeding", seed)
	write("welcome", cfg)
	// Wait until the connected process has read the initial player list and config.
	deadline := time.Now().Add(12 * time.Second)
	for {
		if applied, _ := monitorconfig.Applied("welcome", cfg, time.Now()); applied {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("welcome did not load")
		}
		time.Sleep(50 * time.Millisecond)
	}
	cfg.Message = "Changed live welcome {playerLimit}"
	write("welcome", cfg)
	server.SetPlayers([]map[string]any{testsupport.DemoPlayer("demo-A", "A"), testsupport.DemoPlayer("demo-B", "B")})
	deadline = time.Now().Add(12 * time.Second)
	for time.Now().Before(deadline) {
		for _, message := range server.SentMessages() {
			text, _ := message["Message"].(string)
			if strings.Contains(text, "Changed live welcome 55") && !strings.Contains(text, "{playerLimit}") {
				return
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("new settings did not reach actual MessagePlayer command", server.SentMessages())
}
