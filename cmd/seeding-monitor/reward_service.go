package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Sledro/hllrcon/internal/monitoring"
	"github.com/Sledro/hllrcon/internal/rewards"
	"github.com/Sledro/hllrcon/seeding"
)

func sqliteRewardsEnabled() bool { return os.Getenv("VIP_REWARD_ENGINE") == "sqlite" }

// Attendance requires stable IDs, never world coordinates. Dead players and
// players in the deployment screen can legitimately have no position.
func getRewardPlayers(client RewardRCON) ([]seeding.Player, error) {
	response, err := client.Execute("GetServerInformation", map[string]string{"Name": "players", "Value": ""})
	if err != nil {
		return nil, err
	}
	if response == nil || response.StatusCode != 200 {
		return nil, errors.New("ungueltige Anwesenheitsantwort")
	}
	players, err := seeding.ParsePlayers(response.ContentBody)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, player := range players {
		if player.ID == "" || seen[player.ID] {
			return nil, errors.New("leere oder doppelte Anwesenheits-ID")
		}
		seen[player.ID] = true
	}
	return players, nil
}

func openDurableRewards() *rewards.Store {
	if !sqliteRewardsEnabled() {
		return nil
	}
	store, err := rewards.Open(os.Getenv("VIP_REWARD_DB"), monitoring.ServerID(os.Getenv("RCON_HOST"), os.Getenv("RCON_PORT")))
	if err != nil {
		log.Printf("[REWARDS] Datenbank nicht verfuegbar: %v", err)
		return nil
	}
	return store
}

func observeDurableRewards(store *rewards.Store, session seeding.ServerSession, players []seeding.Player, approved bool, snapshotError error) {
	if store == nil {
		return
	}
	names := map[string]string{}
	for _, player := range players {
		names[player.ID] = player.Name
	}
	if err := store.RememberPlayers(names); err != nil {
		log.Printf("[REWARDS] Spielernamen nicht gespeichert: %v", err)
	}
	if imported, err := store.Imported(); err != nil || !imported {
		_ = store.RecordObservationError("Warte auf abgeschlossene Uebernahme bisheriger VIP-Daten")
		return
	}
	if snapshotError != nil {
		_ = store.RecordObservationError(snapshotError.Error())
		log.Printf("[REWARDS] Snapshot uebersprungen: %v", snapshotError)
		return
	}
	ids := make([]string, 0, len(players))
	for _, player := range players {
		ids = append(ids, player.ID)
	}
	queued, err := store.Observe(session.MapID, session.PlayerCount, playerLimit, approved, ids, time.Now())
	if err != nil {
		_ = store.RecordObservationError(err.Error())
		log.Printf("[REWARDS] %v", err)
	} else if queued > 0 {
		_ = store.RecordObservationError("")
		log.Print(fmt.Sprintf("[REWARDS] %d VIP-Ansprueche dauerhaft gespeichert", queued))
	} else {
		_ = store.RecordObservationError("")
	}
}
