package main

import (
	"testing"
	"time"
)

func TestSquadEscalation(t *testing.T) {
	var state SquadState
	start := time.Date(2026, 10, 15, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		offset time.Duration
		leader bool
		want   SquadAction
	}{
		{0, false, ActionWarning},
		{4 * time.Minute, false, ActionNone},
		{5 * time.Minute, false, ActionWarning},
		{6 * time.Minute, false, ActionWarning},
		{7 * time.Minute, false, ActionWarning},
		{8 * time.Minute, false, ActionWarning},
		{9 * time.Minute, false, ActionWarning},
		{10 * time.Minute, false, ActionPunish},
		{11 * time.Minute, false, ActionNone},
		{12 * time.Minute, true, ActionNone},
		{13 * time.Minute, false, ActionWarning},
	}

	for _, tt := range tests {
		got := state.Update(start.Add(tt.offset), tt.leader)
		if got != tt.want {
			t.Errorf("Minute %.0f: erwartet %q, erhalten %q",
				tt.offset.Minutes(), tt.want, got)
		}
	}
}
