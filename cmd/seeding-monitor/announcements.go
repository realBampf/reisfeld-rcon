package main

import (
	"fmt"
	"log"
	"time"

	"github.com/Sledro/hllrcon/rcon"
)

func seedingAnnouncementsEnabled(cfg Config) bool {
	if cfg.DryRun {
		return false
	}
	return !cfg.SettingsLoaded || (cfg.Settings.Mode != "off" && cfg.Settings.Mode != "observe")
}

// sendSeedingAnnouncement versendet eine Admin-Nachricht
// einzeln an alle aktuell verbundenen Spieler.
func sendSeedingAnnouncement(client *rcon.Client, message string) error {
	players, err := getPlayers(client)
	if err != nil {
		return fmt.Errorf("Spielerliste abrufen: %w", err)
	}

	seen := make(map[string]bool)
	success := 0
	failed := 0

	for _, p := range players {
		if p.ID == "" || seen[p.ID] {
			continue
		}
		seen[p.ID] = true

		if len(seen) > 1 {
			time.Sleep(300 * time.Millisecond)
		}

		err := execute(client, "MessagePlayer", map[string]string{
			"PlayerId": p.ID,
			"Message":  message,
		})

		if err != nil {
			failed++
			log.Printf("[ANNOUNCE] Zustellung an %s fehlgeschlagen: %v", p.Name, err)
			continue
		}

		success++
	}

	log.Printf("[ANNOUNCE] Versand: %d erfolgreich, %d fehlgeschlagen", success, failed)

	if failed > 0 {
		return fmt.Errorf("%d von %d Nachrichten fehlgeschlagen", failed, success+failed)
	}

	return nil
}
