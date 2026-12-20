package main

import (
	"fmt"
	"strings"
)

func initialSquadWarningWithMinutes(minutes int) string {
	deUnit := "Minuten"
	enUnit := "minutes"

	if minutes == 1 {
		deUnit = "Minute"
		enUnit = "minute"
	}

	return strings.NewReplacer(
		"Sonst erfolgt in 10 Minuten eine Bestrafung!",
		fmt.Sprintf("Sonst erfolgt in %d %s eine Bestrafung!", minutes, deUnit),
		"Punishment in 10 minutes!",
		fmt.Sprintf("Punishment in %d %s!", minutes, enUnit),
	).Replace(initialSquadWarning())
}
