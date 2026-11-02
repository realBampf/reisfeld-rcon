package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"time"
)

type LiveWarning struct {
	PlayerName       string  `json:"playerName"`
	Team             int     `json:"team"`
	RemainingSeconds float64 `json:"remainingSeconds"`
	PunishmentDue    bool    `json:"punishmentDue"`
}

type LiveStatus struct {
	UpdatedAt      time.Time     `json:"updatedAt"`
	State          string        `json:"state"`
	MapID          string        `json:"mapId"`
	GameMode       string        `json:"gameMode"`
	PlayerCount    int           `json:"playerCount"`
	PlayerLimit    int           `json:"playerLimit"`
	GraceSeconds   int           `json:"graceSeconds"`
	ZoneTolerance  float64       `json:"zoneTolerance"`
	DryRun         bool          `json:"dryRun"`
	SendWarnings   bool          `json:"sendWarnings"`
	PunishEnabled  bool          `json:"punishEnabled"`
	ActiveWarnings []LiveWarning `json:"activeWarnings"`
}

func writeLiveStatus(status LiveStatus) {
	path := os.Getenv("SEEDING_STATUS_PATH")
	if path == "" {
		return
	}

	status.UpdatedAt = time.Now().UTC()

	data, err := json.MarshalIndent(status, "", "  ")
	if err != nil {
		log.Printf("[STATUS] JSON-Fehler: %v", err)
		return
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0750); err != nil {
		log.Printf("[STATUS] Verzeichnisfehler: %v", err)
		return
	}

	file, err := os.CreateTemp(dir, ".seeding-*.tmp")
	if err != nil {
		log.Printf("[STATUS] Dateifehler: %v", err)
		return
	}

	defer os.Remove(file.Name())

	if _, err := file.Write(data); err != nil {
		file.Close()
		log.Printf("[STATUS] Schreibfehler: %v", err)
		return
	}

	if err := file.Close(); err != nil {
		log.Printf("[STATUS] Dateischliessfehler: %v", err)
		return
	}

	if err := os.Rename(file.Name(), path); err != nil {
		log.Printf("[STATUS] Aktualisierungsfehler: %v", err)
	}
}
