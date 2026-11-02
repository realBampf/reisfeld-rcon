package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPersistentRewardController(t *testing.T) {
	dir := t.TempDir()

	protection := `{
        "version": 1,
        "type": "reisfeld-permanent-vip-protection",
        "protected_player_ids": ["CLANVIP"]
    }`

	err := os.WriteFile(
		filepath.Join(dir, "permanent-vips.json"),
		[]byte(protection),
		0600,
	)
	if err != nil {
		t.Fatal(err)
	}

	controller, err := NewPersistentRewardController(
		&fakeRewardRCON{},
		dir,
	)
	if err != nil {
		t.Fatal(err)
	}

	if controller.EnableGrants {
		t.Fatal("Echte VIP-Vergabe unerwartet aktiviert")
	}

	if !controller.PermanentVIPs["CLANVIP"] {
		t.Fatal("Permanenter VIP nicht geladen")
	}

	if controller.Database == nil || controller.Journal == nil {
		t.Fatal("Persistente Verwaltung unvollstaendig")
	}
}

func TestPersistentRewardControllerMissingProtection(t *testing.T) {
	_, err := NewPersistentRewardController(
		&fakeRewardRCON{},
		t.TempDir(),
	)

	if err == nil {
		t.Fatal("Fehlende VIP-Schutzliste wurde akzeptiert")
	}
}
