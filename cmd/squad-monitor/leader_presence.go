package main

type LeaderPresence struct {
	Initialized   bool
	HadLeader     bool
	MissingChecks int
}

func (s *LeaderPresence) ConfirmLeaderless(hasLeader bool) bool {
	if hasLeader {
		s.Initialized = true
		s.HadLeader = true
		s.MissingChecks = 0
		return false
	}

	if !s.Initialized {
		s.Initialized = true
		return true
	}

	if !s.HadLeader {
		return true
	}

	s.MissingChecks++

	if s.MissingChecks >= 2 {
		s.HadLeader = false
		return true
	}

	return false
}
