package main

import (
	"context"
	"testing"
)

func TestParseChatLine(t *testing.T) {
	line := "[30:00 min (1639144118)] CHAT[Team][ExamplePlayer(Allies/76561198000000000)]: !discord"

	event, ok := ParseChatLine(line)
	if !ok {
		t.Fatal("Chat-Zeile wurde nicht erkannt")
	}

	if event.Player != "ExamplePlayer" {
		t.Fatalf("Falscher Spieler: %q", event.Player)
	}

	if event.PlayerID != "76561198000000000" {
		t.Fatalf("Falsche ID: %q", event.PlayerID)
	}

	if event.Message != "!discord" {
		t.Fatalf("Falsche Nachricht: %q", event.Message)
	}
}

func TestParseCommand(t *testing.T) {
	command, ok := ParseCommand("  !ADMIN absichtlicher Teamkill ")
	if !ok {
		t.Fatal("Befehl nicht erkannt")
	}

	if command.Name != "!admin" {
		t.Fatalf("Falscher Befehl: %s", command.Name)
	}

	if command.Args != "absichtlicher Teamkill" {
		t.Fatalf("Falsche Argumente: %s", command.Args)
	}
}

func TestDiscordReply(t *testing.T) {
	var messages []string

	monitor := NewChatMonitor(
		"",
		func(ctx context.Context, id, message string) error {
			messages = append(messages, message)
			return nil
		},
	)

	// Initialer Snapshot: keine historischen Antworten.
	monitor.ProcessLogs(context.Background(), "")

	line := "[30:00 min (1639144118)] CHAT[Team][ExamplePlayer(Allies/76561198000000000)]: !discord"

	monitor.ProcessLogs(context.Background(), line)
	monitor.ProcessLogs(context.Background(), line)

	if len(messages) != 1 {
		t.Fatalf("Erwartet 1 Antwort, erhalten %d", len(messages))
	}

	if messages[0] != discordInvite {
		t.Fatal("Discord-Link fehlt")
	}
}

func TestNoHistoricalReplies(t *testing.T) {
	count := 0

	monitor := NewChatMonitor(
		"",
		func(ctx context.Context, id, message string) error {
			count++
			return nil
		},
	)

	line := "[30:00 min (1639144118)] CHAT[Team][ExamplePlayer(Allies/76561198000000000)]: !discord"

	monitor.ProcessLogs(context.Background(), line)

	if count != 0 {
		t.Fatal("Historische Nachrichten duerfen keine Antwort ausloesen")
	}
}

func TestVietnamChatFormat(t *testing.T) {
	line := "[2:52 min (1792668764)] CHAT[Unit][[CLAN] ExamplePlayer(Allies/00000000000000000000000000000001)]: !discord"

	event, ok := ParseChatLine(line)
	if !ok {
		t.Fatal("HLL Vietnam Chatformat nicht erkannt")
	}

	if event.Player != "[CLAN] ExamplePlayer" {
		t.Fatalf("Falscher Spielername: %q", event.Player)
	}

	if event.PlayerID != "00000000000000000000000000000001" {
		t.Fatalf("Falsche Spieler-ID: %q", event.PlayerID)
	}

	if event.Message != "!discord" {
		t.Fatalf("Befehl nicht erkannt: %q", event.Message)
	}
}

func TestStructuredVietnamLogs(t *testing.T) {
	raw := `{"entries":[{"message":"[2:52 min (1792668764)] CHAT[Unit][[CLAN] ExamplePlayer(Allies/00000000000000000000000000000001)]: !discord"}]}`

	lines := extractChatLines(raw)

	if len(lines) != 1 {
		t.Fatalf("Erwartet 1 Chatzeile, erhalten %d", len(lines))
	}

	if _, ok := ParseChatLine(lines[0]); !ok {
		t.Fatal("Strukturierter Vietnam-Chat nicht erkannt")
	}
}
