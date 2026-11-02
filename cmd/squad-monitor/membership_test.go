package main

import (
	"testing"
	"time"
)

func TestSquadMembership(t *testing.T) {
	var membership SquadMembership
	start := time.Date(2026, 10, 15, 12, 0, 0, 0, time.UTC)

	if membership.Eligible("A", start) {
		t.Fatal("Neues Mitglied darf nicht sofort bestraft werden")
	}

	if membership.Eligible("A", start.Add(9*time.Minute)) {
		t.Fatal("Mitglied ist noch keine 10 Minuten dabei")
	}

	if !membership.Eligible("A", start.Add(10*time.Minute)) {
		t.Fatal("Mitglied ist nach 10 Minuten berechtigt")
	}

	if membership.Eligible("B", start.Add(10*time.Minute)) {
		t.Fatal("Spaet beigetretenes Mitglied darf nicht bestraft werden")
	}

	membership.Sync(map[string]bool{"B": true})

	if membership.Eligible("A", start.Add(11*time.Minute)) {
		t.Fatal("Ausgeschiedenes Mitglied muss neuen Timer erhalten")
	}

	membership.Reset()

	if membership.Eligible("B", start.Add(20*time.Minute)) {
		t.Fatal("Nach Reset muss neuer Timer gelten")
	}
}
