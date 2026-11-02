package main

import "os"

// effectiveStatusMode liefert die tatsaechlichen Freigaben
// fuer die Statusanzeige.
func effectiveStatusMode(cfg Config, verified bool) SeedingMode {
	if cfg.SettingsLoaded {
		return resolveEffectiveSeedingMode(
			cfg.Settings,
			verified,
			cfg.DryRun,
			cfg.PunishEnabled,
		)
	}

	// Rueckwaertskompatibilitaet ohne JSON-Konfiguration.
	effectiveDryRun := cfg.DryRun || !verified

	return SeedingMode{
		Enabled:      true,
		SendWarnings: !effectiveDryRun || os.Getenv("SEND_WARNINGS") == "true",
		CanPunish:    cfg.PunishEnabled && !effectiveDryRun,
	}
}
