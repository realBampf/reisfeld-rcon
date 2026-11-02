package main

import "testing"

func TestSeedingTransitionMapReset(t *testing.T) {
	var transition SeedingTransition

	// Karte A: Seeding aktiv.
	if transition.Update(35, 40, true) {
		t.Fatal("Unerwarteter Broadcast beim Start")
	}

	// Kartenwechsel: Alten Zustand zuruecksetzen.
	transition.Reset()

	// Karte B beginnt mit 40 Spielern.
	// Es darf keine Abschlussmeldung erscheinen.
	if transition.Update(40, 40, true) {
		t.Fatal("Broadcast direkt nach Kartenwechsel")
	}

	// Spielerzahl sinkt: Seeding wird aktiv.
	if transition.Update(39, 40, true) {
		t.Fatal("Broadcast bei Reaktivierung")
	}

	// Spielerzahl erreicht erneut 40.
	if !transition.Update(40, 40, true) {
		t.Fatal("Broadcast bei erneutem Seeding-Ende fehlt")
	}

	// Bei unveraenderter Spielerzahl nicht wiederholen.
	if transition.Update(40, 40, true) {
		t.Fatal("Doppelter Broadcast")
	}
}
