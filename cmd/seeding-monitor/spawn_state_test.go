package main

import (
	"testing"
	"time"

	"github.com/Sledro/hllrcon/seeding"
)

func spawnTestPlayer(team int, x, y, z float64) seeding.Player {
	p := seeding.Player{Team: team}
	p.WorldPosition.X = x
	p.WorldPosition.Y = y
	p.WorldPosition.Z = z
	return p
}

func TestSpawnState(t *testing.T) {
	start := time.Now()
	initial := spawnTestPlayer(6, -93152, -42384, 761)

	t.Run("Vor erstem Spawn gesperrt", func(t *testing.T) {
		state := NewSpawnState(initial, start)

		if state.Update(initial, start.Add(120*time.Second)) {
			t.Fatal("Ungespawnter Spieler darf nicht freigegeben werden")
		}
	})

	t.Run("Positionssprung startet Schutzzeit", func(t *testing.T) {
		state := NewSpawnState(initial, start)
		spawned := spawnTestPlayer(6, 96605, -41204, 273)

		if state.Update(spawned, start.Add(10*time.Second)) {
			t.Fatal("Sofortige Freigabe nach Positionssprung")
		}
		if state.Update(spawned, start.Add(69*time.Second)) {
			t.Fatal("Freigabe vor Ablauf der Schutzzeit")
		}
		if !state.Update(spawned, start.Add(70*time.Second)) {
			t.Fatal("Keine Freigabe nach 60 Sekunden")
		}
	})

	t.Run("Teamwechsel setzt Erkennung zurück", func(t *testing.T) {
		state := NewSpawnState(initial, start)
		usa := spawnTestPlayer(1, 98832, -37010, 127)

		if state.Update(usa, start.Add(10*time.Second)) {
			t.Fatal("Teamwechsel darf keinen Spawn bestätigen")
		}
		if state.SpawnSuspected {
			t.Fatal("Teamwechsel hat Spawn-Erkennung nicht zurückgesetzt")
		}
		if state.Team != 1 {
			t.Fatal("Teamwechsel nicht übernommen")
		}
	})

	t.Run("Redeploy wird nicht freigegeben", func(t *testing.T) {
		state := NewSpawnState(initial, start)
		spawned := spawnTestPlayer(6, 96605, -41204, 273)
		redeployed := spawnTestPlayer(6, 0, 0, 0)

		state.Update(spawned, start.Add(10*time.Second))

		if state.Update(redeployed, start.Add(90*time.Second)) {
			t.Fatal("Redeploy darf nicht freigegeben werden")
		}
	})
}

func TestSpawnStateResetAfterRedeploy(t *testing.T) {
	start := time.Now()

	initial := spawnTestPlayer(6, -93152, -42384, 761)
	spawned := spawnTestPlayer(6, 96605, -41204, 273)
	redeployed := spawnTestPlayer(6, 0, 0, 0)

	state := NewSpawnState(initial, start)

	// Ersten Spawn erkennen und Schutzzeit abwarten.
	state.Update(spawned, start.Add(10*time.Second))

	if !state.Update(spawned, start.Add(70*time.Second)) {
		t.Fatal("Erster Spawn wurde nicht freigegeben")
	}

	// Nach Redeploy muss die Freigabe verschwinden.
	if state.Update(redeployed, start.Add(80*time.Second)) {
		t.Fatal("Redeploy darf nicht freigegeben sein")
	}

	if state.SpawnSuspected {
		t.Fatal("Spawn-Zustand wurde nicht zurueckgesetzt")
	}

	// Respawn: Schutzzeit beginnt erneut.
	if state.Update(spawned, start.Add(90*time.Second)) {
		t.Fatal("Respawn wurde sofort freigegeben")
	}

	if state.Update(spawned, start.Add(149*time.Second)) {
		t.Fatal("Respawn vor Ablauf der Schutzzeit freigegeben")
	}

	if !state.Update(spawned, start.Add(150*time.Second)) {
		t.Fatal("Respawn nach 60 Sekunden nicht freigegeben")
	}
}
