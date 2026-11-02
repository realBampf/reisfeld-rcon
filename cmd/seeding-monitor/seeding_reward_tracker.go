package main

import "sort"

// SeedingRewardTracker erfasst durchgehend anwesende Spieler.
// Er führt selbst keine RCON-Befehle aus.
type SeedingRewardTracker struct {
	candidates map[string]struct{}
	seen       map[string]struct{}
	observed   bool
}

func NewSeedingRewardTracker() *SeedingRewardTracker {
	return &SeedingRewardTracker{
		candidates: make(map[string]struct{}),
	}
}

// Observe verarbeitet eine vollständige, erfolgreiche Spielerabfrage.
// Neue Spieler können jederzeit während des Seedings hinzukommen.
// Fehlt ein Spieler in einer späteren Abfrage, verliert er seine
// bisherige Qualifikation für die laufende Phase.
func (t *SeedingRewardTracker) Observe(playerIDs []string) {
	present := make(map[string]struct{}, len(playerIDs))

	for _, id := range playerIDs {
		if id != "" {
			present[id] = struct{}{}
		}
	}

	if t.candidates == nil {
		t.candidates = make(map[string]struct{})
	}

	if t.observed {
		for id := range t.candidates {
			if _, ok := present[id]; !ok {
				delete(t.candidates, id)
			}
		}
	}

	for id := range present {
		// Bereits ausgeschiedene Spieler duerfen bei Rueckkehr
		// in derselben Phase nicht erneut qualifiziert werden.
		// Deshalb werden neue Kandidaten spaeter nur bei
		// nachweislich erstmaliger Anwesenheit zugelassen.
		if _, known := t.candidates[id]; !known {
			if t.seenBefore(id) {
				continue
			}
			t.candidates[id] = struct{}{}
		}
	}

	t.observed = true
}

// seen speichert alle Spieler, die jemals in dieser Phase
// beobachtet wurden.
func (t *SeedingRewardTracker) seenBefore(id string) bool {
	if t.seen == nil {
		t.seen = make(map[string]struct{})
	}
	_, ok := t.seen[id]
	if !ok {
		t.seen[id] = struct{}{}
	}
	return ok
}

// ObserveConsistent akzeptiert ausschliesslich widerspruchsfreie Snapshots.
// Bei einer kurzzeitigen Zaehlabweichung bleibt der bisherige Tracker-Zustand
// erhalten. Das beweist keine lueckenlose Anwesenheit zwischen zwei Polls;
// deshalb ist diese Logik bis auf Weiteres nur fuer Dry-Run vorgesehen.
func (t *SeedingRewardTracker) ObserveConsistent(playerIDs []string, sessionCount int) bool {
	if sessionCount < 0 || len(playerIDs) != sessionCount {
		return false
	}
	ids := make(map[string]struct{}, len(playerIDs))
	for _, id := range playerIDs {
		if id == "" {
			return false
		}
		if _, exists := ids[id]; exists {
			return false
		}
		ids[id] = struct{}{}
	}
	t.Observe(playerIDs)
	return true
}

// Eligible liefert nur bekannte Kandidaten, die auch beim
// Ende der Seedingphase noch anwesend sind.
func (t *SeedingRewardTracker) Eligible(finalPlayerIDs []string) []string {
	if !t.observed {
		return nil
	}

	result := make([]string, 0)

	for _, id := range finalPlayerIDs {
		if _, ok := t.candidates[id]; ok {
			result = append(result, id)
		}
	}

	sort.Strings(result)
	return result
}

func (t *SeedingRewardTracker) Reset() {
	t.candidates = make(map[string]struct{})
	t.seen = make(map[string]struct{})
	t.observed = false
}
