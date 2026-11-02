package main

type SeedingEvent string

const (
	SeedingNoChange SeedingEvent = ""
	SeedingStarted  SeedingEvent = "started"
	SeedingEnded    SeedingEvent = "ended"
)

type SeedingPhaseTracker struct {
	initialized bool
	active      bool
}

func (s *SeedingPhaseTracker) Update(
	playerCount int,
	limit int,
	zoneApproved bool,
) SeedingEvent {
	if !zoneApproved {
		s.initialized = false
		return SeedingNoChange
	}

	active := playerCount < limit

	if !s.initialized {
		s.initialized = true
		s.active = active
		return SeedingNoChange
	}

	if s.active == active {
		return SeedingNoChange
	}

	s.active = active

	if active {
		return SeedingStarted
	}

	return SeedingEnded
}

func (s *SeedingPhaseTracker) Reset() {
	s.initialized = false
	s.active = false
}
