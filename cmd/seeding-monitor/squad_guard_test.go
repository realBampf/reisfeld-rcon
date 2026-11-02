package main

import (
	"testing"

	"github.com/Sledro/hllrcon/seeding"
)

func TestPlayerHasSquad(t *testing.T) {
	tests := []struct {
		name     string
		platoon  string
		index    int
		expected bool
	}{
		{"Deployment ohne Squad", "", -1, false},
		{"Spieler mit Squad", "Able", 0, true},
		{"Squadindex ohne Namen", "", 1, false},
		{"Squadname ohne Index", "Baker", -1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := seeding.Player{
				Platoon:      tt.platoon,
				PlatoonIndex: tt.index,
			}

			if got := playerHasSquad(p); got != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, got)
			}
		})
	}
}

func TestCommanderSquadGuard(t *testing.T) {
	tests := []struct {
		name     string
		role     int
		platoon  string
		expected bool
	}{
		{"Commander ohne Squad", 20, "", true},
		{"Commander mit Squad", 20, "Able", true},
		{"Infanterist ohne Squad", 0, "", false},
		{"Infanterist mit Squad", 0, "Able", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := seeding.Player{
				Role:    tt.role,
				Platoon: tt.platoon,
			}

			if got := playerHasSquad(p); got != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, got)
			}
		})
	}
}
