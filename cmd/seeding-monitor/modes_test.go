package main

import "testing"

func TestSeedingModes(t *testing.T) {
	tests := []struct {
		name         string
		settings     SeedingSettings
		mapVerified  bool
		wantEnabled  bool
		wantWarnings bool
		wantPunish   bool
	}{
		{
			name: "Live auf verifizierter Karte",
			settings: SeedingSettings{
				Enabled: true, Mode: "live",
				SendWarnings: true, PunishEnabled: true,
			},
			mapVerified: true,
			wantEnabled: true, wantWarnings: true, wantPunish: true,
		},
		{
			name: "Live auf unverifizierter Karte",
			settings: SeedingSettings{
				Enabled: true, Mode: "live",
				SendWarnings: true, PunishEnabled: true,
			},
			mapVerified: false,
			wantEnabled: true, wantWarnings: true, wantPunish: false,
		},
		{
			name: "Warnmodus",
			settings: SeedingSettings{
				Enabled: true, Mode: "warn_only",
				SendWarnings: true, PunishEnabled: false,
			},
			mapVerified: true,
			wantEnabled: true, wantWarnings: true, wantPunish: false,
		},
		{
			name: "Beobachtungsmodus",
			settings: SeedingSettings{
				Enabled: true, Mode: "observe",
			},
			mapVerified: true,
			wantEnabled: true, wantWarnings: false, wantPunish: false,
		},
		{
			name: "Deaktiviert",
			settings: SeedingSettings{
				Enabled: false, Mode: "live",
				SendWarnings: true, PunishEnabled: true,
			},
			mapVerified: true,
			wantEnabled: false, wantWarnings: false, wantPunish: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := resolveSeedingMode(tc.settings, tc.mapVerified)

			if got.Enabled != tc.wantEnabled ||
				got.SendWarnings != tc.wantWarnings ||
				got.CanPunish != tc.wantPunish {
				t.Fatalf("Unerwarteter Modus: %+v", got)
			}
		})
	}
}
