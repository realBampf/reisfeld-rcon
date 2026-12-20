package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"time"

	"github.com/Sledro/hllrcon/internal/monitorconfig"
	"github.com/Sledro/hllrcon/internal/monitoring"
	"github.com/Sledro/hllrcon/rcon"
	"github.com/Sledro/hllrcon/seeding"
)

const (
	pollInterval = 2 * time.Second
)

var (
	gracePeriod   = 10 * time.Second
	playerLimit   = 40
	zoneTolerance = 250.0
)

type Warning struct {
	Name     string
	Started  time.Time
	Team     int
	MapID    string
	Punished bool
}

type Config struct {
	Host           string
	Port           int
	Password       string
	DryRun         bool
	PunishEnabled  bool
	Settings       SeedingSettings
	SettingsLoaded bool
}

func main() {
	port, err := strconv.Atoi(os.Getenv("RCON_PORT"))
	if err != nil || port < 1 || port > 65535 {
		log.Fatal("RCON_PORT ist ungueltig")
	}

	cfg := Config{
		Host:          os.Getenv("RCON_HOST"),
		Port:          port,
		Password:      os.Getenv("RCON_PASSWORD"),
		DryRun:        os.Getenv("DRY_RUN") != "false",
		PunishEnabled: os.Getenv("ENABLE_PUNISH") == "true",
	}

	// Runtime settings are read on every poll after connecting.

	if cfg.Host == "" || cfg.Password == "" {
		log.Fatal("RCON_HOST und RCON_PASSWORD erforderlich")
	}

	if cfg.DryRun {
		cfg.PunishEnabled = false
	}

	log.Println("[SEEDING] Monitor v0.5 gestartet")
	log.Printf("[MODE] Dry Run: %t | Punish: %t",
		cfg.DryRun, cfg.PunishEnabled)
	log.Println("[SEEDING] Automatische Spielererkennung aktiv")

	for {
		monitor(cfg)
		log.Println("[RCON] Neustart in 10 Sekunden")
		time.Sleep(10 * time.Second)
	}
}

func execute(client *rcon.Client, command string, data any) error {
	resp, err := client.Execute(command, data)
	if err != nil {
		return err
	}
	if resp == nil {
		return errors.New("leere RCON-Antwort")
	}
	if resp.StatusCode != 200 {
		return fmt.Errorf("%s: %s", command, resp.StatusMessage)
	}
	return nil
}

func getSession(client *rcon.Client) (seeding.ServerSession, error) {
	resp, err := client.Execute(
		"GetServerInformation",
		map[string]string{"Name": "session", "Value": ""},
	)
	if err != nil {
		return seeding.ServerSession{}, err
	}
	if resp == nil || resp.StatusCode != 200 {
		return seeding.ServerSession{},
			errors.New("ungueltige Session-Antwort")
	}
	return seeding.ParseSession(resp.ContentBody)
}

func getPlayers(client *rcon.Client) ([]seeding.Player, error) {
	resp, err := client.Execute(
		"GetServerInformation",
		map[string]string{"Name": "players", "Value": ""},
	)
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.StatusCode != 200 {
		return nil, errors.New("ungueltige Spieler-Antwort")
	}

	players, err := seeding.ParsePlayers(resp.ContentBody)
	if err != nil {
		return nil, err
	}

	raw, err := json.Marshal(resp.ContentBody)
	if err != nil {
		return nil, err
	}

	var encoded string
	if json.Unmarshal(raw, &encoded) == nil {
		raw = []byte(encoded)
	}

	var envelope struct {
		Players []struct {
			ID       string `json:"iD"`
			Position *struct {
				X *float64 `json:"x"`
				Y *float64 `json:"y"`
				Z *float64 `json:"z"`
			} `json:"worldPosition"`
		} `json:"players"`
	}

	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, err
	}

	valid := make(map[string]bool)
	for _, item := range envelope.Players {
		pos := item.Position
		if item.ID == "" || pos == nil ||
			pos.X == nil || pos.Y == nil || pos.Z == nil {
			continue
		}
		if math.IsNaN(*pos.X) || math.IsInf(*pos.X, 0) ||
			math.IsNaN(*pos.Y) || math.IsInf(*pos.Y, 0) ||
			math.IsNaN(*pos.Z) || math.IsInf(*pos.Z, 0) {
			continue
		}
		valid[item.ID] = true
	}

	result := make([]seeding.Player, 0, len(players))
	for _, p := range players {
		if valid[p.ID] {
			result = append(result, p)
		}
	}

	return result, nil
}

