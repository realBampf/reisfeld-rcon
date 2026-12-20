package vote4map

import (
	"encoding/json"
	"fmt"
	"github.com/Sledro/hllrcon/rcon"
	"os"
	"sort"
	"time"
)

type Executor interface {
	Execute(string, any) (*rcon.Response, error)
}

func Decode(body any, out any) error {
	if s, ok := body.(string); ok {
		return json.Unmarshal([]byte(s), out)
	}
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, out)
}
func execute(client Executor, name string, body any) (any, error) {
	r, err := client.Execute(name, body)
	if err != nil {
		return nil, err
	}
	if r == nil || r.StatusCode != 200 {
		return nil, fmt.Errorf("%s did not return status 200", name)
	}
	if s, ok := r.ContentBody.(string); ok && (s == "FAIL" || s == "EMPTY") {
		return nil, fmt.Errorf("%s returned %s", name, s)
	}
	return r.ContentBody, nil
}
func information(c Executor, name string) (any, error) {
	return execute(c, "GetServerInformation", map[string]string{"Name": name, "Value": ""})
}
func ReadSession(c Executor) (Session, error) {
	body, err := information(c, "session")
	if err != nil {
		return Session{}, err
	}
	var s Session
	if err = Decode(body, &s); err != nil {
		return s, err
	}
	if s.MapID == "" || s.GameMode == "" || s.Players < 0 || s.Players > 100 {
		return s, fmt.Errorf("invalid session")
	}
	if s.Remaining != nil && (*s.Remaining < 0 || *s.Remaining > 86400) {
		return s, fmt.Errorf("invalid remainingMatchTime")
	}
	return s, nil
}

type SequenceMap struct {
	ID       string `json:"iD"`
	Name     string `json:"name"`
	Mode     string `json:"gameMode"`
	Position int    `json:"position"`
}
type Sequence struct {
	CurrentIndex *int          `json:"currentIndex"`
	Maps         []SequenceMap `json:"mAPS"`
}

func ReadSequence(c Executor, current string) (Sequence, int, error) {
	body, err := information(c, "mapsequence")
	if err != nil {
		return Sequence{}, 0, err
	}
	var s Sequence
	if err = Decode(body, &s); err != nil {
		return s, 0, err
	}
	if s.CurrentIndex == nil || len(s.Maps) < 2 {
		return s, 0, fmt.Errorf("sequence lacks unambiguous currentIndex/mAPS")
	}
	sort.Slice(s.Maps, func(i, j int) bool { return s.Maps[i].Position < s.Maps[j].Position })
	index := -1
	for i, m := range s.Maps {
		if m.ID == "" || (i > 0 && m.Position != s.Maps[i-1].Position+1) {
			return s, 0, fmt.Errorf("invalid sequence positions")
		}
		if m.Position == *s.CurrentIndex {
			if m.ID != current {
				return s, 0, fmt.Errorf("sequence/session disagree")
			}
			index = i
		}
	}
	if index < 0 {
		return s, 0, fmt.Errorf("current sequence index not found")
	}
	return s, index, nil
}

// SetNext moves an existing upcoming entry or inserts one transient entry. maprotation,
// shuffle settings, timers and ChangeMap are never written. Re-reading makes
// retry after a lost response idempotent. It never rewrites the global rotation.
func SetNext(c Executor, expected Session, winner string, allow bool) error {
	if !allow {
		return fmt.Errorf("sequence writes require VOTE4MAP_ALLOW_SEQUENCE_WRITES=true after explicit approval")
	}
	live, err := ReadSession(c)
	if err != nil {
		return err
	}
	if live.MapID != expected.MapID || live.Remaining == nil || *live.Remaining < 30 || (expected.Remaining != nil && *live.Remaining > *expected.Remaining+30) {
		return fmt.Errorf("match changed or too close to round end")
	}
	seq, index, err := ReadSequence(c, live.MapID)
	if err != nil {
		return err
	}
	next := (index + 1) % len(seq.Maps)
	if seq.Maps[next].ID != winner {
		source := -1
		for i := index + 2; i < len(seq.Maps); i++ {
			if seq.Maps[i].ID == winner {
				source = i
				break
			}
		}
		if source >= 0 {
			_, err = execute(c, "MoveMapInSequence", map[string]int{"CurrentIndex": seq.Maps[source].Position, "NewIndex": seq.Maps[index].Position + 1})
		} else {
			// A winner already behind the pointer has been consumed this cycle.
			// Insert directly after current, including at the end of the sequence.
			_, err = execute(c, "AddMapToSequence", map[string]any{"MapName": winner, "Index": seq.Maps[index].Position + 1})
		}
		if err != nil {
			return err
		}
	}
	check, ci, err := ReadSequence(c, live.MapID)
	if err != nil {
		return err
	}
	if check.Maps[(ci+1)%len(check.Maps)].ID != winner {
		return fmt.Errorf("next-map readback differs from winner")
	}
	after, err := ReadSession(c)
	if err != nil {
		return err
	}
	if after.MapID != live.MapID || after.Remaining == nil || *after.Remaining > *live.Remaining+30 {
		return fmt.Errorf("round changed during sequence verification")
	}
	return nil
}

// The seeding monitor's state is "active" even when enough players have joined.
// Its actual phase is playerCount < playerLimit. Unknown/stale data blocks votes.
func SeedingBlocked(path, mapID string, now time.Time) (bool, string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return true, "Seeding status unavailable"
	}
	var s struct {
		Updated time.Time `json:"updatedAt"`
		State   string    `json:"state"`
		MapID   string    `json:"mapId"`
		Players int       `json:"playerCount"`
		Limit   int       `json:"playerLimit"`
	}
	if json.Unmarshal(data, &s) != nil || s.Updated.IsZero() || now.Sub(s.Updated) > 15*time.Second || s.Updated.After(now.Add(5*time.Second)) || s.MapID != mapID {
		return true, "Seeding status stale or belongs to another map"
	}
	if s.State == "disabled" {
		return false, ""
	}
	if s.Limit < 1 || s.Players < 0 || (s.State != "active" && s.State != "paused") {
		return true, "Seeding phase unknown"
	}
	if s.Players < s.Limit {
		return true, "Seeding phase active"
	}
	return false, ""
}
