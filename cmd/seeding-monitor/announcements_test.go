package main

import "testing"

func TestAnnouncementWritesRequireLiveMode(t *testing.T) {
	for _, tc := range []struct {
		name string
		cfg  Config
		want bool
	}{
		{"dry-run legacy", Config{DryRun: true}, false},
		{"dry-run live settings", Config{DryRun: true, SettingsLoaded: true, Settings: SeedingSettings{Mode: "live"}}, false},
		{"observe", Config{SettingsLoaded: true, Settings: SeedingSettings{Mode: "observe"}}, false},
		{"off", Config{SettingsLoaded: true, Settings: SeedingSettings{Mode: "off"}}, false},
		{"warn-only live writes", Config{SettingsLoaded: true, Settings: SeedingSettings{Mode: "warn_only"}}, true},
		{"live", Config{SettingsLoaded: true, Settings: SeedingSettings{Mode: "live"}}, true},
		{"legacy live", Config{}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := seedingAnnouncementsEnabled(tc.cfg); got != tc.want {
				t.Fatalf("announcement writes=%v, want %v", got, tc.want)
			}
		})
	}
}
