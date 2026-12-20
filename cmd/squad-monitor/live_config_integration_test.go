package main

import (
	"testing"
	"time"
)

func TestConfiguredEscalation(t *testing.T) {
	cfg := SquadLiveConfig{
		FirstReminder:   1,
		WarningInterval: 2,
		PunishAfter:     5,
	}

	var state SquadState
	start := time.Now()

	tests := []struct {
		minute int
		want   SquadAction
	}{
		{0, ActionWarning},
		{1, ActionWarning},
		{2, ActionNone},
		{3, ActionWarning},
		{4, ActionNone},
		{5, ActionPunish},
		{6, ActionNone},
	}

	for _, tt := range tests {
		got := state.UpdateWithConfig(
			start.Add(time.Duration(tt.minute)*time.Minute),
			false,
			cfg,
		)
		if got != tt.want {
			t.Errorf("Minute %d: erwartet %q, erhalten %q",
				tt.minute, tt.want, got)
		}
	}
}

func TestConfiguredMembership(t *testing.T) {
	var membership SquadMembership
	start := time.Now()
	limit := 5 * time.Minute

	if membership.EligibleAfter("A", start, limit) {
		t.Fatal("Spieler A sofort strafberechtigt")
	}

	if membership.EligibleAfter("A", start.Add(4*time.Minute), limit) {
		t.Fatal("Spieler A zu früh strafberechtigt")
	}

	if !membership.EligibleAfter("A", start.Add(5*time.Minute), limit) {
		t.Fatal("Spieler A nach 5 Minuten nicht strafberechtigt")
	}

	membership.EligibleAfter("B", start.Add(4*time.Minute), limit)

	if membership.EligibleAfter("B", start.Add(5*time.Minute), limit) {
		t.Fatal("Spät beigetretener Spieler B zu früh strafberechtigt")
	}
}
