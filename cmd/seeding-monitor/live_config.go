package main

import (
	"fmt"
	"github.com/Sledro/hllrcon/internal/monitorconfig"
	"log"
	"time"
)

func loadLiveSeedingConfig(cfg *Config) (monitorconfig.Config, bool, error) {
	settings, err := monitorconfig.Load("seeding")
	if err != nil {
		return settings, false, err
	}
	changed := !cfg.SettingsLoaded || cfg.Settings != settings
	cfg.Settings = settings
	cfg.SettingsLoaded = true
	playerLimit = settings.PlayerLimit
	gracePeriod = time.Duration(settings.GraceSeconds) * time.Second
	zoneTolerance = settings.ZoneTolerance
	if changed {
		log.Printf("[SEEDING-CONFIG] Uebernommen | Aktiv=%t | Modus=%s | Spielerlimit=%d | Countdown=%ds | Toleranz=%.0f | Warnungen=%t | Punish=%t", settings.Enabled, settings.Mode, playerLimit, settings.GraceSeconds, zoneTolerance, settings.SendWarnings, settings.PunishEnabled)
	}
	return settings, changed, nil
}
func configuredSeedingWarning(settings SeedingSettings, canPunish bool) string {
	text := monitorconfig.Render("[DE] "+settings.WarningMessageDE+" [EN] "+settings.WarningMessageEN, settings)
	text += fmt.Sprintf("\n[DE] Seeding unter %d Spielern. Rueckkehr innerhalb von %d Sekunden.\n[EN] Seeding below %d players. Return within %d seconds.", settings.PlayerLimit, settings.GraceSeconds, settings.PlayerLimit, settings.GraceSeconds)
	if canPunish {
		text += "\n[DE] Bei weiterem Regelverstoss erfolgt eine Bestrafung. [EN] Continued violations result in punishment."
	} else {
		text += "\n[DE] Automatische Bestrafung deaktiviert. [EN] Automatic punishment disabled."
	}
	return text
}
