package main

import "time"

type SquadAction string

const (
	ActionNone    SquadAction = ""
	ActionWarning SquadAction = "warning"
	ActionPunish  SquadAction = "punish"
)

type SquadState struct {
	LeaderlessSince time.Time
	LastWarning     time.Time
	Punished        bool
}

func (s *SquadState) Update(now time.Time, hasLeader bool) SquadAction {
	if hasLeader {
		*s = SquadState{}
		return ActionNone
	}

	if s.LeaderlessSince.IsZero() {
		s.LeaderlessSince = now
		s.LastWarning = now
		return ActionWarning
	}

	elapsed := now.Sub(s.LeaderlessSince)

	// Erste Erinnerung nach 5 Minuten.
	if elapsed >= 5*time.Minute &&
		elapsed < 10*time.Minute &&
		now.Sub(s.LastWarning) >= time.Minute {

		s.LastWarning = now
		return ActionWarning
	}

	// Einmalige Bestrafung nach 10 Minuten.
	if elapsed >= 10*time.Minute && !s.Punished {
		s.Punished = true
		return ActionPunish
	}

	return ActionNone
}
