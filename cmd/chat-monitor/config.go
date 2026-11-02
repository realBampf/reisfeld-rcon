package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
)

type ChatCommandSettings struct {
	Enabled         bool   `json:"enabled"`
	Reply           string `json:"reply"`
	CooldownSeconds int    `json:"cooldownSeconds"`
}

type ChatSettings struct {
	Commands map[string]ChatCommandSettings `json:"commands"`
}

var chatCommandName = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)

func defaultChatSettings() ChatSettings {
	return ChatSettings{
		Commands: map[string]ChatCommandSettings{
			"discord": {
				Enabled:         true,
				Reply:           discordInvite,
				CooldownSeconds: 30,
			},
			"help": {
				Enabled:         true,
				Reply:           "SERVER COMMANDS\n!discord - Discord\n!rules - Regeln\n!seed - Seeding\n!admin GRUND - Admin rufen",
				CooldownSeconds: 20,
			},
			"rules": {
				Enabled:         true,
				Reply:           "SERVERREGELN\nFair Play. Kein absichtlicher Teamkill oder Griefing.\nSquadleads muessen kommunizieren.\nSeeding-Regeln beachten.",
				CooldownSeconds: 30,
			},
			"seed": {
				Enabled:         true,
				Reply:           "SEEDING\nBis 40 Spieler nur um den mittleren Punkt kaempfen.\nFeindliche Sektoren nicht betreten.",
				CooldownSeconds: 30,
			},
			"admin": {
				Enabled:         true,
				Reply:           "",
				CooldownSeconds: 120,
			},
		},
	}
}

func validateChatSettings(cfg ChatSettings) error {
	if len(cfg.Commands) == 0 || len(cfg.Commands) > 50 {
		return errors.New("1 bis 50 Chatbefehle erforderlich")
	}

	for name, command := range cfg.Commands {
		if !chatCommandName.MatchString(name) {
			return fmt.Errorf("ungueltiger Befehlsname: %q", name)
		}

		if name == "report" {
			return errors.New("report ist ein reservierter Alias fuer admin")
		}

		if command.CooldownSeconds < 0 ||
			command.CooldownSeconds > 3600 {
			return fmt.Errorf("ungueltiger Cooldown fuer %s", name)
		}

		if len(command.Reply) > 1000 {
			return fmt.Errorf("Antwort fuer %s ist zu lang", name)
		}

		if strings.ContainsRune(command.Reply, 0) {
			return fmt.Errorf("ungueltige Zeichen in %s", name)
		}

		if name != "admin" && command.Enabled &&
			strings.TrimSpace(command.Reply) == "" {
			return fmt.Errorf("Antwort fuer %s fehlt", name)
		}

		if name == "admin" && command.CooldownSeconds < 30 {
			return errors.New("Admin-Cooldown mindestens 30 Sekunden")
		}
	}

	return nil
}

func loadChatSettings(path string) (ChatSettings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return ChatSettings{}, err
	}

	var cfg ChatSettings
	if err := json.Unmarshal(data, &cfg); err != nil {
		return ChatSettings{}, fmt.Errorf("ungueltiges JSON: %w", err)
	}

	if err := validateChatSettings(cfg); err != nil {
		return ChatSettings{}, err
	}

	return cfg, nil
}
