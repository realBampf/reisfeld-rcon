package vote4map

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestAdminNoticesTimingAndRestart(t *testing.T) {
	e, f, now := fixture(t)
	config, _ := json.Marshal(e.state.Config)
	if len(f.adminMessages) != 1 || len(f.broadcasts) != 1 {
		t.Fatal("start must retain broadcast and add one admin message")
	}
	b := e.state.Ballot
	for i, candidate := range b.Candidates {
		if !strings.Contains(f.adminMessages[0], fmt.Sprintf("[%d] %s", i+1, candidate.Name)) {
			t.Fatal("missing dynamic candidate")
		}
	}
	for _, text := range []string{"!vote 1-4", "!votes", "5:00"} {
		if !strings.Contains(f.adminMessages[0], text) {
			t.Fatal("missing instructions", text)
		}
	}
	for _, step := range []struct{ seconds, want int }{{119, 1}, {120, 2}, {121, 2}, {239, 2}, {240, 3}, {241, 3}} {
		at := now.Add(time.Duration(step.seconds) * time.Second)
		f.session.Remaining = intp(800 - step.seconds)
		if err := e.Poll(at); err != nil {
			t.Fatal(err)
		}
		if len(f.adminMessages) != step.want {
			t.Fatalf("at %ds: got %d admin messages, want %d", step.seconds, len(f.adminMessages), step.want)
		}
		// Reload the actual persisted state, not just a copy of the object.
		restored, err := New(e.store, f, false, e.seedingPath)
		if err != nil {
			t.Fatal(err)
		}
		e = restored
	}
	if !strings.Contains(f.adminMessages[1], "3:00") || !strings.Contains(f.adminMessages[2], "1:00") {
		t.Fatal("incorrect remaining vote time")
	}
	after, _ := json.Marshal(e.state.Config)
	if string(config) != string(after) || e.state.Config.StartBeforeSeconds != 900 {
		t.Fatal("communication changed voting configuration")
	}
}

func TestAdminResultWithWriteGateAndRestart(t *testing.T) {
	e, f, now := fixture(t)
	e.allowWrites = false
	e.state.Config.Language = "de"
	b := e.state.Ballot
	e.chat("one", "!vote 2", now)
	e.chat("two", "!vote 2", now)
	e.chat("three", "!vote 1", now)
	f.commands = nil
	f.session.Remaining = intp(500)
	if err := e.Poll(b.Ends); err != nil {
		t.Fatal(err)
	}
	if b.Winner != b.Candidates[1].ID || b.Total != 3 || b.Status != "error" {
		t.Fatal("existing tally/write gate changed", b)
	}
	message := f.adminMessages[len(f.adminMessages)-1]
	for _, text := range []string{"Wahlsieger: " + b.Candidates[1].Name, "2 Stimmen (66.7%)", "1 Stimmen (33.3%)", "Gültige Stimmen: 3", "Mapsequence-Schreibzugriff gesperrt", "normale Rotation bleibt unverändert"} {
		if !strings.Contains(message, text) {
			t.Fatal("missing result detail", text, message)
		}
	}
	for _, command := range f.commands {
		if command == "MoveMapInSequence" || command == "AddMapToSequence" || command == "ChangeMap" {
			t.Fatal("write gate bypassed", command)
		}
	}
	count := len(f.adminMessages)
	restored, err := New(e.store, f, false, e.seedingPath)
	if err != nil {
		t.Fatal(err)
	}
	if err = restored.Poll(b.Ends.Add(time.Second)); err != nil || len(f.adminMessages) != count {
		t.Fatal("result replayed after restart", err)
	}
}

func TestAdminNoticeCoalescingAndSuppression(t *testing.T) {
	for _, tc := range []struct {
		name               string
		duration, at, want int
		status             string
		legacy             bool
	}{
		{"coincident", 180, 120, 1, "active", false},
		{"delayed", 300, 250, 1, "active", false},
		{"expired", 300, 300, 0, "active", false},
		{"cancelled", 300, 240, 0, "cancelled", false},
		{"legacy", 300, 240, 0, "active", true},
		{"short", 60, 0, 0, "active", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, f, now := fixture(t)
			b := e.state.Ballot
			b.Ends = now.Add(time.Duration(tc.duration) * time.Second)
			b.Status = tc.status
			if tc.legacy {
				b.AdminNotices = nil
			}
			f.adminMessages = nil
			for i := 0; i < 2; i++ {
				if err := e.processAdminNotices(now.Add(time.Duration(tc.at) * time.Second)); err != nil {
					t.Fatal(err)
				}
			}
			if len(f.adminMessages) != tc.want {
				t.Fatal("unexpected duplicate/stale notice", f.adminMessages)
			}
		})
	}
}

func TestAdminFailureDoesNotChangeVoteAndDoesNotReplay(t *testing.T) {
	e, f, now := fixture(t)
	f.failAdmin = true
	b := e.state.Ballot
	if err := e.processAdminNotices(now.Add(120 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if b.Status != "active" || b.Total != 0 || e.fatal != nil {
		t.Fatal("message failure affected ballot")
	}
	restored, err := New(e.store, f, false, e.seedingPath)
	if err != nil {
		t.Fatal(err)
	}
	f.failAdmin = false
	count := len(f.adminMessages)
	if err = restored.processAdminNotices(now.Add(121 * time.Second)); err != nil || len(f.adminMessages) != count {
		t.Fatal("ambiguous failed dispatch was repeated", err)
	}
}

func TestAdminNoVotesAndConfirmedResult(t *testing.T) {
	e, f, now := fixture(t)
	if err := e.finish(now.Add(300 * time.Second)); err != nil {
		t.Fatal(err)
	}
	message := f.adminMessages[len(f.adminMessages)-1]
	if !strings.Contains(message, "Minimum votes not reached") || !strings.Contains(message, "Valid votes: 0") || strings.Contains(message, "NaN") {
		t.Fatal("incorrect empty result", message)
	}
	e, f, now = fixture(t)
	e.chat("one", "!vote 3", now)
	if err := e.finish(now.Add(300 * time.Second)); err != nil {
		t.Fatal(err)
	}
	message = f.adminMessages[len(f.adminMessages)-1]
	if !strings.Contains(message, "Confirmed next map: "+e.name(e.state.Ballot.Winner)) || !strings.Contains(message, "1 votes (100.0%)") {
		t.Fatal("missing verified result", message)
	}
}

func TestAdminNoticeRequiresDurableClaim(t *testing.T) {
	e, f, now := fixture(t)
	f.commands = nil
	if err := e.store.Close(); err != nil {
		t.Fatal(err)
	}
	if err := e.processAdminNotices(now.Add(120 * time.Second)); err == nil {
		t.Fatal("expected persistence error")
	}
	if len(f.commands) != 0 {
		t.Fatal("notice dispatched before durable claim", f.commands)
	}
}

func TestAdminStartStillUsesFifteenMinuteThreshold(t *testing.T) {
	e, f, now := fixture(t)
	e.state.Ballot = nil
	e.state.AutoRound = ""
	e.state.LastRemaining = intp(901)
	f.adminMessages = nil
	f.session.Remaining = intp(901)
	if err := e.Poll(now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if e.state.Ballot != nil || len(f.adminMessages) != 0 {
		t.Fatal("vote started too early")
	}
	f.session.Remaining = intp(900)
	if err := e.Poll(now.Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if e.state.Ballot == nil || len(f.adminMessages) != 1 {
		t.Fatal("vote did not start at fifteen minutes")
	}
}
