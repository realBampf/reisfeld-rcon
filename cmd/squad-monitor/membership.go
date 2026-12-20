package main

import "time"

const minimumLeaderlessMembership = 10 * time.Minute

type SquadMembership struct {
	JoinedAt map[string]time.Time
}

func (m *SquadMembership) Eligible(playerID string, now time.Time) bool {
	return m.EligibleAfter(playerID, now, minimumLeaderlessMembership)
}

func (m *SquadMembership) EligibleAfter(
	playerID string,
	now time.Time,
	minimum time.Duration,
) bool {
	if minimum <= 0 {
		minimum = minimumLeaderlessMembership
	}

	if m.JoinedAt == nil {
		m.JoinedAt = make(map[string]time.Time)
	}

	since, exists := m.JoinedAt[playerID]
	if !exists {
		m.JoinedAt[playerID] = now
		return false
	}

	return now.Sub(since) >= minimum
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
