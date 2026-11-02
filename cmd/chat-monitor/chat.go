package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

const discordInvite = "Discord-Link noch nicht eingerichtet / Discord invite not configured."

type ChatEvent struct {
	Timestamp string
	Channel   string
	Player    string
	Team      string
	PlayerID  string
	Message   string
}

var chatPattern = regexp.MustCompile(
	`CHAT\[([^\]]+)\]\[(.+)\]:\s*(.*)$`,
)

var timestampPattern = regexp.MustCompile(
	`\((\d{9,})\)\]\s*CHAT\[`,
)

// ParseChatLine erkennt klassische HLL-Chat-Logeintraege.
// Andere Logeintraege werden ignoriert.
func ParseChatLine(line string) (ChatEvent, bool) {
	match := chatPattern.FindStringSubmatch(line)
	if len(match) != 4 {
		return ChatEvent{}, false
	}

	subject := strings.TrimSpace(match[2])

	// Format: Spielername(Team/PlayerID)
	open := strings.LastIndex(subject, "(")
	close := strings.LastIndex(subject, ")")

	if open < 0 || close <= open {
		return ChatEvent{}, false
	}

	identity := subject[open+1 : close]
	slash := strings.LastIndex(identity, "/")
	if slash < 0 {
		return ChatEvent{}, false
	}

	playerID := strings.TrimSpace(identity[slash+1:])
	if playerID == "" {
		return ChatEvent{}, false
	}

	event := ChatEvent{
		Channel:  strings.TrimSpace(match[1]),
		Player:   strings.TrimSpace(subject[:open]),
		Team:     strings.TrimSpace(identity[:slash]),
		PlayerID: playerID,
		Message:  strings.TrimSpace(match[3]),
	}

	if timestamp := timestampPattern.FindStringSubmatch(line); len(timestamp) == 2 {
		event.Timestamp = timestamp[1]
	} else {
		// Ohne stabilen Log-Zeitstempel duerfen wir keine
		// wiederholten Aktionen ausloesen.
		return ChatEvent{}, false
	}

	return event, true
}

func (e ChatEvent) Key() string {
	return e.Timestamp + "|" + e.PlayerID + "|" +
		e.Channel + "|" + e.Message
}

type Command struct {
	Name string
	Args string
}

func ParseCommand(message string) (Command, bool) {
	message = strings.TrimSpace(message)
	if !strings.HasPrefix(message, "!") {
		return Command{}, false
	}

	parts := strings.Fields(message)
	if len(parts) == 0 {
		return Command{}, false
	}

	result := Command{
		Name: strings.ToLower(parts[0]),
	}

	if len(parts) > 1 {
		result.Args = strings.Join(parts[1:], " ")
	}

	return result, true
}

type Messenger func(context.Context, string, string) error

type ChatMonitor struct {
	mu sync.Mutex

	seen      map[string]time.Time
	cooldowns map[string]time.Time

	webhookURL string
	messenger  Messenger
	httpClient *http.Client

	// Beim Start vorhandene Logs nur merken, nicht beantworten.
	initialized       bool
	settings          *ChatSettings
	configErrorLogged bool
}

func NewChatMonitor(webhookURL string, messenger Messenger) *ChatMonitor {
	return &ChatMonitor{
		seen:       make(map[string]time.Time),
		cooldowns:  make(map[string]time.Time),
		webhookURL: webhookURL,
		messenger:  messenger,
		httpClient: &http.Client{
			Timeout: 8 * time.Second,
		},
	}
}

func extractChatLines(raw string) []string {
	var structured struct {
		Entries []struct {
			Message string `json:"message"`
		} `json:"entries"`
	}

	if err := json.Unmarshal([]byte(raw), &structured); err == nil &&
		structured.Entries != nil {
		lines := make([]string, 0, len(structured.Entries))

		for _, entry := range structured.Entries {
			if entry.Message != "" {
				lines = append(lines, entry.Message)
			}
		}
		return lines
	}

	var arrayEntries []struct {
		Message string `json:"message"`
	}

	if err := json.Unmarshal([]byte(raw), &arrayEntries); err == nil &&
		arrayEntries != nil {
		lines := make([]string, 0, len(arrayEntries))

		for _, entry := range arrayEntries {
			if entry.Message != "" {
				lines = append(lines, entry.Message)
			}
		}
		return lines
	}

	return strings.Split(raw, "\n")
}
func (m *ChatMonitor) ProcessLogs(ctx context.Context, logText string) {
	now := time.Now()

	m.mu.Lock()
	defer m.mu.Unlock()

	for key, timestamp := range m.seen {
		if now.Sub(timestamp) > 15*time.Minute {
			delete(m.seen, key)
		}
	}

	for key, timestamp := range m.cooldowns {
		if now.Sub(timestamp) > 15*time.Minute {
			delete(m.cooldowns, key)
		}
	}

	for _, line := range extractChatLines(logText) {
		event, valid := ParseChatLine(strings.TrimSpace(line))
		if !valid {
			continue
		}

		key := event.Key()
		if _, exists := m.seen[key]; exists {
			continue
		}

		m.seen[key] = now

		// Verhindert Antworten auf alte Chatnachrichten nach Neustart.
		if !m.initialized {
			continue
		}

		m.handleCommand(ctx, event, now)
	}

	m.initialized = true
}

