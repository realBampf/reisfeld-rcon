package main

import (
	"encoding/json"
	"errors"
	"os"
	"time"
)

type PermanentVIPProtection struct {
	Version            int      `json:"version"`
	Type               string   `json:"type"`
	ProtectedPlayerIDs []string `json:"protected_player_ids"`
}

func LoadPermanentVIPProtection(path string) (map[string]bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var protection PermanentVIPProtection

	if err := json.Unmarshal(data, &protection); err != nil {
		return nil, err
	}

	if protection.Version != 1 ||
		protection.Type != "reisfeld-permanent-vip-protection" ||
		protection.ProtectedPlayerIDs == nil {
		return nil, errors.New("ungueltige VIP-Schutzliste")
	}

	protected := make(map[string]bool)

	for _, id := range protection.ProtectedPlayerIDs {
		if id == "" || protected[id] {
			return nil, errors.New("ungueltige oder doppelte VIP-ID")
		}

		protected[id] = true
	}

	return protected, nil
}

// CanAutomaticallyRemoveVIP ist bewusst streng:
// Ohne gueltige Schutzliste ist jede Entfernung verboten.
func CanAutomaticallyRemoveVIP(
	playerID string,
	db *VIPRewardDatabase,
	protected map[string]bool,
	now time.Time,
) bool {
	if playerID == "" || db == nil || protected == nil {
		return false
	}

	if protected[playerID] {
		return false
	}

	for _, reward := range db.Rewards {
		if reward.PlayerID == playerID {
			return reward.ManagedByRewards &&
				!reward.ProtectFromRemoval &&
				!now.Before(reward.ExpiresAt)
		}
	}

	return false
}
