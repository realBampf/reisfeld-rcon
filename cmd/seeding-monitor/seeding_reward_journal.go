package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type VIPGrantIntent struct {
	PlayerID  string    `json:"player_id"`
	CreatedAt time.Time `json:"created_at"`
	Status    string    `json:"status"`
}

type VIPGrantJournal struct {
	Version int              `json:"version"`
	Intents []VIPGrantIntent `json:"intents"`
}

func NewVIPGrantJournal() VIPGrantJournal {
	return VIPGrantJournal{
		Version: 1,
		Intents: []VIPGrantIntent{},
	}
}

func (j *VIPGrantJournal) Prepare(playerID string, now time.Time) error {
	if playerID == "" {
		return errors.New("Spieler-ID fehlt")
	}

	for _, entry := range j.Intents {
		if entry.PlayerID == playerID {
			return errors.New("Vergabeauftrag existiert bereits")
		}
	}

	j.Intents = append(j.Intents, VIPGrantIntent{
		PlayerID:  playerID,
		CreatedAt: now.UTC(),
		Status:    "prepared",
	})

	return nil
}

func (j *VIPGrantJournal) MarkDispatching(playerID string) error {
	for i := range j.Intents {
		if j.Intents[i].PlayerID == playerID {
			if j.Intents[i].Status != "prepared" {
				return errors.New("Auftrag nicht im Vorbereitungsstatus")
			}

			j.Intents[i].Status = "dispatching"
			return nil
		}
	}

	return errors.New("Vergabeauftrag nicht gefunden")
}
func (j *VIPGrantJournal) Confirm(playerID string) error {
	for i := range j.Intents {
		if j.Intents[i].PlayerID == playerID {
			if j.Intents[i].Status != "dispatching" {
				return errors.New("Auftrag nicht im Vorbereitungsstatus")
			}
			j.Intents[i].Status = "confirmed"
			return nil
		}
	}
	return errors.New("Vergabeauftrag nicht gefunden")
}

func (j *VIPGrantJournal) Save(path string) error {
	data, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, ".vip-grants-*.tmp")
	if err != nil {
		return err
	}

	name := tmp.Name()
	defer os.Remove(name)

	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		return err
	}

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}

	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}

	if err := tmp.Close(); err != nil {
		return err
	}

	return os.Rename(name, path)
}

func LoadVIPGrantJournal(path string) (VIPGrantJournal, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return NewVIPGrantJournal(), nil
	}
	if err != nil {
		return VIPGrantJournal{}, err
	}

	var journal VIPGrantJournal
	if err := json.Unmarshal(data, &journal); err != nil {
		return VIPGrantJournal{}, err
	}

	if journal.Version != 1 || journal.Intents == nil {
		return VIPGrantJournal{}, errors.New("ungueltiges Vergabejournal")
	}

	seen := make(map[string]bool)
	for _, entry := range journal.Intents {
		if entry.PlayerID == "" ||
			entry.CreatedAt.IsZero() ||
			(entry.Status != "prepared" && entry.Status != "dispatching" && entry.Status != "confirmed") ||
			seen[entry.PlayerID] {
			return VIPGrantJournal{}, errors.New("ungueltiger Vergabeauftrag")
		}
		seen[entry.PlayerID] = true
	}

	return journal, nil
}
