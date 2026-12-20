package main

import (
	"strings"
	"testing"
)

func TestSquadMessageUsesConfiguredDeadlineAndEffectivePunishment(t *testing.T) {
	cfg := SquadLiveConfig{PunishAfter: 5, PunishEnabled: true, Message: "Assign a leader. Limit {punishAfter} min."}
	message := configuredSquadWarning(cfg, 3, false)
	if !strings.Contains(message, "Limit 5 min.") || !strings.Contains(message, "3 minute(s)") {
		t.Fatal(message)
	}
	cfg.PunishEnabled = false
	message = configuredSquadWarning(cfg, 3, false)
	if strings.Contains(message, "Punishment in") || !strings.Contains(message, "punishment disabled") {
		t.Fatal(message)
	}
}
