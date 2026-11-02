package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/Sledro/hllrcon/internal/monitoring"
	"github.com/Sledro/hllrcon/rcon"
	"github.com/Sledro/hllrcon/seeding"
)

const pollInterval = 5 * time.Second

func getPlayers(client *rcon.Client) ([]seeding.Player, error) {
	response, err := client.Execute(
		"GetServerInformation",
		map[string]string{"Name": "players", "Value": ""},
	)
	if err != nil {
		return nil, err
	}
	if response == nil || response.StatusCode != 200 {
		return nil, errors.New("ungueltige Spielerantwort")
	}
	return seeding.ParsePlayers(response.ContentBody)
}

func run() error {
	actionCfg := loadActionConfig()
	port, err := strconv.Atoi(os.Getenv("RCON_PORT"))
	if err != nil || port < 1 || port > 65535 {
		return errors.New("RCON_PORT ungueltig")
	}

	host := os.Getenv("RCON_HOST")
	password := os.Getenv("RCON_PASSWORD")

	if host == "" || password == "" {
		return errors.New("RCON_HOST und RCON_PASSWORD erforderlich")
	}

	client := rcon.NewClient(
		host, port, password,
		10*time.Second,
		1048576,
		10485760,
	)

	client.SetObserver(monitoring.NewReporter("squadlead").Observer)
	if err := client.Connect(); err != nil {
		return err
	}
	defer client.Close()

	log.Println("[SQUAD] RCON verbunden | DRY-RUN")

	states := make(map[SquadKey]*SquadState)
	leaderPresence := make(map[SquadKey]*LeaderPresence)
	punishmentTrackers := make(map[SquadKey]*SquadPunishmentTracker)
	missingSquads := make(map[SquadKey]int)
	leaderReminders := make(map[string]time.Time)

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for range ticker.C {
		players, err := getPlayers(client)
		if err != nil {
			return fmt.Errorf("Spielerabfrage: %w", err)
		}

		squads := detectSquads(players)
		now := time.Now()

		// Squadleads beim Erkennen und danach alle 20 Minuten erinnern.
		activeLeaders := make(map[string]bool)

		for _, p := range players {
			if !isLeadershipRole(p.Role) || p.ID == "" || p.Platoon == "" {
				continue
			}

			activeLeaders[p.ID] = true

			nextReminder, exists := leaderReminders[p.ID]
			if !exists {
				leaderReminders[p.ID] = now.Add(1 * time.Minute)
				continue
			}

			if !now.Before(nextReminder) {
				if err := sendSquadMessage(
					client, actionCfg, p.ID, squadLeaderReminder(),
				); err != nil {
					log.Printf("[SQUAD] Officer-Hinweis fehlgeschlagen: %v", err)
				}
				leaderReminders[p.ID] = now.Add(15 * time.Minute)
			}
		}

		for id := range leaderReminders {
			if !activeLeaders[id] {
				delete(leaderReminders, id)
			}
		}

		for key := range states {
			if _, exists := squads[key]; !exists {
				missingSquads[key]++
				if missingSquads[key] >= 3 {
					delete(states, key)
					delete(leaderPresence, key)
					delete(punishmentTrackers, key)
					delete(missingSquads, key)
				}
			} else {
				delete(missingSquads, key)
			}
		}

		for key, squad := range squads {
			state, exists := states[key]
			if !exists {
				state = &SquadState{}
				states[key] = state
			}

			if state.LeaderlessSince.IsZero() || squad.HasLeader {
				log.Printf(
					"[SQUAD-CHECK] Team=%d | Index=%d | Squad=%s | Mitglieder=%d | Officer=%t",
					key.Team,
					key.PlatoonIndex,
					key.Platoon,
					len(squad.Members),
					squad.HasLeader,
				)
			}

			presence, found := leaderPresence[key]
			if !found {
				presence = &LeaderPresence{}
				leaderPresence[key] = presence
			}

			if squad.HasLeader {
				presence.ConfirmLeaderless(true)
			} else if !presence.ConfirmLeaderless(false) {
				log.Printf("[SQUAD] Officer-Verlust wird geprueft | Team=%d | Squad=%s",
					key.Team, key.Platoon)
				continue
			}

			tracker, exists := punishmentTrackers[key]
			if !exists {
				tracker = &SquadPunishmentTracker{}
				punishmentTrackers[key] = tracker
			}

			if squad.HasLeader {
				tracker.Reset()
			} else {
				eligible := tracker.EligiblePlayers(squad.Members, now)

				if state.LeaderlessSince.IsZero() ||
					now.Sub(state.LeaderlessSince) < 10*time.Minute {
					eligible = nil
				}

				for _, member := range eligible {
					if err := punishSquadPlayer(
						client, actionCfg, member.ID, squadPunishMessage(),
					); err != nil {
						log.Printf("[SQUAD] Punish fehlgeschlagen: %v", err)
						continue
					}

					if actionCfg.DryRun || !actionCfg.PunishEnabled {
						log.Printf("[SQUAD] Bestrafung nur simuliert | Spieler=%s", member.Name)
					}
					tracker.MarkPunished(member.ID)
					time.Sleep(300 * time.Millisecond)
				}
			}
			action := state.Update(now, squad.HasLeader)

			switch action {
			case ActionWarning:
				message := initialSquadWarning()

				elapsed := now.Sub(state.LeaderlessSince)
				if elapsed >= 5*time.Minute {
					remaining := 10 - int(elapsed.Minutes())
					if remaining < 1 {
						remaining = 1
					}
					message = squadReminder(remaining)
				}

				for _, member := range squad.Members {
					if err := sendSquadMessage(
						client, actionCfg, member.ID, message,
					); err != nil {
						log.Printf("[SQUAD] Warnung fehlgeschlagen: %v", err)
					}
					time.Sleep(300 * time.Millisecond)
				}

			}
		}
	}

	return nil
}

func main() {
	log.Println("[SQUAD] Monitor v0.1 startet | DRY-RUN")

	for {
		if err := run(); err != nil {
			log.Printf("[SQUAD] Fehler: %v", err)
		}
		time.Sleep(10 * time.Second)
	}
}
