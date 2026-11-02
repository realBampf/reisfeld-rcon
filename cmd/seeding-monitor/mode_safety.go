package main

func resolveEffectiveSeedingMode(
	settings SeedingSettings,
	mapVerified bool,
	dryRun bool,
	punishAuthorized bool,
) SeedingMode {

	mode := resolveSeedingMode(settings, mapVerified)

	// Dry Run verhindert jede echte Bestrafung.
	if dryRun {
		mode.CanPunish = false
	}

	// Zusaetzliche Freigabe ueber Umgebungsvariable erforderlich.
	if !punishAuthorized {
		mode.CanPunish = false
	}

	return mode
}
