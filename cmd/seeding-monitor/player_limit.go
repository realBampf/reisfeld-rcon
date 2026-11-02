package main

// seedingPaused prueft, ob das Spielerlimit erreicht ist.
// Ab exakt 40 Spielern wird bei einem Limit von 40 pausiert.
func seedingPaused(playerCount int, limit int) bool {
	if limit <= 0 {
		return true
	}

	return playerCount >= limit
}

// pauseSeedingAndClearWarnings verwirft bei Erreichen des Limits
// alle laufenden Verwarnungen und Countdown-Timer.
func pauseSeedingAndClearWarnings(
	playerCount int,
	limit int,
	warnings map[string]*Warning,
) bool {
	if !seedingPaused(playerCount, limit) {
		return false
	}

	clear(warnings)
	return true
}
