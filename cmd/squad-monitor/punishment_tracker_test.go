package main

import (
	"testing"
	"time"

	"github.com/Sledro/hllrcon/seeding"
)

func TestPunishmentTrackerResetsWhenOfficerReturns(t *testing.T) {
	var tracker SquadPunishmentTracker
	start := time.Date(2026, 10, 15, 12, 0, 0, 0, time.UTC)

	members := []seeding.Player{{ID: "A"}}

	if got := tracker.EligiblePlayers(members, start); len(got) != 0 {
		t.Fatal("Keine sofortige Strafberechtigung erwartet")
	}

	if got := tracker.EligiblePlayers(members, start.Add(10*time.Minute)); len(got) != 1 {
		t.Fatal("Nach 10 Minuten muss Spieler A strafberechtigt sein")
	}

	// Officer uebernimmt die Fuehrung.
	tracker.Reset()

	// Officer verlaesst den Squad erneut.
	if got := tracker.EligiblePlayers(members, start.Add(11*time.Minute)); len(got) != 0 {
		t.Fatal("Nach Officer-Rueckkehr muss der Timer neu beginnen")
	}

	if got := tracker.EligiblePlayers(members, start.Add(20*time.Minute)); len(got) != 0 {
		t.Fatal("Alte Straf-Frist darf nicht weiterlaufen")
	}

	if got := tracker.EligiblePlayers(members, start.Add(21*time.Minute)); len(got) != 1 {
		t.Fatal("Neue Strafberechtigung erst nach weiteren 10 Minuten")
	}
}

func TestPunishmentTrackerPunishesOnlyOnce(t *testing.T) {
	var tracker SquadPunishmentTracker
	start := time.Now()
	members := []seeding.Player{{ID: "A"}}

	tracker.EligiblePlayers(members, start)

	eligible := tracker.EligiblePlayers(members, start.Add(10*time.Minute))
	if len(eligible) != 1 {
		t.Fatal("Spieler muss nach 10 Minuten strafberechtigt sein")
	}

	tracker.MarkPunished("A")

	if got := tracker.EligiblePlayers(members, start.Add(11*time.Minute)); len(got) != 0 {
		t.Fatal("Spieler darf nicht mehrfach bestraft werden")
	}
}
