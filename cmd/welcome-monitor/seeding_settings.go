package main

import (
	"github.com/Sledro/hllrcon/internal/monitorconfig"
	"strings"

	"github.com/Sledro/hllrcon/seeding"
)

type welcomeSeedingSettings = monitorconfig.Config

func loadWelcomeSeedingSettings(_ string) (welcomeSeedingSettings, error) {
	return monitorconfig.Load("seeding")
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
