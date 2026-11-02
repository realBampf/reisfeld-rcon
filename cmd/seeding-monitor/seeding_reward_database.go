package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"time"
)

const RewardDuration = 24 * time.Hour

type VIPReward struct {
	PlayerID           string    `json:"player_id"`
	GrantedAt          time.Time `json:"granted_at"`
	ExpiresAt          time.Time `json:"expires_at"`
	ManagedByRewards   bool      `json:"managed_by_rewards"`
	ProtectFromRemoval bool      `json:"protect_from_removal"`
}

type VIPRewardDatabase struct {
	Version int         `json:"version"`
	Rewards []VIPReward `json:"rewards"`
}

func NewVIPRewardDatabase() VIPRewardDatabase {
	return VIPRewardDatabase{
		Version: 1,
		Rewards: []VIPReward{},
	}
}

func LoadVIPRewardDatabase(path string) (VIPRewardDatabase, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return NewVIPRewardDatabase(), nil
	}
	if err != nil {
		return VIPRewardDatabase{}, err
	}

	var db VIPRewardDatabase
	if err := json.Unmarshal(data, &db); err != nil {
		return VIPRewardDatabase{}, err
	}

	if db.Version != 1 || db.Rewards == nil {
		return VIPRewardDatabase{}, errors.New("ungueltige Reward-Datenbank")
	}

	seen := make(map[string]bool)

	for _, r := range db.Rewards {
		if r.PlayerID == "" || seen[r.PlayerID] ||
			r.GrantedAt.IsZero() || r.ExpiresAt.IsZero() ||
			!r.ExpiresAt.After(r.GrantedAt) {
			return VIPRewardDatabase{}, errors.New("ungueltiger Reward-Eintrag")
		}
		seen[r.PlayerID] = true
	}

	return db, nil
}

func (db *VIPRewardDatabase) Save(path string) error {
	if db.Version != 1 {
		return errors.New("ungueltige Datenbankversion")
	}

	data, err := json.MarshalIndent(db, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, ".vip-rewards-*.tmp")
	if err != nil {
		return err
	}

	tmpName := tmp.Name()
	defer os.Remove(tmpName)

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

	return os.Rename(tmpName, path)
}

// RegisterGranted wird ausschliesslich nach einer spaeter
// erfolgreich bestaetigten RCON-VIP-Vergabe aufgerufen.
// Bestehende Eintraege werden niemals ueberschrieben.
func (db *VIPRewardDatabase) RegisterGranted(
	playerID string,
	now time.Time,
) error {
	if playerID == "" {
		return errors.New("Spieler-ID fehlt")
	}

	for _, reward := range db.Rewards {
		if reward.PlayerID == playerID {
			return errors.New("Reward-Eintrag existiert bereits")
		}
	}

	db.Rewards = append(db.Rewards, VIPReward{
		PlayerID:         playerID,
		GrantedAt:        now.UTC(),
		ExpiresAt:        now.UTC().Add(RewardDuration),
		ManagedByRewards: true,
	})

	return nil
}

// Protect sperrt einen Eintrag gegen automatische Entfernung.
// Beispielsweise bei einer dauerhaften VIP-Vergabe durch Admins.
func (db *VIPRewardDatabase) Protect(playerID string) bool {
	for i := range db.Rewards {
		if db.Rewards[i].PlayerID == playerID {
			db.Rewards[i].ProtectFromRemoval = true
			return true
		}
	}
	return false
}

// ExpiredCandidates liefert ausschliesslich Pruefkandidaten.
// Diese Methode darf KEIN RemoveVip ausloesen.
func (db *VIPRewardDatabase) ExpiredCandidates(
	now time.Time,
) []string {
	result := []string{}

	for _, reward := range db.Rewards {
		if reward.ManagedByRewards &&
			!reward.ProtectFromRemoval &&
			!now.Before(reward.ExpiresAt) {
			result = append(result, reward.PlayerID)
		}
	}

	sort.Strings(result)
	return result
}
