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

const (
	pollInterval         = 5 * time.Second
	welcomeDelay         = 10 * time.Second
	seedingReminderDelay = 30 * time.Second
)

const welcomeMessage = `=== SERVERREGELN / SERVER RULES ===

[DE] Willkommen auf unserem Server!
Kein absichtliches Teamkilling, Trolling oder Cheating.
Keine Beleidigungen oder Diskriminierung.
Fairplay und Admin-Anweisungen beachten.
Unser Server wird regelmaessig live administriert.

[EN] Welcome to our server!
No intentional teamkilling, trolling or cheating.
No harassment or discrimination.
Play fair and follow admin instructions.
Our server is regularly monitored by live admins.

Viel Spass / Have fun!`

func getPlayers(client *rcon.Client) ([]seeding.Player, error) {
	response, err := client.Execute(
		"GetServerInformation",
		map[string]string{"Name": "players", "Value": ""},
	)
	if err != nil {
		return nil, err
	}
	if response == nil || response.StatusCode != 200 {
		return nil, errors.New("Ungueltige Spielerantwort")
	}
	return seeding.ParsePlayers(response.ContentBody)
}

func sendWelcome(client *rcon.Client, playerID string, cfg monitorconfig.Config) error {
	message := cfg.Message
	if message == "" {
		message = welcomeMessage
	}

	configPath := os.Getenv("SEEDING_CONFIG_PATH")
	{
		settings, configErr := loadWelcomeSeedingSettings(configPath)
		if configErr != nil {
			log.Printf("[WELCOME] Seeding-Konfiguration: %v", configErr)
		} else {
			cfg.PlayerLimit = settings.PlayerLimit
			cfg.GraceSeconds = settings.GraceSeconds
			session, sessionErr := getSession(client)
			if sessionErr != nil {
				log.Printf("[WELCOME] Session-Abfrage: %v", sessionErr)
			} else {
				if shouldShowSeedingRules(session, settings) {
					message += "\n\n" + monitorconfig.SeedingRules(settings)
				}
			}
		}
	}
	response, err := client.Execute(
		"MessagePlayer",
		map[string]string{
			"PlayerId": playerID,
			"Message":  monitorconfig.Render(message, cfg),
		},
	)
	if err != nil {
		return err
	}
	if response == nil || response.StatusCode != 200 {
		return fmt.Errorf("MessagePlayer fehlgeschlagen")
	}
	return nil
}

