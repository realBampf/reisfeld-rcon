package main

import (
	"context"
	"log"
	"reflect"
	"strings"
	"time"
)

func (m *ChatMonitor) ReloadSettings(path string) {
	cfg, err := loadChatSettings(path)
	if err != nil {
		if !m.configErrorLogged {
			log.Printf("[CHAT CONFIG] Fehler: %v", err)
			m.configErrorLogged = true
		}
		return
	}

	m.configErrorLogged = false

	if m.settings != nil && reflect.DeepEqual(*m.settings, cfg) {
		return
	}

	m.settings = &cfg
	log.Printf("[CHAT CONFIG] Einstellungen geladen | Befehle=%d", len(cfg.Commands))
}

func (m *ChatMonitor) handleConfiguredCommand(
	ctx context.Context,
	event ChatEvent,
	cmd Command,
	now time.Time,
) {
	name := strings.TrimPrefix(cmd.Name, "!")
	if name == "report" {
		name = "admin"
	}

	settings, exists := m.settings.Commands[name]
	if !exists || !settings.Enabled {
		return
	}

	key := event.PlayerID + "|!" + name
	if until, exists := m.cooldowns[key]; exists && now.Before(until) {
		return
	}

	cooldown := time.Duration(settings.CooldownSeconds) * time.Second

	if name == "admin" {
		reason := strings.TrimSpace(cmd.Args)

		if m.webhookURL == "" {
			m.replyToPlayer(ctx, event.PlayerID, "Admin-Meldungen derzeit nicht verfuegbar.")
			return
		}
		if reason == "" {
			m.replyToPlayer(ctx, event.PlayerID, "Verwendung: !admin GRUND")
			return
		}
		if len(reason) > 400 {
			m.replyToPlayer(ctx, event.PlayerID, "Meldung zu lang (max. 400 Zeichen).")
			return
		}

		if cooldown < 30*time.Second {
			cooldown = 30 * time.Second
		}

		m.cooldowns[key] = now.Add(cooldown)

		if err := m.sendDiscordAlert(ctx, event, reason); err != nil {
			log.Printf("[CHAT] Admin-Alarm fehlgeschlagen: %v", err)
			m.replyToPlayer(ctx, event.PlayerID, "Admin-Meldung konnte nicht gesendet werden.")
			return
		}

		m.replyToPlayer(ctx, event.PlayerID, "Deine Meldung wurde an das Admin-Team gesendet.")
		return
	}

	if m.replyToPlayer(ctx, event.PlayerID, renderConfiguredReply(name, settings.Reply)) {
		m.cooldowns[key] = now.Add(cooldown)
	}
}

func (m *ChatMonitor) replyToPlayer(
	ctx context.Context,
	playerID string,
	message string,
) bool {
	if m.messenger == nil {
		return false
	}

	if err := m.messenger(ctx, playerID, message); err != nil {
		log.Printf("[CHAT] MessagePlayer fehlgeschlagen: %v", err)
		return false
	}
	return true
}
