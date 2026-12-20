package main

import (
    "strings"
    "testing"
)

func TestDynamicSquadWarning(t *testing.T) {
    msg := initialSquadWarningWithMinutes(5)

    for _, expected := range []string{
        "Sonst erfolgt in 5 Minuten eine Bestrafung!",
        "Punishment in 5 minutes!",
    } {
        if !strings.Contains(msg, expected) {
            t.Errorf("Warntext fehlt: %s", expected)
        }
    }

    if strings.Contains(msg, "10 Minuten") ||
        strings.Contains(msg, "10 minutes") {
        t.Error("Veraltete 10-Minuten-Angabe gefunden")
    }
}