func run() error {
	port, err := strconv.Atoi(os.Getenv("RCON_PORT"))
	if err != nil || port < 1 || port > 65535 {
		return errors.New("RCON_PORT ungueltig")
	}

	host := os.Getenv("RCON_HOST")
	password := os.Getenv("RCON_PASSWORD")
	if host == "" || password == "" {
		return errors.New("RCON_HOST und RCON_PASSWORD erforderlich")
	}

	dryRun := os.Getenv("WELCOME_DRY_RUN") != "false"

	client := rcon.NewClient(
		host, port, password,
		10*time.Second,
		1048576,
		10485760,
	)

	client.SetObserver(monitoring.NewReporter("welcome").Observer)
	if err := client.Connect(); err != nil {
		return err
	}
	defer client.Close()

	log.Printf("[WELCOME] Verbunden | DryRun=%t", dryRun)

	// Bereits anwesende Spieler beim Start nicht anschreiben
	initialPlayers, err := getPlayers(client)
	if err != nil {
		return err
	}

	known := make(map[string]bool)
	pending := make(map[string]time.Time)
	reminders := make(map[string]time.Time)
	missed := make(map[string]int)

	for _, p := range initialPlayers {
		if p.ID != "" {
			known[p.ID] = true
		}
	}

	log.Printf("[WELCOME] %d bereits anwesende Spieler uebernommen", len(known))

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	var lastCfg monitorconfig.Config
	for range ticker.C {
		cfg, configErr := monitorconfig.Load("welcome")
		players, err := getPlayers(client)
		if err != nil {
			return err
		}

		restrictions := ""
		if dryRun {
			restrictions = "Nachrichten durch WELCOME_DRY_RUN gesperrt"
		}
		monitorconfig.Acknowledge("welcome", cfg, configErr, restrictions)
		if configErr != nil {
			log.Printf("[WELCOME-CONFIG] Ladefehler: %v", configErr)
			clear(pending)
			clear(reminders)
			continue
		}
		if cfg != lastCfg {
			log.Printf("[WELCOME-CONFIG] Uebernommen | Aktiv=%t | Begruessung=%ds | Erinnerung=%t | Nach=%ds", cfg.Enabled, cfg.WelcomeDelay, cfg.ReminderEnabled, cfg.ReminderDelay)
			for id := range pending {
				pending[id] = time.Now().Add(time.Duration(cfg.WelcomeDelay) * time.Second)
			}
			for id := range reminders {
				reminders[id] = time.Now().Add(time.Duration(cfg.ReminderDelay) * time.Second)
			}
			lastCfg = cfg
		}
		if !cfg.Enabled {
			clear(pending)
			clear(reminders)
		}
		if !cfg.ReminderEnabled {
			clear(reminders)
		}
		present := make(map[string]bool)

		for _, p := range players {
			if p.ID == "" {
				continue
			}

			present[p.ID] = true
			delete(missed, p.ID)

			if !known[p.ID] {
				known[p.ID] = true
				if cfg.Enabled {
					pending[p.ID] = time.Now().Add(time.Duration(cfg.WelcomeDelay) * time.Second)
				}
				log.Printf("[WELCOME] Neuer Spieler erkannt: %s", p.Name)
			}

			if due, waiting := pending[p.ID]; waiting && !time.Now().Before(due) {
				if dryRun {
					log.Printf("[DRY-RUN] Begruessung fuer %s", p.Name)
				} else if err := sendWelcome(client, p.ID, cfg); err != nil {
					log.Printf("[ERROR] %s: %v", p.Name, err)
				} else {
					log.Printf("[WELCOME] Begruessung an %s gesendet", p.Name)
					if cfg.ReminderEnabled {
						reminders[p.ID] = time.Now().Add(time.Duration(cfg.ReminderDelay) * time.Second)
					}
				}

				delete(pending, p.ID)
			}
			if due, waiting := reminders[p.ID]; waiting && !time.Now().Before(due) {
				delete(reminders, p.ID)

				configPath := os.Getenv("SEEDING_CONFIG_PATH")
				{
					settings, configErr := loadWelcomeSeedingSettings(configPath)
					if configErr != nil {
						log.Printf("[REMINDER] Konfiguration: %v", configErr)
					} else {
						session, sessionErr := getSession(client)
						if sessionErr != nil {
							log.Printf("[REMINDER] Session: %v", sessionErr)
						} else if shouldShowSeedingRules(session, settings) {
							if dryRun {
								log.Printf("[DRY-RUN] Seeding-Erinnerung fuer %s", p.Name)
							} else {
								response, sendErr := client.Execute(
									"MessagePlayer",
									map[string]string{
										"PlayerId": p.ID,
										"Message":  monitorconfig.SeedingRules(settings),
									},
								)
								if sendErr != nil || response == nil || response.StatusCode != 200 {
									log.Printf("[REMINDER] Versand an %s fehlgeschlagen: %v", p.Name, sendErr)
								} else {
									log.Printf("[REMINDER] Seeding-Erinnerung an %s gesendet", p.Name)
								}
							}
						}
					}
				}
			}
		}

		// Spieler nach Verlassen des Servers wieder freigeben
		for id := range known {
			if !present[id] {
				missed[id]++
				if missed[id] >= 3 {
					delete(known, id)
					delete(pending, id)
					delete(reminders, id)
					delete(missed, id)
				}
			}
		}
	}

	return nil
}

func main() {
	log.Println("[WELCOME] Monitor startet")

	for {
		if err := run(); err != nil {
			log.Printf("[WELCOME] Verbindung unterbrochen: %v", err)
		}
		time.Sleep(10 * time.Second)
	}
}
