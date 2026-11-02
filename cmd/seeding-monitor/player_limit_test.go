package main

import "testing"

func TestSeedingPlayerLimit(t *testing.T) {
	limit := 40

	tests := []struct {
		players int
		paused  bool
	}{
		{0, false},
		{2, false},
		{39, false},
		{40, true},
		{41, true},
		{100, true},
	}

	for _, tc := range tests {
		got := tc.players >= limit

		if got != tc.paused {
			t.Errorf(
				"Spieler: %d, pausiert: %t, erwartet: %t",
				tc.players,
				got,
				tc.paused,
			)
		}
	}
}
