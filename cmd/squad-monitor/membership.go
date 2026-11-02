package main

import "time"

const minimumLeaderlessMembership = 10 * time.Minute

// SquadMembership merkt sich, seit wann ein Spieler
// ununterbrochen zum fuehrungslosen Squad gehoert.
type SquadMembership struct {
	JoinedAt map[string]time.Time
}

func (m *SquadMembership) Eligible(
	playerID string,
	now time.Time,
) bool {
	if m.JoinedAt == nil {
		m.JoinedAt = make(map[string]time.Time)
	}

	since, exists := m.JoinedAt[playerID]
	if !exists {
		m.JoinedAt[playerID] = now
		return false
	}

	return now.Sub(since) >= minimumLeaderlessMembership
}

func (m *SquadMembership) Sync(activeIDs map[string]bool) {
	for id := range m.JoinedAt {
		if !activeIDs[id] {
			delete(m.JoinedAt, id)
		}
	}
}

func (m *SquadMembership) Reset() {
	clear(m.JoinedAt)
}
