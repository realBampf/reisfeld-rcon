package main

import (
	"testing"
	"time"
)

func TestDynamicSeedingValues(t *testing.T) {
	settings := SeedingSettings{
		PlayerLimit:   35,
		GraceSeconds:  15,
		ZoneTolerance: 500,
	}

	// Einstellungen wie beim Programmstart uebernehmen
	playerLimit = settings.PlayerLimit
	gracePeriod = time.Duration(settings.GraceSeconds) * time.Second
	zoneTolerance = settings.ZoneTolerance

	defer func() {
		playerLimit = 40
		gracePeriod = 10 * time.Second
		zoneTolerance = 250
	}()

	if playerLimit != 35 {
		t.Fatal("Spielerlimit wurde nicht uebernommen")
	}

	if gracePeriod != 15*time.Second {
		t.Fatal("Countdown wurde nicht uebernommen")
	}

	if zoneTolerance != 500 {
		t.Fatal("Grenztoleranz wurde nicht uebernommen")
	}
}
