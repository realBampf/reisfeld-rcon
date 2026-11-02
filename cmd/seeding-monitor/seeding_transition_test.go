package main

import "testing"

func TestSeedingTransition(t *testing.T) {
	var s SeedingTransition

	tests := []struct {
		players int
		want    bool
	}{
		{39, false},
		{40, true},
		{41, false},
		{40, false},
		{39, false},
		{40, true},
		{40, false},
	}

	for _, tc := range tests {
		got := s.Update(tc.players, 40, true)
		if got != tc.want {
			t.Fatalf(
				"Spieler %d: Broadcast=%t, erwartet=%t",
				tc.players, got, tc.want,
			)
		}
	}

	// Beim Start mit 40 Spielern keine Meldung.
	var startup SeedingTransition
	if startup.Update(40, 40, true) {
		t.Fatal("Unerwuenschter Broadcast beim Start")
	}

	// Ein Kartenwechsel darf keine Seeding-Ende-Meldung ausloesen.
	var mapChange SeedingTransition
	mapChange.Update(20, 40, true)
	if mapChange.Update(20, 40, false) {
		t.Fatal("Unerwuenschter Broadcast beim Kartenwechsel")
	}
}
