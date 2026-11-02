package seeding

import "testing"

func TestIsRedeployed(t *testing.T) {
	tests := []struct {
		name    string
		x, y, z float64
		want    bool
	}{
		{"Redeploy", 0, 0, 0, true},
		{"Lebendig", 94085, -46091, -1041, false},
		{"Erstspawn-Platzhalter", -93670, -51900, 589, false},
		{"Nur X und Y null", 0, 0, 100, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := Player{}
			p.WorldPosition.X = tt.x
			p.WorldPosition.Y = tt.y
			p.WorldPosition.Z = tt.z

			if got := IsRedeployed(p); got != tt.want {
				t.Fatalf("IsRedeployed() = %t, erwartet %t", got, tt.want)
			}
		})
	}
}
