package main

type SeedingMode struct {
	Enabled      bool
	SendWarnings bool
	CanPunish    bool
}

func resolveSeedingMode(
	settings SeedingSettings,
	mapVerified bool,
) SeedingMode {

	result := SeedingMode{}

	if !settings.Enabled || settings.Mode == "off" {
		return result
	}

	switch settings.Mode {
	case "observe":
		result.Enabled = true

	case "warn_only":
		result.Enabled = true
		result.SendWarnings = settings.SendWarnings

	case "live":
		result.Enabled = true
		result.SendWarnings = settings.SendWarnings
		result.CanPunish = settings.PunishEnabled && mapVerified
	}

	return result
}
