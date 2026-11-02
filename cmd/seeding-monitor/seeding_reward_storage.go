package main

import (
	"fmt"
	"path/filepath"
)

// NewPersistentRewardController initialisiert die Reward-Verwaltung.
// Echte Vergaben sind standardmaessig deaktiviert.
func NewPersistentRewardController(
	client RewardRCON,
	directory string,
) (*RewardGrantController, error) {

	if client == nil || directory == "" {
		return nil, fmt.Errorf("RCON-Client oder Speicherpfad fehlt")
	}

	protected, err := LoadPermanentVIPProtection(
		filepath.Join(directory, "permanent-vips.json"),
	)
	if err != nil {
		return nil, fmt.Errorf("VIP-Schutzliste: %w", err)
	}

	databasePath := filepath.Join(directory, "rewards.json")
	journalPath := filepath.Join(directory, "journal.json")

	database, err := LoadVIPRewardDatabase(databasePath)
	if err != nil {
		return nil, fmt.Errorf("Reward-Datenbank: %w", err)
	}

	journal, err := LoadVIPGrantJournal(journalPath)
	if err != nil {
		return nil, fmt.Errorf("Reward-Journal: %w", err)
	}

	return &RewardGrantController{
		EnableGrants:   false,
		PermanentVIPs:  protected,
		Client:         client,
		Database:       &database,
		Journal:        &journal,
		DatabasePath:   databasePath,
		JournalPath:    journalPath,
		ProtectionPath: filepath.Join(directory, "permanent-vips.json"),
	}, nil
}