func (m *ChatMonitor) handleCommand(
	ctx context.Context,
	event ChatEvent,
	now time.Time,
) {
	cmd, valid := ParseCommand(event.Message)
	if !valid {
		return
	}

	cooldownCommand := cmd.Name

	// !admin und !report teilen sich eine gemeinsame Sperre.
	if cooldownCommand == "!report" {
		cooldownCommand = "!admin"
	}

	cooldownKey := event.PlayerID + "|" + cooldownCommand

	// Cooldown vor jeder Aktion kontrollieren.
	if until, exists := m.cooldowns[cooldownKey]; exists &&
		now.Before(until) {
		return
	}

	if m.settings != nil {
		m.handleConfiguredCommand(ctx, event, cmd, now)
		return
	}

	var reply string
	var cooldown time.Duration

	switch cmd.Name {
	case "!discord":
		reply = discordInvite
		cooldown = 30 * time.Second

	case "!help":
		reply = "SERVER COMMANDS\n" +
			"!discord - Discord-Link\n" +
			"!rules - Regeln\n" +
			"!seed - Seeding-Regeln\n" +
			"!admin GRUND - Admin rufen"
		cooldown = 20 * time.Second

	case "!rules":
		reply = "SERVERREGELN\n" +
			"Fair Play. Kein absichtlicher Teamkill oder Griefing.\n" +
			"Squadleads muessen kommunizieren.\n" +
			"Seeding-Regeln beachten."
		cooldown = 30 * time.Second

	case "!seed":
		reply = "SEEDING\n" +
			"Bis 40 Spieler nur um den mittleren Punkt kaempfen.\n" +
			"Feindliche Sektoren nicht betreten."
		cooldown = 30 * time.Second

	case "!admin", "!report":
		cooldown = 120 * time.Second

		if m.webhookURL == "" {
			reply = "Admin-Meldungen derzeit nicht verfuegbar."
			cooldown = 5 * time.Second
			break
		}

		reason := strings.TrimSpace(cmd.Args)

		if reason == "" {
			reply = "Verwendung: !admin GRUND"
			cooldown = 5 * time.Second
			break
		}

		if len(reason) > 400 {
			reply = "Meldung zu lang (max. 400 Zeichen)."
			cooldown = 5 * time.Second
			break
		}

		// Cooldown bereits vor dem Webhook setzen.
		// So wird derselbe Befehl nicht mehrfach versendet.
		m.cooldowns[cooldownKey] = now.Add(cooldown)

		if err := m.sendDiscordAlert(ctx, event, reason); err != nil {
			reply = "Admin-Meldung konnte nicht gesendet werden."
		} else {
			reply = "Deine Meldung wurde an das Admin-Team gesendet."
		}

	default:
		return
	}

	if m.messenger != nil {
		if err := m.messenger(ctx, event.PlayerID, reply); err != nil {
			fmt.Printf("[CHAT] Antwort fehlgeschlagen: %v\n", err)
			return
		}
	}

	m.cooldowns[cooldownKey] = now.Add(cooldown)
}
func (m *ChatMonitor) sendDiscordAlert(
	ctx context.Context,
	event ChatEvent,
	reason string,
) error {
	clean := func(s string) string {
		s = strings.ReplaceAll(s, "@", "@ ")
		s = strings.ReplaceAll(s, "`", "'")
		return strings.ReplaceAll(s, "\n", " ")
	}

	message := fmt.Sprintf(
		"**ADMIN-ANFRAGE**\n"+
			"**Spieler:** %s\n"+
			"**Spieler-ID:** %s\n"+
			"**Team:** %s\n"+
			"**Chat:** %s\n"+
			"**Grund:** %s",
		clean(event.Player),
		clean(event.PlayerID),
		clean(event.Team),
		clean(event.Channel),
		clean(reason),
	)

	payload, err := json.Marshal(map[string]any{
		"content": message,
		"allowed_mentions": map[string]any{
			"parse": []string{},
		},
	})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		m.webhookURL,
		bytes.NewReader(payload),
	)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Discord HTTP %d", resp.StatusCode)
	}

	return nil
}
