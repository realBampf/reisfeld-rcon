package main

import (
	"testing"

	"github.com/Sledro/hllrcon/seeding"
)

func testPlayer(id string, team, index, role int, platoon string) seeding.Player {
	return seeding.Player{
		ID:           id,
		Team:         team,
		PlatoonIndex: index,
		Platoon:      platoon,
		Role:         role,
	}
}

func TestDetectSquads(t *testing.T) {
	players := []seeding.Player{
		testPlayer("1", 1, 1, 9, "Able"),
		testPlayer("2", 1, 1, 1, "Able"),
		testPlayer("3", 1, 2, 1, "Baker"),
		testPlayer("4", 1, 2, 2, "Baker"),
		testPlayer("5", 6, 1, 9, "Able"),
		testPlayer("6", 6, 1, 1, "Able"),
		testPlayer("7", 1, 0, 20, ""),
		testPlayer("8", 1, 0, 1, ""),
	}

	squads := detectSquads(players)

	if len(squads) != 3 {
		t.Fatalf("Erwartet: 3 Squads, erhalten: %d", len(squads))
	}

	for key, squad := range squads {
		if len(squad.Members) != 2 {
			t.Errorf("Squad %v: erwartet 2 Mitglieder, erhalten %d",
				key, len(squad.Members))
		}

		if key.Team == 1 && key.PlatoonIndex == 2 && squad.HasLeader {
			t.Error("Baker wurde faelschlich als gefuehrt erkannt")
		}

		if key.PlatoonIndex == 1 && !squad.HasLeader {
			t.Errorf("Squad %v hat Officer, wurde aber als fuehrungslos erkannt", key)
		}
	}
}

func TestCommanderIsNotSquadLeader(t *testing.T) {
	players := []seeding.Player{
		testPlayer("1", 1, 2, 20, "Baker"),
		testPlayer("2", 1, 2, 1, "Baker"),
	}

	squads := detectSquads(players)

	for _, squad := range squads {
		if squad.HasLeader {
			t.Fatal("Commander darf nicht als Squadlead zaehlen")
		}
	}
}