func toleratedZone(zone seeding.Zone) seeding.Zone {
	return seeding.Zone{
		Axis: zone.Axis,
		MinX: zone.MinX - zoneTolerance,
		MaxX: zone.MaxX + zoneTolerance,
	}
}

func supportedTeam(team int) bool {
	return team == 1 || team == 6
}

func checkPunishment(
	client *rcon.Client,
	session seeding.ServerSession,
	zone seeding.Zone,
	player seeding.Player,
	spawnAllowed bool,
) bool {
	if !spawnAllowed {
		return false
	}
	currentSession, err := getSession(client)
	if err != nil {
		log.Printf("[SAFETY] Session-Recheck: %v", err)
		return false
	}

	currentZone, approved := seeding.GetApprovedZone(currentSession)
	if !approved ||
		currentSession.MapID != session.MapID ||
		currentSession.GameMode != session.GameMode ||
		seedingPaused(currentSession.PlayerCount, playerLimit) ||
		currentZone != zone {
		return false
	}

	currentPlayers, err := getPlayers(client)
	if err != nil || seedingPaused(len(currentPlayers), playerLimit) {
		return false
	}

	for _, p := range currentPlayers {
		if p.ID != player.ID {
			continue
		}
		return p.Team == player.Team &&
			supportedTeam(p.Team) &&
			playerHasSquad(p) &&
			!seeding.IsRedeployed(p) &&
			!seeding.IsSpawnWhitelisted(currentSession.MapID, p) && seeding.ViolatesSeeding(p, toleratedZone(zone))
	}

	return false
}

