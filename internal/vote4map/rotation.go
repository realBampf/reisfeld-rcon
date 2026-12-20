package vote4map

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
	"time"
)

// Rank uses completed observed rounds first. Time is bounded to a fractional
// round, so downtime cannot outrank even one extra round of absence.
func Rank(s State, now time.Time) []Candidate {
	pool := map[string]bool{}
	for _, id := range s.Config.Pool {
		pool[id] = true
	}
	recent := map[string]int{}
	for i, id := range s.Recent {
		if _, ok := recent[id]; !ok {
			recent[id] = i
		}
	}
	rows := []Candidate{}
	for id, m := range s.Catalog {
		h := s.History[id]
		age := s.RoundNumber - h.LastRound
		if age < 0 {
			age = 0
		}
		hours := 0.0
		if !h.LastPlayed.IsZero() {
			hours = math.Max(0, now.Sub(h.LastPlayed).Hours())
		}
		// Bounded time + bounded nomination bonus can never overcome one round.
		timeBonus := 0.2 * (1 - math.Exp(-hours/24)) * s.Config.TimeWeight / (1 + s.Config.TimeWeight)
		missBonus := 0.7 * (1 - math.Exp(-float64(h.Misses)/3)) * s.Config.NominationWeight / (1 + s.Config.NominationWeight)
		priority := s.Config.RoundWeight * (1 + float64(age) + timeBonus + missBonus)
		status, reason, eligible := "available", fmt.Sprintf("%d observed rounds absent; time %.3f; unsuccessful nominations %.3f", age, timeBonus, missBonus), true
		if h.Played == 0 {
			priority += s.Config.RoundWeight * float64(s.RoundNumber+100)
			status = "never_played"
			reason = "Never observed playing; highest absence tier"
		}
		if index, ok := recent[id]; ok && index < s.Config.ExcludeRecent {
			status = "recent"
			reason = fmt.Sprintf("Excluded: recent map %d/%d", index+1, s.Config.ExcludeRecent)
			eligible = false
		}
		if (s.Config.Pool != nil && !pool[id]) || (s.Config.Pool == nil && !strings.EqualFold(m.Mode, "Warfare")) || now.Before(s.Config.ExcludedUntil[id]) {
			status = "admin_excluded"
			reason = "Excluded by administrator"
			eligible = false
		}
		if id == s.Current {
			status = "current"
			reason = "Current map is always excluded"
			eligible = false
		}
		avg := 0.0
		if h.Results > 0 {
			avg = h.VoteShareTotal / float64(h.Results)
		}
		rows = append(rows, Candidate{Map: m, History: h, RoundsAgo: age, AverageShare: avg, Priority: priority, Status: status, Reason: reason, Eligible: eligible})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Priority == rows[j].Priority {
			return rows[i].ID < rows[j].ID
		}
		return rows[i].Priority > rows[j].Priority
	})
	available := 0
	for _, r := range rows {
		if r.Eligible {
			available++
		}
	}
	// Relax oldest recent maps first, never current or administrative exclusions.
	for i := len(s.Recent) - 1; i >= 0 && available < s.Config.Options; i-- {
		for j := range rows {
			if rows[j].ID == s.Recent[i] && rows[j].Status == "recent" {
				rows[j].Eligible = true
				rows[j].Status = "available"
				rows[j].Reason = "Recent exclusion relaxed: insufficient pool"
				available++
			}
		}
	}
	if s.Config.Guaranteed {
		for i := range rows {
			if rows[i].Eligible {
				rows[i].Guaranteed = true
				rows[i].Status = "guaranteed"
				rows[i].Reason += "; guaranteed oldest-priority ballot place"
				break
			}
		}
	}
	return rows
}
func Select(rows []Candidate, n int, rng *rand.Rand) []Candidate {
	available := []Candidate{}
	result := []Candidate{}
	for _, r := range rows {
		if r.Eligible {
			if r.Guaranteed && len(result) < n {
				result = append(result, r)
			} else {
				available = append(available, r)
			}
		}
	}
	for len(result) < n && len(available) > 0 {
		sum := 0.0
		for _, r := range available {
			sum += r.Priority
		}
		pick := rng.Float64() * sum
		index := len(available) - 1
		for i, r := range available {
			pick -= r.Priority
			if pick <= 0 {
				index = i
				break
			}
		}
		result = append(result, available[index])
		available = append(available[:index], available[index+1:]...)
	}
	return result
}
func Tally(b *Ballot, votes map[string]int, rng *rand.Rand) string {
	b.Counts = make([]int, len(b.Candidates))
	b.Total = 0
	for _, i := range votes {
		if i >= 0 && i < len(b.Counts) {
			b.Counts[i]++
			b.Total++
		}
	}
	if b.Total < b.MinVotes {
		return ""
	}
	best := []int{}
	max := -1
	priority := -1.0
	for i, count := range b.Counts {
		p := b.Candidates[i].Priority
		if count > max || (count == max && p > priority) {
			best = []int{i}
			max = count
			priority = p
		} else if count == max && p == priority {
			best = append(best, i)
		}
	}
	return b.Candidates[best[rng.Intn(len(best))]].ID
}
