package main

import "testing"

func TestEffectiveSeedingMode(t *testing.T) {
	settings := SeedingSettings{
		Enabled:       true,
		Mode:          "live",
		SendWarnings:  true,
		PunishEnabled: true,
	}

	tests := []struct {
		name       string
		verified   bool
		dryRun     bool
		authorized bool
		wantPunish bool
	}{
		{"Alles freigegeben", true, false, true, true},
		{"Dry Run aktiv", true, true, true, false},
		{"Keine Freigabe", true, false, false, false},
		{"Karte unverifiziert", false, false, true, false},
		{"Alle Sperren aktiv", false, true, false, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := resolveEffectiveSeedingMode(
				settings,
				tc.verified,
				tc.dryRun,
				tc.authorized,
			)

			if result.CanPunish != tc.wantPunish {
				t.Fatalf(
					"CanPunish = %t, erwartet %t",
					result.CanPunish,
					tc.wantPunish,
				)
			}
		})
	}
}
