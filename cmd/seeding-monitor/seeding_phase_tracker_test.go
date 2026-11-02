package main

import "testing"

func TestSeedingPhaseTracker(t *testing.T) {
	tests := []struct {
		name     string
		players  int
		expected SeedingEvent
	}{
		{"Start mit 39", 39, SeedingNoChange},
		{"40 Spieler - Seeding endet", 40, SeedingEnded},
		{"41 Spieler - keine Wiederholung", 41, SeedingNoChange},
		{"40 Spieler - weiterhin beendet", 40, SeedingNoChange},
		{"39 Spieler - Seeding beginnt", 39, SeedingStarted},
		{"38 Spieler - keine Wiederholung", 38, SeedingNoChange},
		{"40 Spieler - erneutes Ende", 40, SeedingEnded},
	}

	var tracker SeedingPhaseTracker

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tracker.Update(tt.players, 40, true)

			if got != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestSeedingPhaseTrackerReset(t *testing.T) {
	var tracker SeedingPhaseTracker

	tracker.Update(39, 40, true)
	tracker.Reset()

	if got := tracker.Update(40, 40, true); got != SeedingNoChange {
		t.Fatalf("Unerwuenschte Meldung nach Kartenwechsel: %q", got)
	}

	if got := tracker.Update(39, 40, true); got != SeedingStarted {
		t.Fatalf("Erwarteter Seeding-Neustart fehlt: %q", got)
	}
}

func TestSeedingPhaseTrackerUnapprovedMap(t *testing.T) {
	var tracker SeedingPhaseTracker

	tracker.Update(39, 40, true)

	if got := tracker.Update(40, 40, false); got != SeedingNoChange {
		t.Fatalf("Unerwuenschte Meldung auf nicht freigegebener Karte: %q", got)
	}

	if got := tracker.Update(40, 40, true); got != SeedingNoChange {
		t.Fatalf("Unerwuenschte Meldung bei erneuter Aktivierung: %q", got)
	}
}
