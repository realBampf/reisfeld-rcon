package vote4map

import (
	"math/rand"
	"testing"
	"time"
)

func testState() State {
	return State{Config: Defaults(), Catalog: Catalog(), History: map[string]History{}, Votes: map[string]int{}}
}
func row(rows []Candidate, id string) Candidate {
	for _, r := range rows {
		if r.ID == id {
			return r
		}
	}
	return Candidate{}
}
func TestRotationRules(t *testing.T) {
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	s := testState()
	s.Current = "wdeva_warfare_day"
	s.RoundNumber = 20
	s.Recent = []string{"wdevb_warfare_day", "wdevc_warfare_day"}
	for id := range s.Catalog {
		s.History[id] = History{Played: 3, LastRound: 15, LastPlayed: now.Add(-time.Hour)}
	}
	h := s.History["wdevg_warfare_day"]
	h.LastRound = 1
	s.History["wdevg_warfare_day"] = h
	rows := Rank(s, now)
	for _, id := range []string{s.Current, s.Recent[0], s.Recent[1]} {
		if row(rows, id).Eligible {
			t.Fatalf("excluded map eligible: %s", id)
		}
	}
	if !row(rows, "wdevg_warfare_day").Guaranteed {
		t.Fatal("oldest map not guaranteed")
	}
	for seed := int64(0); seed < 100; seed++ {
		selected := Select(rows, 4, rand.New(rand.NewSource(seed)))
		seen := map[string]bool{}
		for _, r := range selected {
			if seen[r.ID] {
				t.Fatal("duplicate candidate")
			}
			seen[r.ID] = true
		}
		if len(selected) != 4 || !seen["wdevg_warfare_day"] {
			t.Fatal("guarantee/pool size")
		}
	}
	delete(s.History, "wdevf_warfare_day")
	if !row(Rank(s, now), "wdevf_warfare_day").Guaranteed {
		t.Fatal("never played not preferred")
	}
	s.Config.Options = 6
	rows = Rank(s, now)
	if !row(rows, s.Recent[0]).Eligible || !row(rows, s.Recent[1]).Eligible || row(rows, s.Current).Eligible {
		t.Fatal("small pool relaxation")
	}
	s.Config.Pool = []string{s.Current, "wdevb_warfare_day"}
	if len(Select(Rank(s, now), 6, rand.New(rand.NewSource(1)))) != 1 {
		t.Fatal("admin exclusions relaxed")
	}
}
func TestPriorityRoundsDominateDowntimeAndPopularity(t *testing.T) {
	s := testState()
	s.RoundNumber = 10
	now := time.Now()
	a, b := "wdeva_warfare_day", "wdevb_warfare_day"
	s.History[a] = History{Played: 1, LastRound: 1, LastPlayed: now}
	s.History[b] = History{Played: 1000, Wins: 10000, LastRound: 2, LastPlayed: now.AddDate(-10, 0, 0), Misses: 1000}
	r := Rank(s, now)
	if row(r, a).Priority <= row(r, b).Priority {
		t.Fatal("time/popularity outweighed rounds")
	}
	s.History[b] = History{Played: 1, LastRound: 1, LastPlayed: now, Misses: 5}
	r = Rank(s, now)
	if row(r, b).Priority <= row(r, a).Priority {
		t.Fatal("unsuccessful nomination bonus missing")
	}
	s.Catalog["verified_offensive"] = Map{"verified_offensive", "Server supplied", "Offensive"}
	if row(Rank(s, now), "verified_offensive").Eligible {
		t.Fatal("default pool includes non-Warfare")
	}
}
func TestTally(t *testing.T) {
	b := Ballot{Candidates: []Candidate{{Map: Map{ID: "a"}, Priority: 10}, {Map: Map{ID: "b"}, Priority: 20}}, MinVotes: 1}
	if Tally(&b, map[string]int{}, rand.New(rand.NewSource(1))) != "" {
		t.Fatal("winner without votes")
	}
	if Tally(&b, map[string]int{"p1": 0, "p2": 1, "invalid": 99}, rand.New(rand.NewSource(1))) != "b" || b.Total != 2 {
		t.Fatal("tie or invalid vote")
	}
	b.Candidates[0].Priority = 20
	seen := map[string]bool{}
	for i := int64(0); i < 50; i++ {
		seen[Tally(&b, map[string]int{"p1": 0, "p2": 1}, rand.New(rand.NewSource(i)))] = true
	}
	if len(seen) != 2 {
		t.Fatal("identical priorities did not use random tiebreak")
	}
}
func TestSimulation1000Rounds(t *testing.T) { simulateRounds(t, false) }

