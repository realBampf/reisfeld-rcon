package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadSeedingSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "seeding-config.json")
	fixture := `{"enabled":true,"playerLimit":40,"graceSeconds":10,"zoneTolerance":250,"mode":"live","sendWarnings":false,"punishEnabled":true}`
	if err := os.WriteFile(path, []byte(fixture), 0600); err != nil {
		t.Fatal(err)
	}

	settings, err := loadSeedingSettings(path)
	if err != nil {
		t.Fatalf("Konfiguration konnte nicht geladen werden: %v", err)
	}

	if !settings.Enabled || settings.PlayerLimit != 40 {
		t.Fatal("Seeding-Einstellungen nicht korrekt")
	}

	if settings.Mode != "live" || !settings.PunishEnabled {
		t.Fatal("Live-Modus mit Punishment wurde nicht erkannt")
	}

	if settings.GraceSeconds != 10 {
		t.Fatalf("Countdown falsch: %d", settings.GraceSeconds)
	}
}

func TestShippedSeedingDefaultsDoNotPunish(t *testing.T) {
	settings, err := loadSeedingSettings(filepath.Join("..", "..", "deploy", "defaults", "seeding.json"))
	if err != nil {
		t.Fatal(err)
	}
	if settings.Mode != "observe" || settings.PunishEnabled || settings.SendWarnings {
		t.Fatal("new installations must start in observation mode without game writes")
	}
}

func TestRejectInvalidSeedingSettings(t *testing.T) {
	tests := []struct {
		name string
		json string
	}{
		{
			name: "Ungueltiges Spielerlimit",
			json: `{"playerLimit":0,"graceSeconds":10,"mode":"live","punishEnabled":true}`,
		},
		{
			name: "Ungueltiger Countdown",
			json: `{"playerLimit":40,"graceSeconds":0,"mode":"live","punishEnabled":true}`,
		},
		{
			name: "Punishment ohne Live-Modus",
			json: `{"playerLimit":40,"graceSeconds":10,"mode":"warn_only","punishEnabled":true}`,
		},
		{
			name: "Live-Modus ohne Punishment",
			json: `{"playerLimit":40,"graceSeconds":10,"mode":"live","punishEnabled":false}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")

			if err := os.WriteFile(path, []byte(strings.TrimSpace(tc.json)), 0600); err != nil {
				t.Fatal(err)
			}

			if _, err := loadSeedingSettings(path); err == nil {
				t.Fatal("Ungueltige Konfiguration wurde akzeptiert")
			}
		})
	}
}
