package main

import "testing"

func TestLeadershipRoles(t *testing.T) {
	tests := []struct {
		name string
		role int
		want bool
	}{
		{"SpÃ¤her", 4, true},
		{"Infanterie-Squadlead", 9, true},
		{"Panzerkommandant", 12, true},
		{"MÃ¶rsertruppfÃ¼hrer", 14, true},
		{"Heli-Fuehrung", 17, true},
		{"Commander", 20, false},
		{"Normaler Soldat", 1, false},
		{"Unbekannte Rolle", 99, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isLeadershipRole(tt.role)
			if got != tt.want {
				t.Errorf("role=%d: got %v, want %v",
					tt.role, got, tt.want)
			}
		})
	}
}
