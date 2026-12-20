package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Sledro/hllrcon/internal/monitorconfig"
	"os"
	"strings"
)

type SeedingSettings = monitorconfig.Config

func loadSeedingSettings(path string) (SeedingSettings, error) {
	var settings SeedingSettings

	data, err := os.ReadFile(path)
	if err != nil {
		return settings, fmt.Errorf("Konfigurationsdatei nicht lesbar: %w", err)
	}

	if err := json.Unmarshal(data, &settings); err != nil {
		return settings, fmt.Errorf("Ungueltiges JSON: %w", err)
	}

	if settings.PlayerLimit < 1 || settings.PlayerLimit > 100 {
		return settings, errors.New("playerLimit muss zwischen 1 und 100 liegen")
	}

	if settings.GraceSeconds < 5 || settings.GraceSeconds > 120 {
		return settings, errors.New("graceSeconds muss zwischen 5 und 120 liegen")
	}

	if settings.ZoneTolerance < 0 || settings.ZoneTolerance > 5000 {
		return settings, errors.New("zoneTolerance muss zwischen 0 und 5000 liegen")
	}

	switch settings.Mode {
	case "off", "observe", "warn_only", "live":
	default:
		return settings, errors.New("Ungueltiger Betriebsmodus")
	}

	if settings.Mode == "live" && !settings.PunishEnabled {
		return settings, errors.New("Live-Modus erfordert punishEnabled=true")
	}

	if settings.Mode != "live" && settings.PunishEnabled {
		return settings, errors.New("Punishment ist nur im Live-Modus erlaubt")
	}

	if settings.SendWarnings &&
		(strings.TrimSpace(settings.WarningMessageDE) == "" ||
			strings.TrimSpace(settings.WarningMessageEN) == "") {
		return settings, errors.New("Beide Warntexte sind erforderlich")
	}

	return settings, nil
}
