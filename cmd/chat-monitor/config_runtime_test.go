package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestChatConfigLiveReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chat-config.json")

	write := func(content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}

	var messages []string
	monitor := NewChatMonitor("", func(
		_ context.Context, _ string, message string,
	) error {
		messages = append(messages, message)
		return nil
	})

	event := ChatEvent{
		PlayerID: "test-player",
		Message:  "!discord",
	}
	command := Command{Name: "!discord"}

	write(`{"commands":{"discord":{"enabled":true,"reply":"OLD","cooldownSeconds":0}}}`)
	monitor.ReloadSettings(path)
	monitor.handleConfiguredCommand(context.Background(), event, command, time.Now())

	if len(messages) != 1 || messages[0] != "OLD" {
		t.Fatalf("Initiale Konfiguration: %v", messages)
	}

	write(`{"commands":{"discord":{"enabled":true,"reply":"NEW","cooldownSeconds":0}}}`)
	monitor.ReloadSettings(path)
	monitor.handleConfiguredCommand(context.Background(), event, command, time.Now())

	if len(messages) != 2 || messages[1] != "NEW" {
		t.Fatalf("Live-Reload fehlgeschlagen: %v", messages)
	}

	write(`{broken-json`)
	monitor.ReloadSettings(path)
	monitor.handleConfiguredCommand(context.Background(), event, command, time.Now())

	if len(messages) != 3 || messages[2] != "NEW" {
		t.Fatalf("Fallback auf letzte gÃ¼ltige Konfiguration fehlgeschlagen: %v", messages)
	}
}

func TestChatConfigDisabledCommand(t *testing.T) {
	monitor := NewChatMonitor("", func(
		_ context.Context, _, _ string,
	) error {
		t.Fatal("Deaktivierter Befehl darf keine Nachricht senden")
		return nil
	})

	cfg := ChatSettings{
		Commands: map[string]ChatCommandSettings{
			"discord": {
				Enabled:         false,
				Reply:           "https://discord.gg/example",
				CooldownSeconds: 30,
			},
		},
	}

	monitor.settings = &cfg
	monitor.handleConfiguredCommand(
		context.Background(),
		ChatEvent{PlayerID: "test", Message: "!discord"},
		Command{Name: "!discord"},
		time.Now(),
	)
}
