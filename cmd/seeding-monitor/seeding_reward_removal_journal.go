package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type VIPRemovalIntent struct {
	PlayerID  string    `json:"player_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}
type VIPRemovalJournal struct {
	Version int                `json:"version"`
	Intents []VIPRemovalIntent `json:"intents"`
}

func NewVIPRemovalJournal() VIPRemovalJournal {
	return VIPRemovalJournal{Version: 1, Intents: []VIPRemovalIntent{}}
}
func (j *VIPRemovalJournal) State(id string) string {
	for _, it := range j.Intents {
		if it.PlayerID == id {
			return it.Status
		}
	}
	return ""
}
func (j *VIPRemovalJournal) Set(id, status string, now time.Time) error {
	if id == "" || (status != "dispatching" && status != "confirmed") {
		return errors.New("ungueltiger Entfernungsauftrag")
	}
	for i := range j.Intents {
		if j.Intents[i].PlayerID == id {
			if j.Intents[i].Status == "confirmed" && status == "dispatching" {
				return errors.New("bereits bestaetigter Entfernungsauftrag")
			}
			j.Intents[i].Status = status
			return nil
		}
	}
	if status != "dispatching" && status != "confirmed" {
		return errors.New("ungueltiger Status")
	}
	j.Intents = append(j.Intents, VIPRemovalIntent{PlayerID: id, Status: status, CreatedAt: now.UTC()})
	return nil
}
func (j *VIPRemovalJournal) Save(path string) error {
	data, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".vip-removals-*.tmp")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if err = f.Chmod(0600); err != nil {
		f.Close()
		return err
	}
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}
func LoadVIPRemovalJournal(path string) (VIPRemovalJournal, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return NewVIPRemovalJournal(), nil
	}
	if err != nil {
		return VIPRemovalJournal{}, err
	}
	var j VIPRemovalJournal
	if err = json.Unmarshal(data, &j); err != nil {
		return VIPRemovalJournal{}, err
	}
	if j.Version != 1 || j.Intents == nil {
		return VIPRemovalJournal{}, errors.New("ungueltiges Entfernungsjournal")
	}
	seen := map[string]bool{}
	for _, it := range j.Intents {
		if it.PlayerID == "" || (it.Status != "dispatching" && it.Status != "confirmed") || it.CreatedAt.IsZero() || seen[it.PlayerID] {
			return VIPRemovalJournal{}, errors.New("ungueltiger Entfernungsauftrag")
		}
		seen[it.PlayerID] = true
	}
	return j, nil
}
