package main

import (
	"log"
	"math"
	"time"

	"github.com/Sledro/hllrcon/seeding"
)

type SpawnState struct {
	Team           int
	InitialX       float64
	InitialY       float64
	InitialZ       float64
	FirstSeen      time.Time
	PossibleSpawn  time.Time
	SpawnSuspected bool
}

const spawnMovementThreshold = 5000.0
const postSpawnGrace = 60 * time.Second

func NewSpawnState(p seeding.Player, now time.Time) SpawnState {
	return SpawnState{
		Team:      p.Team,
		InitialX:  p.WorldPosition.X,
		InitialY:  p.WorldPosition.Y,
		InitialZ:  p.WorldPosition.Z,
		FirstSeen: now,
	}
}

func (s *SpawnState) Update(p seeding.Player, now time.Time) bool {
	if p.Team != s.Team {
		*s = NewSpawnState(p, now)
		return false
	}

	if seeding.IsRedeployed(p) {
		s.SpawnSuspected = false
		s.PossibleSpawn = time.Time{}
		s.InitialX = 0
		s.InitialY = 0
		s.InitialZ = 0
		return false
	}

	if !s.SpawnSuspected {
		dx := p.WorldPosition.X - s.InitialX
		dy := p.WorldPosition.Y - s.InitialY
		distance := math.Hypot(dx, dy)

		if distance < spawnMovementThreshold {
			return false
		}

		log.Printf("[SPAWN-DEBUG] Spieler %s | ID %s | Team %d | Start X %.0f Y %.0f | Jetzt X %.0f Y %.0f | Distanz %.0f",
			p.Name, p.ID, p.Team, s.InitialX, s.InitialY,
			p.WorldPosition.X, p.WorldPosition.Y, distance)

		s.PossibleSpawn = now
		s.SpawnSuspected = true
		return false
	}

	return now.Sub(s.PossibleSpawn) >= postSpawnGrace
}
