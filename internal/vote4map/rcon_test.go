package vote4map

import (
	"fmt"
	"testing"
	"time"
)

func TestTransientInsertAtWrapAndUnseenWinner(t *testing.T) {
	for _, wrap := range []bool{false, true} {
		t.Run(fmt.Sprint(wrap), func(t *testing.T) {
			_, f, _ := fixture(t)
			target := "wdevd_warfare_day"
			if wrap {
				f.sequence.CurrentIndex = intp(7)
				f.session.MapID = "wdevg_warfare_day"
			} else {
				f.sequence.Maps = append(f.sequence.Maps[:3], f.sequence.Maps[4:]...)
				for i := range f.sequence.Maps {
					f.sequence.Maps[i].Position = i + 1
				}
			}
			before := len(f.sequence.Maps)
			if err := SetNext(f, f.session, target, true); err != nil {
				t.Fatal(err)
			}
			if len(f.sequence.Maps) != before+1 {
				t.Fatal("transient entry not inserted")
			}
			if err := SetNext(f, f.session, target, true); err != nil {
				t.Fatal(err)
			}
			if len(f.sequence.Maps) != before+1 {
				t.Fatal("duplicate insertion on retry")
			}
		})
	}
}
func TestSequenceRequiresIndexAndRoundContinuity(t *testing.T) {
	for _, mode := range []string{"no_index", "wrong_current", "round_ended", "near_end"} {
		t.Run(mode, func(t *testing.T) {
			_, f, _ := fixture(t)
			expected := f.session
			switch mode {
			case "no_index":
				f.sequence.CurrentIndex = nil
			case "wrong_current":
				f.sequence.CurrentIndex = intp(2)
			case "round_ended":
				f.roundOnMove = true
			case "near_end":
				f.session.Remaining = intp(10)
			}
			if err := SetNext(f, expected, "wdevd_warfare_day", true); err == nil {
				t.Fatal("unsafe sequence accepted")
			}
		})
	}
}
func TestVotesImmediatelyBeforeDeadlineAndSingleAutoBallot(t *testing.T) {
	e, f, now := fixture(t)
	id := e.state.Ballot.ID
	f.log = fmt.Sprintf("[00:00 (%d)] CHAT[Team][Player(Allies/final-voter)]: !vote 1", now.Add(299*time.Second).Unix())
	f.session.Remaining = intp(499)
	if err := e.Poll(now.Add(301 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if e.state.Ballot.Total != 1 || e.state.Ballot.Status != "completed" {
		t.Fatal("timely vote lost", e.state.Ballot)
	}
	f.session.Remaining = intp(494)
	if err := e.Poll(now.Add(306 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if e.state.Ballot.ID != id {
		t.Fatal("second automatic ballot in same round")
	}
}
func TestNoVotesKeepsNormalSequence(t *testing.T) {
	e, f, now := fixture(t)
	before := append([]SequenceMap(nil), f.sequence.Maps...)
	f.commands = nil
	if err := e.finish(now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if e.state.Ballot.Winner != "" || e.state.Ballot.Status != "completed" {
		t.Fatal("empty vote result")
	}
	for _, c := range f.commands {
		if c == "MoveMapInSequence" || c == "AddMapToSequence" {
			t.Fatal("sequence changed without votes")
		}
	}
	for i, m := range before {
		if m != f.sequence.Maps[i] {
			t.Fatal("normal rotation modified")
		}
	}
}
