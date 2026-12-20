package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/Sledro/hllrcon/internal/monitorconfig"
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

	log.Printf("[SQUAD] RCON verbunden | EnvDryRun=%t | EnvPunish=%t", actionCfg.DryRun, actionCfg.PunishEnabled)

	states := make(map[SquadKey]*SquadState)
	leaderPresence := make(map[SquadKey]*LeaderPresence)
	punishmentTrackers := make(map[SquadKey]*SquadPunishmentTracker)
	missingSquads := make(map[SquadKey]int)
	leaderReminders := make(map[string]time.Time)

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	var lastLiveCfg SquadLiveConfig
	haveLiveCfg := false
	lastConfigError := ""
	var lastMicCfg monitorconfig.Config

	for range ticker.C {
		liveCfg, liveErr := loadSquadLiveConfig()

		if liveErr != nil {
			if liveErr.Error() != lastConfigError {
				log.Printf("[SQUAD-CONFIG] Ladefehler: %v", liveErr)
				lastConfigError = liveErr.Error()
			}
		} else {
			lastConfigError = ""

			if !haveLiveCfg || liveCfg != lastLiveCfg {
				log.Printf(
					"[SQUAD-CONFIG] Erkannt | Aktiv=%t | ErsteWarnung=%d | Intervall=%d | StrafeNach=%d | Punish=%t",
					liveCfg.Enabled,
					liveCfg.FirstReminder,
					liveCfg.WarningInterval,
					liveCfg.PunishAfter,
					liveCfg.PunishEnabled,
				)

				if haveLiveCfg {
					clear(states)
					clear(leaderPresence)
					clear(punishmentTrackers)
					clear(missingSquads)
				}
				lastLiveCfg = liveCfg
				haveLiveCfg = true
			}
		}
		players, err := getPlayers(client)
		if err != nil {
			return fmt.Errorf("Spielerabfrage: %w", err)
		}
		restrictions := ""
		if actionCfg.DryRun || !actionCfg.PunishEnabled {
			restrictions = "Bestrafung durch SQUAD_DRY_RUN oder SQUAD_ENABLE_PUNISH gesperrt"
		}
		monitorconfig.Acknowledge("squadlead", liveCfg, liveErr, restrictions)
		micCfg, micErr := monitorconfig.Load("mic")
		if micErr != nil || micCfg != lastMicCfg {
			clear(leaderReminders)
		}
		if micErr == nil && micCfg != lastMicCfg {
			log.Printf("[MIC-CONFIG] Uebernommen | Aktiv=%t | Erste=%d | Intervall=%d", micCfg.Enabled, micCfg.FirstReminder, micCfg.RepeatInterval)
			lastMicCfg = micCfg
		}
		micRestrictions := ""
		if actionCfg.DryRun {
			micRestrictions = "Nachrichten durch SQUAD_DRY_RUN gesperrt"
		}
		monitorconfig.Acknowledge("mic", micCfg, micErr, micRestrictions)
		now := time.Now()
		activeLeaders := make(map[string]bool)
		if micErr == nil && micCfg.Enabled {
			for _, p := range players {
				if !isLeadershipRole(p.Role) || p.ID == "" || p.Platoon == "" {
					continue
				}
				activeLeaders[p.ID] = true
				due, exists := leaderReminders[p.ID]
				if !exists {
					leaderReminders[p.ID] = now.Add(time.Duration(micCfg.FirstReminder) * time.Minute)
					continue
				}
				if !now.Before(due) {
					message := micCfg.Message
					if message == "" {
						message = squadLeaderReminder()
					}
					message = monitorconfig.Render(message, micCfg)
					if err := sendSquadMessage(client, actionCfg, p.ID, message); err != nil {
						log.Printf("[MIC] Hinweis fehlgeschlagen: %v", err)
						continue
					}
					leaderReminders[p.ID] = now.Add(time.Duration(micCfg.RepeatInterval) * time.Minute)
				}
			}
		}
		for id := range leaderReminders {
			if !activeLeaders[id] {
				delete(leaderReminders, id)
			}
		}
		if liveErr != nil || !liveCfg.Enabled {
			clear(states)
			clear(leaderPresence)
			clear(punishmentTrackers)
			clear(missingSquads)
			continue
		}

		tickCfg := actionCfg
		tickCfg.PunishEnabled = tickCfg.PunishEnabled && liveCfg.PunishEnabled

		squads := detectSquads(players)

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
				eligible := tracker.EligiblePlayersAfter(squad.Members, now, time.Duration(liveCfg.PunishAfter)*time.Minute)

				if state.LeaderlessSince.IsZero() ||
					now.Sub(state.LeaderlessSince) < time.Duration(liveCfg.PunishAfter)*time.Minute {
					eligible = nil
				}

				for _, member := range eligible {
					if tickCfg.DryRun || !tickCfg.PunishEnabled {
						continue
					}
					if err := punishSquadPlayer(
						client, tickCfg, member.ID, squadPunishMessage(),
					); err != nil {
						log.Printf("[SQUAD] Punish fehlgeschlagen: %v", err)
						continue
					}

					if !tickCfg.DryRun && tickCfg.PunishEnabled {
						log.Printf("[SQUAD] PunishPlayer erfolgreich | Spieler=%s", member.Name)
					}
					tracker.MarkPunished(member.ID)
					time.Sleep(300 * time.Millisecond)
				}
			}
			action := state.UpdateWithConfig(now, squad.HasLeader, liveCfg)

			switch action {
			case ActionWarning:
				messageCfg := liveCfg
				messageCfg.PunishEnabled = tickCfg.PunishEnabled && !tickCfg.DryRun
				message := configuredSquadWarning(messageCfg, liveCfg.PunishAfter, true)

				elapsed := now.Sub(state.LeaderlessSince)
				if elapsed >= time.Duration(liveCfg.FirstReminder)*time.Minute {
					remaining := liveCfg.PunishAfter - int(elapsed.Minutes())
					if remaining < 1 {
						remaining = 1
					}
					message = configuredSquadWarning(messageCfg, remaining, false)
				}

				for _, member := range squad.Members {
					if err := sendSquadMessage(
						client, tickCfg, member.ID, message,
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
	log.Println("[SQUAD] Monitor v0.1 startet")

	for {
		if err := run(); err != nil {
			log.Printf("[SQUAD] Fehler: %v", err)
		}
		time.Sleep(10 * time.Second)
	}
}
