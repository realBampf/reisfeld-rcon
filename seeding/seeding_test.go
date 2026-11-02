package seeding

import "testing"

func TestViolatesSeeding(t *testing.T) {
	tests := []struct {
		name     string
		team     int
		x        float64
		expected bool
	}{
		{"Blau in der Mitte", 1, 0, false},
		{"Blau im Feindgebiet", 1, 25000, true},
		{"Blau im eigenen Gebiet", 1, -50000, false},
		{"Rot in der Mitte", 6, 0, false},
		{"Rot im Feindgebiet", 6, -25000, true},
		{"Rot im eigenen Gebiet", 6, 50000, false},
		{"Unbekanntes Team", 0, 25000, false},
	}

	zone := Zone{MinX: -20000, MaxX: 20000}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Player{Team: tt.team}
			p.WorldPosition.X = tt.x

			result := ViolatesSeeding(p, zone)

			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}
