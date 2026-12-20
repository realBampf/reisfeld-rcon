package vote4map

import (
	"encoding/json"
	"testing"
	"time"
)

func TestSnapshotSeparatesWorkerHealthFromHistoricalBallot(t *testing.T) {
	e, f, now := fixture(t)
	b := e.state.Ballot
	b.Total = 1
	b.Counts[0] = 1
	b.Winner = b.Candidates[0].ID
	b.LastError = "sequence writes require VOTE4MAP_ALLOW_SEQUENCE_WRITES=true after explicit approval"
	for _, status := range []string{"error", "completed", "cancelled", "active", "pending"} {
		b.Status = status
		before, _ := json.Marshal(e.state)
		commands := len(f.commands)
		s, err := e.Snapshot(now)
		if err != nil {
			t.Fatal(err)
		}
		live := status == "active" || status == "pending"
		want := "waiting"
		if live {
			want = "active"
		}
		if s.Status != want || s.SequenceWritesAllowed != true {
			t.Fatal(status, s.Status)
		}
		if s.Ballot.Status != status || s.Ballot.LastError != b.LastError || s.Ballot.Total != 1 {
			t.Fatal("historical record changed")
		}
		if live && (s.Leader == "" || s.Participation == 0) {
			t.Fatal("live tally missing")
		}
		if !live && (s.Leader != "" || s.Participation != 0) {
			t.Fatal("stale tally displayed as live")
		}
		after, _ := json.Marshal(e.state)
		if string(before) != string(after) || len(f.commands) != commands {
			t.Fatal("snapshot has side effects")
		}
	}
	b.Status = "error"
	e.problem = "RCON unavailable"
	if s, _ := e.Snapshot(now); s.Status != "error" || s.Error != e.problem {
		t.Fatal("real worker error hidden")
	}
	e.problem = ""
	if s, _ := e.Snapshot(now.Add(16 * time.Second)); s.Status != "error" {
		t.Fatal("stale status hidden")
	}
	e.state.Config.Enabled = false
	if s, _ := e.Snapshot(now); s.Status != "disabled" {
		t.Fatal("disabled status hidden")
	}
}
