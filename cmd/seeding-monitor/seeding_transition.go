package main

// SeedingTransition merkt sich, ob Seeding zuvor aktiv war.
type SeedingTransition struct {
	initialized bool
	wasActive   bool
}

// Update meldet true genau beim Wechsel von
// aktivem Seeding zum erreichten Spielerlimit.
func (s *SeedingTransition) Update(
	playerCount int,
	limit int,
	zoneApproved bool,
) bool {
	active := zoneApproved && !seedingPaused(playerCount, limit)

	if !s.initialized {
		s.initialized = true
		s.wasActive = active
		return false
	}

	ended := s.wasActive && !active &&
		zoneApproved && seedingPaused(playerCount, limit)

	s.wasActive = active
	return ended
}

// Reset verwirft den bisherigen Seeding-Zustand.
// Nach Kartenwechsel oder Monitor-Neustart wird ein neuer
// Ausgangszustand ermittelt, ohne sofort zu broadcasten.
func (s *SeedingTransition) Reset() {
	s.initialized = false
	s.wasActive = false
}