// This is an explicit counterexample, not a claim that nominations can force
// actual play under majority voting. The product keeps the specified majority.
func TestSimulation1000RoundsAdversarialMajorityLimit(t *testing.T) { simulateRounds(t, true) }
func simulateRounds(t *testing.T, adversarial bool) {
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	s := testState()
	s.Current = "wdeva_warfare_day"
	s.History[s.Current] = History{Played: 1, LastPlayed: now}
	rng := rand.New(rand.NewSource(20261209))
	played, nominated, lastSeen, maxGap := map[string]int{}, map[string]int{}, map[string]int{}, map[string]int{}
	for round := 1; round <= 1000; round++ {
		s.RoundNumber = round
		rows := Rank(s, now)
		candidates := Select(rows, 4, rng)
		if len(candidates) != 4 {
			t.Fatal("incomplete ballot")
		}
		for _, c := range candidates {
			nominated[c.ID]++
			h := s.History[c.ID]
			h.Nominations++
			s.History[c.ID] = h
		}
		// Unequal popularity (1:2:4:8:12:18:24); each map has nonzero support.
		weights := map[string]int{"wdeva_warfare_day": 1, "wdevb_warfare_day": 2, "wdevc_warfare_day": 4, "wdevd_warfare_day": 8, "wdeve_warfare_day": 12, "wdevf_warfare_day": 18, "wdevg_warfare_day": 24}
		if !adversarial {
			weights = map[string]int{"wdeva_warfare_day": 8, "wdevb_warfare_day": 9, "wdevc_warfare_day": 10, "wdevd_warfare_day": 11, "wdeve_warfare_day": 12, "wdevf_warfare_day": 13, "wdevg_warfare_day": 14}
		}
		votes := map[string]int{}
		sum := 0
		for _, c := range candidates {
			sum += weights[c.ID]
		}
		for player := 0; player < 40; player++ {
			pick := rng.Intn(sum)
			for i, c := range candidates {
				pick -= weights[c.ID]
				if pick < 0 {
					votes[string(rune(player+100))] = i
					break
				}
			}
		}
		b := Ballot{Candidates: candidates, MinVotes: 1}
		winner := Tally(&b, votes, rng)
		if winner == s.Current || winner == "" {
			t.Fatal("invalid winner")
		}
		for _, c := range candidates {
			h := s.History[c.ID]
			if c.ID == winner {
				h.Wins++
			} else {
				h.Misses++
			}
			s.History[c.ID] = h
		}
		gap := round - lastSeen[winner]
		if gap > maxGap[winner] {
			maxGap[winner] = gap
		}
		lastSeen[winner] = round
		played[winner]++
		s.Recent = append([]string{s.Current}, s.Recent...)
		if len(s.Recent) > 20 {
			s.Recent = s.Recent[:20]
		}
		s.Current = winner
		h := s.History[winner]
		h.Played++
		h.LastPlayed = now
		h.LastRound = round
		h.Misses = 0
		s.History[winner] = h
		now = now.Add(90 * time.Minute)
	}
	starved := 0
	for id := range s.Catalog {
		tail := 1000 - lastSeen[id]
		if tail > maxGap[id] {
			maxGap[id] = tail
		}
		t.Logf("%s played=%d nominated=%d max_absence=%d", id, played[id], nominated[id], maxGap[id])
		if nominated[id] == 0 {
			t.Errorf("map not nominated: %s", id)
		}
		if played[id] == 0 {
			starved++
		}
		if !adversarial && (played[id] == 0 || maxGap[id] > 250) {
			t.Errorf("map starved: %s", id)
		}
	}
	if adversarial && starved == 0 {
		t.Fatal("expected strong-popularity counterexample changed; update documented simulation")
	}
}
