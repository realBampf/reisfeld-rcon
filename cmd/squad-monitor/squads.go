package main

import (
	"strings"

	"github.com/Sledro/hllrcon/seeding"
)

const (
	roleOfficer   = 9
	roleCommander = 20
)

type SquadKey struct {
	Team         int
	PlatoonIndex int
	Platoon      string
}

type Squad struct {
	Key       SquadKey
	Members   []seeding.Player
	HasLeader bool
}

func detectSquads(players []seeding.Player) map[SquadKey]*Squad {
	squads := make(map[SquadKey]*Squad)

	for _, p := range players {
		name := strings.TrimSpace(p.Platoon)

		// Commander und Spieler ohne Squad ignorieren.
		if p.Role == roleCommander || name == "" {
			continue
		}

		key := SquadKey{
			Team:         p.Team,
			PlatoonIndex: p.PlatoonIndex,
			Platoon:      name,
		}

		squad, exists := squads[key]
		if !exists {
			squad = &Squad{Key: key}
			squads[key] = squad
		}

		squad.Members = append(squad.Members, p)

		if isLeadershipRole(p.Role) {
			squad.HasLeader = true
		}
	}

	return squads
}

func isLeadershipRole(role int) bool {
	switch role {
	case 4, 9, 12, 14, 17:
		return true
	default:
		return false
	}
}
