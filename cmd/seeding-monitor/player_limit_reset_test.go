package main

import (
	"testing"
	"time"
)

func TestPlayerLimitClearsCountdowns(t *testing.T) {
	warnings := map[string]*Warning{
		"player-1": {
			Name:    "Testspieler 1",
			Started: time.Now(),
			Team:    6,
		},
		"player-2": {
			Name:    "Testspieler 2",
			Started: time.Now(),
			Team:    1,
		},
	}

	// 39 Spieler: Automod aktiv, Timer bleiben erhalten.
	if pauseSeedingAndClearWarnings(39, 40, warnings) {
		t.Fatal("Bei 39 Spielern unerwartet pausiert")
	}
	if len(warnings) != 2 {
		t.Fatal("Countdowns bei 39 Spielern geloescht")
	}

	// 40 Spieler: Automod pausiert, alle Timer geloescht.
	if !pauseSeedingAndClearWarnings(40, 40, warnings) {
		t.Fatal("Bei 40 Spielern nicht pausiert")
	}
	if len(warnings) != 0 {
		t.Fatal("Nicht alle Countdown-Timer geloescht")
	}

	// 41 Spieler: Automod bleibt pausiert.
	if !pauseSeedingAndClearWarnings(41, 40, warnings) {
		t.Fatal("Bei 41 Spielern nicht pausiert")
	}

	// 39 Spieler: Automod darf wieder starten.
	if pauseSeedingAndClearWarnings(39, 40, warnings) {
		t.Fatal("Bei 39 Spielern weiterhin pausiert")
	}
	if len(warnings) != 0 {
		t.Fatal("Alte Countdown-Timer wiederhergestellt")
	}
}