func publishActiveStatus(
	cfg Config,
	session seeding.ServerSession,
	warnings map[string]*Warning,
	effectiveDryRun bool,
) {
	mode := effectiveStatusMode(cfg, seeding.IsVerifiedMap(session.MapID))
	activeWarnings := []LiveWarning{}

	for _, warning := range warnings {
		remaining := gracePeriod.Seconds() - time.Since(warning.Started).Seconds()
		if remaining < 0 {
			remaining = 0
		}

		activeWarnings = append(activeWarnings, LiveWarning{
			PlayerName:       warning.Name,
			Team:             warning.Team,
			RemainingSeconds: remaining,
			PunishmentDue:    warning.Punished,
		})
	}

	writeLiveStatus(LiveStatus{
		State:          "active",
		MapID:          session.MapID,
		GameMode:       session.GameMode,
		PlayerCount:    session.PlayerCount,
		PlayerLimit:    playerLimit,
		GraceSeconds:   int(gracePeriod.Seconds()),
		ZoneTolerance:  zoneTolerance,
		DryRun:         effectiveDryRun,
		SendWarnings:   mode.SendWarnings,
		PunishEnabled:  mode.CanPunish,
		ActiveWarnings: activeWarnings,
	})
}
func monitor(cfg Config) {
	client := rcon.NewClient(
		cfg.Host,
		cfg.Port,
		cfg.Password,
		10*time.Second,
		1048576,
		10485760,
	)

	client.SetObserver(monitoring.NewReporter("seeding").Observer)
	if err := client.Connect(); err != nil {
		log.Printf("[RCON] Login fehlgeschlagen: %v", err)
		return
	}
	defer client.Close()

	log.Println("[RCON] Verbunden")

	// Reward-Verwaltung nur zum Lesen initialisieren. Keine AddVip-/RemoveVip-Aufrufe.
	var rewardStore *RewardGrantController
	if dir := os.Getenv("VIP_REWARD_DIR"); dir != "" && !sqliteRewardsEnabled() {
		loaded, err := NewPersistentRewardController(client, dir)
		if err != nil {
			log.Printf("[REWARD][SAFETY] Speicher nicht verfuegbar: %v", err)
		} else {
			rewardStore = loaded
			loaded.EnableGrants = os.Getenv("VIP_REWARD_ENABLE") == "true"
			log.Printf("[REWARD] Schutzliste geladen (%d Eintraege), Live-Vergabe=%t", len(loaded.PermanentVIPs), loaded.EnableGrants)
		}
	} else {
		log.Println("[REWARD][DRY-RUN] VIP_REWARD_DIR fehlt; Rewards bleiben deaktiviert")
	}

	durableRewards := openDurableRewards()
	if durableRewards != nil {
		defer durableRewards.Close()
	}
	warnings := make(map[string]*Warning)
	firstSeen := make(map[string]time.Time)
	spawnStates := make(map[string]*SpawnState)
	const spawnProtection = 60 * time.Second
	lastMapID := ""
	lastStatus := ""
	var transition SeedingPhaseTracker
	rewardTracker := NewSeedingRewardTracker()
	rewardArmed := false

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	lastConfigError := ""
	for {
		previous := cfg.Settings
		wasLoaded := cfg.SettingsLoaded
		live, changed, configErr := loadLiveSeedingConfig(&cfg)
		if configErr != nil {
			if configErr.Error() != lastConfigError {
				log.Printf("[SEEDING-CONFIG] Ladefehler: %v", configErr)
			}
			lastConfigError = configErr.Error()
			cfg.Settings.Enabled = false
			cfg.SettingsLoaded = true
		} else {
			lastConfigError = ""
			if changed {
				clear(warnings)
				lastStatus = ""
				// A changed threshold must not create artificial reward completions.
				if wasLoaded && (previous.PlayerLimit != live.PlayerLimit || previous.Enabled != live.Enabled) {
					transition.Reset()
					rewardTracker.Reset()
					rewardArmed = false
					if durableRewards != nil {
						if err := durableRewards.Pause(); err != nil {
							log.Printf("[REWARDS] Konfigurationswechsel nicht gespeichert: %v", err)
							return
						}
					}
				}
			}
		}
		if rewardStore != nil && rewardStore.EnableGrants {
			if err := rewardStore.Expire(time.Now()); err != nil {
				log.Printf("[REWARD][EXPIRE][SAFETY] %v", err)
			}
		}
		session, err := getSession(client)
		if err != nil {
			log.Printf("[SAFETY] Sessionfehler: %v", err)
			clear(warnings)
			return
		}

		restrictions := ""
		if cfg.DryRun || !cfg.PunishEnabled {
			restrictions = "Bestrafung durch DRY_RUN oder ENABLE_PUNISH gesperrt"
		}
		monitorconfig.Acknowledge("seeding", live, configErr, restrictions)
		if lastMapID != "" && lastMapID != session.MapID {
			clear(warnings)
			clear(firstSeen)
			clear(spawnStates)
			transition.Reset()
			rewardTracker.Reset()
			rewardArmed = false
			log.Printf("[MAP] Wechsel: %s -> %s",
				lastMapID, session.MapID)
		}
		lastMapID = session.MapID

		// Deaktivierter JSON-Modus: keine Seeding-Auswertung.
		if cfg.SettingsLoaded && (!cfg.Settings.Enabled || cfg.Settings.Mode == "off") {
			if durableRewards != nil {
				if err := durableRewards.Pause(); err != nil {
					log.Printf("[REWARDS] Pause nicht gespeichert: %v", err)
				}
			}
			rewardTracker.Reset()
			rewardArmed = false
			clear(warnings)

			writeLiveStatus(LiveStatus{
				State:          "disabled",
				MapID:          session.MapID,
				GameMode:       session.GameMode,
				PlayerCount:    session.PlayerCount,
				PlayerLimit:    playerLimit,
				GraceSeconds:   int(gracePeriod.Seconds()),
				ZoneTolerance:  zoneTolerance,
				DryRun:         true,
				SendWarnings:   false,
				PunishEnabled:  false,
				ActiveWarnings: []LiveWarning{},
			})

			if lastStatus != "DISABLED" {
				log.Println("[SEEDING] Ueberwachung deaktiviert")
				lastStatus = "DISABLED"
			}

			<-ticker.C
			continue
		}

		zone, approved := seeding.GetApprovedZone(session)
		if wasLoaded && changed && previous.PlayerLimit != live.PlayerLimit && approved && seedingAnnouncementsEnabled(cfg) {
			message := "=== SEEDING-EINSTELLUNGEN AKTUALISIERT / SEEDING SETTINGS UPDATED ===\n" + monitorconfig.SeedingRules(live)
			if session.PlayerCount >= live.PlayerLimit {
				message = "[DE] Neues Seeding-Limit erreicht. Die gesamte Karte ist freigegeben. [EN] New seeding limit reached. Full-map combat is permitted."
			}
			if err := sendSeedingAnnouncement(client, message); err != nil {
				log.Printf("[ANNOUNCE] Konfigurationsaenderung fehlgeschlagen: %v", err)
			}
		}

		// Statusmeldung nur bei echten Seeding-Phasenwechseln.
		rewardPlayers, rewardErr := getRewardPlayers(client)

		if rewardErr == nil && len(rewardPlayers) != session.PlayerCount {
			rewardErr = fmt.Errorf(
				"unvollstaendige Spielerliste: Session=%d Liste=%d",
				session.PlayerCount, len(rewardPlayers),
			)
		}

		if rewardErr != nil {
			// Momentaufnahme unzuverlaessig: bestehende Kandidaten nicht
			// pauschal verwerfen. Beim Seeding-Ende gilt weiterhin Fail-Closed.
			log.Printf("[REWARD][DRY-RUN] Snapshot uebersprungen: %v", rewardErr)
		}

		observeDurableRewards(durableRewards, session, rewardPlayers, approved, rewardErr)
		rewardEvent := transition.Update(session.PlayerCount, playerLimit, approved)

		if !approved {
			rewardTracker.Reset()
			rewardArmed = false
		}

		// SEEDING REWARD DRY RUN
		// Nur eine vollstaendig beobachtete Phase zaehlt.
		if rewardEvent == SeedingStarted {
			rewardTracker.Reset()
			rewardArmed = true
		}

		if rewardArmed && rewardErr == nil &&
			approved && session.PlayerCount < playerLimit {

			ids := make([]string, 0, len(rewardPlayers))
			for _, p := range rewardPlayers {
				if p.ID != "" {
					ids = append(ids, p.ID)
				}
			}

			if !rewardTracker.ObserveConsistent(ids, session.PlayerCount) {
				log.Printf("[REWARD][DRY-RUN] Ungueltige Spieler-IDs im Snapshot; uebersprungen")
			}
		}

		if rewardEvent == SeedingEnded && !sqliteRewardsEnabled() {
			if rewardArmed && rewardErr == nil {
				ids := make([]string, 0, len(rewardPlayers))

				for _, p := range rewardPlayers {
					if p.ID != "" {
						ids = append(ids, p.ID)
					}
				}

				// Abschluss-Snapshot muss eindeutige und vollstaendige IDs enthalten.
				validIDs := len(ids) == session.PlayerCount
				unique := make(map[string]struct{}, len(ids))
				for _, id := range ids {
					if id == "" {
						validIDs = false
					}
					unique[id] = struct{}{}
				}
				if len(unique) != len(ids) {
					validIDs = false
				}
				eligible := []string(nil)
				if validIDs {
					eligible = rewardTracker.Eligible(ids)
				}

				// SEEDING REWARD VIP FILTER
				// Keine schreibenden RCON-Befehle.
				if !validIDs {
					log.Printf(
						"[REWARD][DRY-RUN] Abbruch: ungueltige Abschluss-Spielerliste | Session=%d Liste=%d",
						session.PlayerCount, len(rewardPlayers),
					)
				} else if len(eligible) == 0 {
					log.Println("[REWARD][DRY-RUN] Keine qualifizierten Spieler")
				} else {
					existingVIPs, vipErr := getExistingVIPs(client)

					if vipErr != nil {
						log.Printf(
							"[REWARD][DRY-RUN] VIP-Abfrage fehlgeschlagen, keine Vergabe: %v",
							vipErr,
						)
					} else {
						candidates := filterNewVIPCandidates(eligible, existingVIPs)
						if rewardStore == nil {
							log.Println("[REWARD][DRY-RUN] Kein gueltiger Rewardspeicher: keine Freigabe")
							candidates = nil
						} else {
							allowed := make([]string, 0, len(candidates))
							for _, id := range candidates {
								if rewardStore.PermanentVIPs[id] {
									continue
								}
								known := false
								for _, reward := range rewardStore.Database.Rewards {
									if reward.PlayerID == id {
										known = true
										break
									}
								}
								for _, intent := range rewardStore.Journal.Intents {
									if intent.PlayerID == id {
										known = true
										break
									}
								}
								if !known {
									allowed = append(allowed, id)
								}
							}
							candidates = allowed
						}

						// Reload exclusions before any live grant, not just on startup.
						if rewardStore != nil && rewardStore.EnableGrants {
							protected, protectionErr := LoadPermanentVIPProtection(rewardStore.ProtectionPath)
							if protectionErr != nil {
								log.Printf("[REWARD][SAFETY] VIP-Exclusion unlesbar: %v", protectionErr)
							} else {
								rewardStore.PermanentVIPs = protected
								for _, id := range candidates {
									if protected[id] {
										continue
									}
									if err := rewardStore.Grant(id, time.Now()); err != nil {
										log.Printf("[REWARD][GRANT][SAFETY] Spieler %s: %v", id, err)
									} else {
										log.Printf("[REWARD][GRANT] VIP 24h erfolgreich: %s", id)
									}
								}
							}
						}
						log.Printf(
							"[REWARD][DRY-RUN] Qualifiziert=%d | Gefiltert=%d | NeueVIPKandidaten=%d | IDs=%v",
							len(eligible),
							len(eligible)-len(candidates),
							len(candidates),
							candidates,
						)
					}
				}
			} else {
				log.Println("[REWARD][DRY-RUN] Keine Vergabe: Phase nicht vollstaendig erfasst")
			}

			rewardTracker.Reset()
			rewardArmed = false
		}

		if !seedingAnnouncementsEnabled(cfg) {
			if rewardEvent == SeedingStarted || rewardEvent == SeedingEnded {
				log.Println("[ANNOUNCE][DRY-RUN] Seeding transition recorded; no game message sent")
			}
		} else {
			switch rewardEvent {
			case SeedingEnded:
				message := "=== SEEDING BEENDET / SEEDING ENDED ===\n[DE] Ab sofort ist die gesamte Karte freigegeben!\n[EN] Full-map combat is now permitted!"
				if err := sendSeedingAnnouncement(client, message); err != nil {
					log.Printf("[ANNOUNCE] Seeding-Ende fehlgeschlagen: %v", err)
				} else {
					log.Printf("[ANNOUNCE] Seeding beendet | Spieler: %d", session.PlayerCount)
				}

			case SeedingStarted:
				message := fmt.Sprintf("=== SEEDING WIEDER AKTIV / SEEDING ACTIVE AGAIN ===\n[DE] Unter %d Spielern: Kampf nur um den mittleren Punkt. Feindgebiet nicht betreten!\n[EN] Below %d players: Fight for the middle objective only. Stay out of enemy territory!", playerLimit, playerLimit)
				if err := sendSeedingAnnouncement(client, message); err != nil {
					log.Printf("[ANNOUNCE] Seeding-Neustart fehlgeschlagen: %v", err)
				} else {
					log.Printf("[ANNOUNCE] Seeding wieder aktiv | Spieler: %d", session.PlayerCount)
				}
			}
		}
		if !approved || pauseSeedingAndClearWarnings(session.PlayerCount, playerLimit, warnings) {
			writeLiveStatus(LiveStatus{
				State:          "paused",
				MapID:          session.MapID,
				GameMode:       session.GameMode,
				PlayerCount:    session.PlayerCount,
				PlayerLimit:    playerLimit,
				GraceSeconds:   int(gracePeriod.Seconds()),
				ZoneTolerance:  zoneTolerance,
				DryRun:         true,
				SendWarnings:   false,
				PunishEnabled:  false,
				ActiveWarnings: []LiveWarning{},
			})
			clear(warnings)

			status := fmt.Sprintf("PAUSED:%s:%t",
				session.MapID, seedingPaused(session.PlayerCount, playerLimit))
			if status != lastStatus {
				log.Printf(
					"[SAFETY] Seeding pausiert | Map: %s | Spieler: %d",
					session.MapID, session.PlayerCount,
				)
				lastStatus = status
			}

			<-ticker.C
			continue
		}

		verified := seeding.IsVerifiedMap(session.MapID)

		// Unverified maps are always observation-only.
		effectiveDryRun := cfg.DryRun || !verified
		canPunish := cfg.PunishEnabled && !effectiveDryRun

		// JSON-Betriebsmodus nur bei geladener Konfiguration anwenden.
		if cfg.SettingsLoaded {
			mode := resolveEffectiveSeedingMode(
				cfg.Settings,
				verified,
				cfg.DryRun,
				cfg.PunishEnabled,
			)

			canPunish = mode.CanPunish
			effectiveDryRun = !canPunish
		}

		status := fmt.Sprintf("ACTIVE:%s:%t", session.MapID, effectiveDryRun)
		if status != lastStatus {
			log.Printf(
				"[SEEDING] Aktiv | Map: %s | Dry Run: %t | Spieler: %d",
				session.MapID, effectiveDryRun, session.PlayerCount,
			)
			lastStatus = status
		}

		players, err := getPlayers(client)
		if err != nil {
			log.Printf("[SAFETY] Spielerabfrage: %v", err)
			clear(warnings)
			return
		}
		if pauseSeedingAndClearWarnings(len(players), playerLimit, warnings) {
			clear(warnings)
			<-ticker.C
			continue
		}

		seen := make(map[string]bool)

		for _, p := range players {
			if p.ID == "" {
				continue
			}
			seen[p.ID] = true

			spawnState, knownSpawn := spawnStates[p.ID]
			spawnAllowed := false
			if !knownSpawn {
				state := NewSpawnState(p, time.Now())
				spawnStates[p.ID] = &state
			} else {
				spawnAllowed = spawnState.Update(p, time.Now())
			}

			if _, known := firstSeen[p.ID]; !known {
				firstSeen[p.ID] = time.Now()
			}

			if !supportedTeam(p.Team) {
				delete(warnings, p.ID)
				continue
			}

			state, warned := warnings[p.ID]
			if warned && (state.Team != p.Team ||
				state.MapID != session.MapID) {
				delete(warnings, p.ID)
				state = nil
				warned = false
				log.Printf(
					"[SAFETY] %s | Team/Map gewechselt",
					p.Name,
				)
			}

			if !spawnAllowed {
				delete(warnings, p.ID)
				continue
			}

			if time.Since(firstSeen[p.ID]) < spawnProtection {
				delete(warnings, p.ID)
				continue
			}

			if !playerHasSquad(p) || seeding.IsRedeployed(p) {
				delete(warnings, p.ID)
				continue
			}

			if seeding.IsSpawnWhitelisted(session.MapID, p) {
				delete(warnings, p.ID)
				continue
			}

			violation := seeding.ViolatesSeeding(
				p, toleratedZone(zone))

			if !violation {
				if warned {
					log.Printf(
						"[SEEDING] %s zurueck im erlaubten Bereich",
						p.Name,
					)
					delete(warnings, p.ID)
				}
				continue
			}

			if !warned {
				sendWarnings := !effectiveDryRun || os.Getenv("SEND_WARNINGS") == "true"
				message := fmt.Sprintf("[DE] SEEDING! Kehre innerhalb von %d Sekunden in deinen Bereich zurueck! [EN] SEEDING! Return to your side within %d seconds!", int(gracePeriod.Seconds()), int(gracePeriod.Seconds()))

				if cfg.SettingsLoaded {
					mode := resolveEffectiveSeedingMode(cfg.Settings, verified, cfg.DryRun, cfg.PunishEnabled)
					sendWarnings = mode.SendWarnings
					message = configuredSeedingWarning(cfg.Settings, canPunish)
				}

				if sendWarnings {

					if err := execute(
						client,
						"MessagePlayer",
						map[string]string{
							"PlayerId": p.ID,
							"Message":  message,
						},
					); err != nil {
						log.Printf(
							"[WARNUNG] %s: %v",
							p.Name, err,
						)
						continue
					}
				}

				warnings[p.ID] = &Warning{
					Name:    p.Name,
					Started: time.Now(),
					Team:    p.Team,
					MapID:   session.MapID,
				}

				if effectiveDryRun {
					log.Printf(
						"[DRY RUN] %s | Team %d | Map %s | X %.0f | Y %.0f | Warnung simuliert",
						p.Name,
						p.Team,
						session.MapID,
						p.WorldPosition.X,
						p.WorldPosition.Y,
					)
				} else {
					log.Printf(
						"[WARNUNG] %s | Team %d | X %.0f | Y %.0f", p.Name, p.Team, p.WorldPosition.X, p.WorldPosition.Y,
					)
				}
				continue
			}

			if state.Punished {
				continue
			}

			remaining := gracePeriod - time.Since(state.Started)
			if remaining > 0 {
				log.Printf(
					"[COUNTDOWN] %s | %.1fs verbleibend",
					p.Name, remaining.Seconds(),
				)
				continue
			}

			// Run all safety checks even in dry-run.
			if !checkPunishment(client, session, zone, p, spawnAllowed) {
				log.Printf(
					"[SAFETY] %s | Recheck negativ, Timer geloescht",
					p.Name,
				)
				delete(warnings, p.ID)
				continue
			}

			if effectiveDryRun || !canPunish {
				log.Printf(
					"[DRY RUN] Punish fuer %s (Team %d) waere faellig",
					p.Name, p.Team,
				)
				state.Punished = true
				continue
			}

			if err := execute(
				client,
				"PunishPlayer",
				map[string]string{
					"PlayerId": p.ID,
					"Reason":   "Seeding violation - enemy territory",
				},
			); err != nil {
				log.Printf(
					"[PUNISH] %s fehlgeschlagen: %v",
					p.Name, err,
				)
				state.Started = time.Now()
				continue
			}

			state.Punished = true
			log.Printf(
				"[PUNISH] %s | Team %d | X %.0f | Y %.0f", p.Name, p.Team, p.WorldPosition.X, p.WorldPosition.Y,
			)
		}

		for id := range firstSeen {
			if !seen[id] {
				delete(firstSeen, id)
			}
		}

		// Remove spawn states for disconnected players.
		for id := range spawnStates {
			if !seen[id] {
				delete(spawnStates, id)
			}
		}

		// Remove timers for disconnected players and invalid positions.
		for id := range warnings {
			if !seen[id] {
				delete(warnings, id)
				log.Printf(
					"[SAFETY] Spieler %s nicht mehr auswertbar",
					id,
				)
			}
		}

		publishActiveStatus(cfg, session, warnings, effectiveDryRun)
		<-ticker.C
	}
}
