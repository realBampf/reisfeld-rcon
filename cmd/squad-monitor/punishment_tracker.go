package main

import (
	"time"

	"github.com/Sledro/hllrcon/seeding"
)

type SquadPunishmentTracker struct {
	Membership SquadMembership
	Punished   map[string]bool
}

func (s *SquadPunishmentTracker) EligiblePlayers(
	members []seeding.Player,
	now time.Time,
) []seeding.Player {
	return s.EligiblePlayersAfter(members, now, minimumLeaderlessMembership)
}

func (s *SquadPunishmentTracker) EligiblePlayersAfter(
	members []seeding.Player,
	now time.Time,
	minimum time.Duration,
) []seeding.Player {
	if s.Punished == nil {
		s.Punished = make(map[string]bool)
	}

	active := make(map[string]bool)
	eligible := make([]seeding.Player, 0)

	for _, p := range members {
		if p.ID == "" {
			continue
		}

		active[p.ID] = true

		if s.Membership.EligibleAfter(p.ID, now, minimum) && !s.Punished[p.ID] {
			eligible = append(eligible, p)
		}
	}

	s.Membership.Sync(active)

	for id := range s.Punished {
		if !active[id] {
			delete(s.Punished, id)
		}
	}

	return eligible
}

func (s *SquadPunishmentTracker) MarkPunished(playerID string) {
	if s.Punished == nil {
		s.Punished = make(map[string]bool)
	}
	s.Punished[playerID] = true
}

func (s *SquadPunishmentTracker) Reset() {
	s.Membership.Reset()
	clear(s.Punished)
}
