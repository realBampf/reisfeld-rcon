package rewards

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func readOptional(path string, optional bool) ([]byte, error) {
	data, err := os.ReadFile(path)
	if optional && errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return data, err
}

// ImportLegacy never edits, repairs, truncates, or silently discards old files.
// A malformed source blocks only the reward subsystem and leaves the files intact.
func (s *Store) ImportLegacy(directory string) error {
	var imported string
	err := s.db.QueryRow("SELECT value FROM metadata WHERE key='legacy_import'").Scan(&imported)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	var database struct {
		Version int `json:"version"`
		Rewards []struct {
			PlayerID  string    `json:"player_id"`
			GrantedAt time.Time `json:"granted_at"`
			ExpiresAt time.Time `json:"expires_at"`
			Managed   bool      `json:"managed_by_rewards"`
			Protected bool      `json:"protect_from_removal"`
		} `json:"rewards"`
	}
	var journal struct {
		Version int `json:"version"`
		Intents []struct {
			PlayerID  string    `json:"player_id"`
			Status    string    `json:"status"`
			CreatedAt time.Time `json:"created_at"`
		} `json:"intents"`
	}
	var removals struct {
		Version int `json:"version"`
		Intents []struct {
			PlayerID  string    `json:"player_id"`
			Status    string    `json:"status"`
			CreatedAt time.Time `json:"created_at"`
		} `json:"intents"`
	}
	for _, file := range []struct {
		Name  string
		Value any
	}{{"rewards.json", &database}, {"journal.json", &journal}, {"removals.json", &removals}} {
		data, err := readOptional(filepath.Join(directory, file.Name), true)
		if err != nil {
			return err
		}
		if data == nil {
			continue
		}
		if err = json.Unmarshal(data, file.Value); err != nil {
			return fmt.Errorf("legacy %s: %w", file.Name, err)
		}
		var header struct {
			Version int `json:"version"`
		}
		_ = json.Unmarshal(data, &header)
		if header.Version != 1 {
			return fmt.Errorf("legacy %s: unsupported version", file.Name)
		}
		var fields map[string]json.RawMessage
		_ = json.Unmarshal(data, &fields)
		key := "intents"
		if file.Name == "rewards.json" {
			key = "rewards"
		}
		if value, ok := fields[key]; !ok || string(value) == "null" {
			return fmt.Errorf("legacy %s: list missing or null", file.Name)
		}
	}
	protection := map[string]bool{}
	protectionPath := filepath.Join(directory, "permanent-vips.json")
	if _, err := os.Stat(protectionPath); err == nil {
		protection, err = LoadProtection(protectionPath)
		if err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	states := map[string]string{}
	created := map[string]time.Time{}
	for _, intent := range journal.Intents {
		if !validID(intent.PlayerID) || intent.CreatedAt.IsZero() || states[intent.PlayerID] != "" || (intent.Status != "prepared" && intent.Status != "dispatching" && intent.Status != "confirmed") {
			return errors.New("invalid legacy grant journal")
		}
		states[intent.PlayerID] = intent.Status
		created[intent.PlayerID] = intent.CreatedAt
	}
	removed := map[string]string{}
	for _, intent := range removals.Intents {
		if !validID(intent.PlayerID) || intent.CreatedAt.IsZero() || removed[intent.PlayerID] != "" || (intent.Status != "dispatching" && intent.Status != "confirmed") {
			return errors.New("invalid legacy removal journal")
		}
		removed[intent.PlayerID] = intent.Status
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	seen := map[string]bool{}
	for _, reward := range database.Rewards {
		if !validID(reward.PlayerID) || seen[reward.PlayerID] || reward.GrantedAt.IsZero() || !reward.ExpiresAt.After(reward.GrantedAt) {
			return errors.New("invalid legacy reward database")
		}
		seen[reward.PlayerID] = true
		state, message := "review", "Historischer VIP: Eigentum muss geprueft werden"
		if states[reward.PlayerID] == "confirmed" && reward.Managed {
			state, message = "granted", "Importiert"
		}
		if removed[reward.PlayerID] == "confirmed" {
			state, message = "expired", "Historische Entfernung bestaetigt"
		}
		if removed[reward.PlayerID] == "dispatching" {
			state, message = "review", "Historische Entfernung unklar"
		}
		if reward.Protected {
			protection[reward.PlayerID] = true
		}
		_, err = tx.Exec("INSERT INTO jobs(id,player_id,phase,status,created_at,expires_at,last_error) VALUES(?,?,'legacy',?,?,?,?)", newID(), reward.PlayerID, state, reward.GrantedAt.Unix(), reward.ExpiresAt.Unix(), message)
		if err != nil {
			return err
		}
	}
	for id, state := range states {
		if seen[id] {
			continue
		}
		status, message := "review", "Historische Vergabe unklar"
		if state == "prepared" {
			status, message = "pending", "Vorbereiteter historischer Auftrag"
		}
		if removed[id] == "confirmed" {
			status, message = "expired", "Historische Entfernung bestaetigt"
		}
		_, err = tx.Exec("INSERT INTO jobs(id,player_id,phase,status,created_at,last_error) VALUES(?,?,'legacy',?,?,?)", newID(), id, status, created[id].Unix(), message)
		if err != nil {
			return err
		}
	}
	for id := range protection {
		if _, err = tx.Exec("INSERT OR IGNORE INTO protected_players(player_id,reason) VALUES(?,'Historischer oder dauerhafter VIP-Schutz')", id); err != nil {
			return err
		}
	}
	for id, state := range removed {
		if state != "dispatching" || seen[id] || states[id] != "" {
			continue
		}
		_, err = tx.Exec("INSERT INTO jobs(id,player_id,phase,status,created_at,last_error) VALUES(?,?,'legacy','review',?,'Historischer Entfernungsauftrag ohne gesichertes Ergebnis')", newID(), id, time.Now().Unix())
		if err != nil {
			return err
		}
	}
	if _, err = tx.Exec("INSERT INTO metadata(key,value) VALUES('legacy_import',?)", time.Now().UTC().Format(time.RFC3339)); err != nil {
		return err
	}
	return tx.Commit()
}
