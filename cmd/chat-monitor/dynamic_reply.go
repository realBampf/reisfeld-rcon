package main

import (
	"github.com/Sledro/hllrcon/internal/monitorconfig"
	"strings"
)

func renderConfiguredReply(name, text string) string {
	if name != "seed" && !strings.Contains(text, "{seedingRules}") && !strings.Contains(text, "{playerLimit}") && !strings.Contains(text, "{graceSeconds}") {
		return text
	}
	cfg, err := monitorconfig.Load("seeding")
	if err != nil {
		return "[DE] Aktuelle Seeding-Konfiguration nicht verfuegbar. [EN] Current seeding configuration unavailable."
	}
	if text == "SEEDING\nBis 40 Spieler nur um den mittleren Punkt kaempfen.\nFeindliche Sektoren nicht betreten." {
		text = "SEEDING\n{seedingRules}"
	}
	rules := monitorconfig.SeedingRules(cfg)
	hasRules := strings.Contains(text, "{seedingRules}")
	result := strings.ReplaceAll(monitorconfig.Render(text, cfg), "{seedingRules}", rules)
	if name == "seed" && !hasRules {
		result += "\n" + rules
	}
	return result
}
