package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/Sledro/hllrcon/rcon"
)

type ActionConfig struct {
	DryRun        bool
	PunishEnabled bool
}

func loadActionConfig() ActionConfig {
	cfg := ActionConfig{
		DryRun:        os.Getenv("SQUAD_DRY_RUN") != "false",
		PunishEnabled: os.Getenv("SQUAD_ENABLE_PUNISH") == "true",
	}

	if cfg.DryRun {
		cfg.PunishEnabled = false
	}

	return cfg
}

func executeSquadCommand(client *rcon.Client, command string, data any) error {
	response, err := client.Execute(command, data)
	if err != nil {
		return err
	}
	if response == nil {
		return errors.New("leere RCON-Antwort")
	}
	if response.StatusCode != 200 {
		return fmt.Errorf("%s: %s", command, response.StatusMessage)
	}
	return nil
}

func sendSquadMessage(
	client *rcon.Client,
	cfg ActionConfig,
	playerID string,
	message string,
) error {
	if cfg.DryRun {
		log.Printf("[DRY-RUN] MessagePlayer | ID=%s | %s", playerID, message)
		return nil
	}

	return executeSquadCommand(client, "MessagePlayer", map[string]string{
		"PlayerId": playerID,
		"Message":  message,
	})
}

func punishSquadPlayer(
	client *rcon.Client,
	cfg ActionConfig,
	playerID string,
	reason string,
) error {
	if cfg.DryRun || !cfg.PunishEnabled {
		log.Printf("[SAFE] PunishPlayer unterdrueckt | ID=%s | %s", playerID, reason)
		return nil
	}

	return executeSquadCommand(client, "PunishPlayer", map[string]string{
		"PlayerId": playerID,
		"Reason":   reason,
	})
}
