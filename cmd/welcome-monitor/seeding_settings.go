package main

import (
	"encoding/json"
	"os"
	"strings"

	"github.com/Sledro/hllrcon/seeding"
)

type welcomeSeedingSettings struct {
	Enabled     bool   `json:"enabled"`
	Mode        string `json:"mode"`
	PlayerLimit int    `json:"playerLimit"`
}

func loadWelcomeSeedingSettings(path string) (welcomeSeedingSettings, error) {
	var settings welcomeSeedingSettings

	data, err := os.ReadFile(path)
	if err != nil {
		return settings, err
	}

	err = json.Unmarshal(data, &settings)
	return settings, err
}

func shouldShowSeedingRules(
	session seeding.ServerSession,
	settings welcomeSeedingSettings,
) bool {
	return settings.Enabled &&
		settings.Mode != "off" &&
		settings.PlayerLimit > 0 &&
		session.PlayerCount < settings.PlayerLimit &&
		seeding.IsVerifiedMap(session.MapID) &&
		strings.EqualFold(session.GameMode, "Warfare")
}
