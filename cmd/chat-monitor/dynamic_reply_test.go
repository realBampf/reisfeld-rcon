package main

import (
	"encoding/json"
	"github.com/Sledro/hllrcon/internal/monitorconfig"
	"os"
	"strings"
	"testing"
)

func TestSeedReplyUsesPanelLimitAndDisable(t *testing.T) {
	t.Setenv("MONITOR_CONFIG_DIR", t.TempDir())
	t.Setenv("SEEDING_CONFIG_PATH", "")
	cfg := monitorconfig.Defaults("seeding")
	cfg.PlayerLimit = 55
	write := func() {
		data, _ := json.Marshal(cfg)
		if err := os.WriteFile(monitorconfig.Path("seeding"), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write()
	for _, text := range []string{"SEEDING\n{seedingRules}", "SEEDING\nBis 40 Spieler nur um den mittleren Punkt kaempfen.\nFeindliche Sektoren nicht betreten."} {
		result := renderConfiguredReply("seed", text)
		if !strings.Contains(result, "55") || strings.Contains(result, "40 Spieler") {
			t.Fatal(result)
		}
	}
	cfg.Enabled = false
	write()
	if result := renderConfiguredReply("seed", "{seedingRules}"); !strings.Contains(result, "disabled") {
		t.Fatal(result)
	}
}
