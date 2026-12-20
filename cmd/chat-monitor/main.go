package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Sledro/hllrcon/internal/monitorconfig"
	"github.com/Sledro/hllrcon/internal/monitoring"
	"github.com/Sledro/hllrcon/rcon"
)

func requiredEnv(name string) (string, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return "", fmt.Errorf("%s fehlt", name)
	}
	return value, nil
}

func run() error {
	host, err := requiredEnv("RCON_HOST")
	if err != nil {
		return err
	}

	password, err := requiredEnv("RCON_PASSWORD")
	if err != nil {
		return err
	}

	port, err := strconv.Atoi(os.Getenv("RCON_PORT"))
	if err != nil || port < 1 || port > 65535 {
		return errors.New("RCON_PORT ungueltig")
	}

	dryRun := os.Getenv("CHAT_DRY_RUN") != "false"
	webhook := strings.TrimSpace(os.Getenv("CHAT_DISCORD_WEBHOOK"))

	client := rcon.NewClient(
		host,
		port,
		password,
		10*time.Second,
		1048576,
		10485760,
	)

	client.SetObserver(monitoring.NewReporter("chat").Observer)
	if err := client.Connect(); err != nil {
		return fmt.Errorf("RCON-Verbindung: %w", err)
	}
	defer client.Close()

	sendMessage := func(
		ctx context.Context,
		playerID string,
		message string,
	) error {
		if err := ctx.Err(); err != nil {
			return err
		}

		if dryRun {
			log.Printf(
				"[CHAT DRY-RUN] MessagePlayer ID=%s Text=%q",
				playerID,
				message,
			)
			return nil
		}

		response, err := client.Execute(
			"MessagePlayer",
			map[string]string{
				"PlayerId": playerID,
				"Message":  message,
			},
		)

		if err != nil {
			return err
		}

		if response == nil || response.StatusCode != 200 {
			return errors.New("MessagePlayer fehlgeschlagen")
		}

		log.Printf("[CHAT] Antwort an Spieler %s gesendet", playerID)
		return nil
	}

	// Dry-Run darf keine echten Discord-Meldungen erzeugen.
	if dryRun {
		webhook = ""
	}

	monitor := NewChatMonitor(webhook, sendMessage)

	log.Printf(
		"[CHAT] Gestartet | DryRun=%t | DiscordWebhook=%t",
		dryRun,
		webhook != "",
	)

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		response, err := client.Execute(
			"GetAdminLog",
			map[string]string{
				"LogBackTrackTime": "60",
				"Filters":          "",
			},
		)

		if err != nil {
			return fmt.Errorf("GetAdminLog: %w", err)
		}

		if response == nil || response.StatusCode != 200 {
			return errors.New("GetAdminLog lieferte keine gueltige Antwort")
		}

		ctx, cancel := context.WithTimeout(
			context.Background(),
			15*time.Second,
		)

		logText, ok := response.ContentBody.(string)
		if !ok {
			log.Printf(
				"[CHAT] Unerwarteter GetAdminLog-Datentyp: %T",
				response.ContentBody,
			)
			cancel()
			return errors.New("GetAdminLog lieferte keinen Text")
		}

		configPath, configErr := monitorconfig.ChatPath()
		if configErr != nil {
			cancel()
			return fmt.Errorf("Chat-Konfigurationspfad: %w", configErr)
		}
		monitor.ReloadSettings(configPath)

		monitor.ProcessLogs(ctx, logText)
		cancel()

		<-ticker.C
	}
}

func main() {
	for {
		if err := run(); err != nil {
			log.Printf("[CHAT] Fehler: %v", err)
		}

		log.Println("[CHAT] Neue Verbindung in 10 Sekunden")
		time.Sleep(10 * time.Second)
	}
}
