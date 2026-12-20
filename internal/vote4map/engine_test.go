package vote4map

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Sledro/hllrcon/rcon"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type fakeRCON struct {
	session       Session
	sequence      Sequence
	commands      []string
	broadcasts    []string
	adminMessages []string
	failAdmin     bool
	log           string
	failRead      bool
	failMove      bool
	ignoreMove    bool
	loseMoveReply bool
	roundOnMove   bool
}

func intp(i int) *int { return &i }
func (f *fakeRCON) Execute(command string, body any) (*rcon.Response, error) {
	f.commands = append(f.commands, command)
	result := any("SUCCESS")
	switch command {
	case "GetServerInformation":
		if f.failRead {
			return nil, errors.New("connection interrupted")
		}
		name := body.(map[string]string)["Name"]
		if name == "session" {
			result = f.session
		} else if name == "mapsequence" {
			result = f.sequence
		} else {
			return nil, fmt.Errorf("unexpected information %s", name)
		}
	case "MoveMapInSequence":
		if f.failMove {
			return nil, errors.New("sequence rejected")
		}
		values := body.(map[string]int)
		source, target := values["CurrentIndex"]-1, values["NewIndex"]-1
		if !f.ignoreMove {
			m := f.sequence.Maps[source]
			f.sequence.Maps = append(f.sequence.Maps[:source], f.sequence.Maps[source+1:]...)
			f.sequence.Maps = append(f.sequence.Maps, nilMap())
			copy(f.sequence.Maps[target+1:], f.sequence.Maps[target:])
			f.sequence.Maps[target] = m
			for i := range f.sequence.Maps {
				f.sequence.Maps[i].Position = i + 1
			}
		}
		if f.roundOnMove {
			f.session.MapID = "wdevg_warfare_day"
			f.session.Remaining = intp(5400)
		}
		if f.loseMoveReply {
			f.loseMoveReply = false
			return nil, errors.New("response lost after move")
		}
	case "AddMapToSequence":
		if f.failMove {
			return nil, errors.New("sequence rejected")
		}
		values := body.(map[string]any)
		target := values["Index"].(int) - 1
		id := values["MapName"].(string)
		if !f.ignoreMove {
			m := Catalog()[id]
			f.sequence.Maps = append(f.sequence.Maps, SequenceMap{})
			copy(f.sequence.Maps[target+1:], f.sequence.Maps[target:])
			f.sequence.Maps[target] = SequenceMap{ID: id, Name: m.Name, Mode: m.Mode}
			for i := range f.sequence.Maps {
				f.sequence.Maps[i].Position = i + 1
			}
		}
	case "ServerBroadcast":
		f.broadcasts = append(f.broadcasts, body.(map[string]string)["Message"])
	case "MessagePlayer":
	case "MessageAllPlayers":
		if f.failAdmin {
			return nil, errors.New("admin message connection interrupted")
		}
		f.adminMessages = append(f.adminMessages, body.(map[string]string)["Message"])
	case "GetAdminLog":
		result = f.log
	default:
		return nil, fmt.Errorf("forbidden/unexpected command %s", command)
	}
	return &rcon.Response{StatusCode: 200, ContentBody: result}, nil
}
func nilMap() SequenceMap { return SequenceMap{} }
func fixture(t *testing.T) (*Engine, *fakeRCON, time.Time) {
	t.Helper()
	now := time.Now().UTC()
	store, err := Open(filepath.Join(t.TempDir(), "vote.sqlite"), "test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	fake := &fakeRCON{session: Session{MapID: "wdeva_warfare_day", GameMode: "Warfare", Players: 50, Remaining: intp(800)}, sequence: Sequence{CurrentIndex: intp(1)}}
	for i, id := range []string{"wdeva_warfare_day", "wdevb_warfare_day", "wdevc_warfare_day", "wdevd_warfare_day", "wdeve_warfare_day", "wdevf_warfare_day", "wdevg_warfare_day"} {
		m := Catalog()[id]
		fake.sequence.Maps = append(fake.sequence.Maps, SequenceMap{ID: id, Name: m.Name, Mode: m.Mode, Position: i + 1})
	}
	engine, err := New(store, fake, true, filepath.Join(t.TempDir(), "seed.json"))
	if err != nil {
		t.Fatal(err)
	}
	engine.state.Config.AllowSeeding = true
	if err = engine.Poll(now); err != nil {
		t.Fatal(err)
	}
	if engine.state.Ballot == nil {
		t.Fatal("automatic ballot did not start")
	}
	return engine, fake, now
}
func TestChatVotesChangesValidationAndSpam(t *testing.T) {
	e, f, now := fixture(t)
	b := e.state.Ballot
	for _, command := range []string{"!vote", "!vote 0", "!vote 999", "!vote one", "!vote 1 2"} {
		if _, handled, err := e.chat("player", command, now); err != nil || !handled {
			t.Fatal(command, err)
		}
		if len(e.state.Votes) != 0 {
			t.Fatal("invalid vote accepted")
		}
	}
	first, _, err := e.chat("player", "!VoTe 1", now)
	if err != nil || !strings.Contains(first, b.Candidates[0].Name) {
		t.Fatal(first, err)
	}
	e.chat("player", "!vote 1", now)
	if b.Total != 1 || b.Counts[0] != 1 {
		t.Fatal("duplicate vote counted")
	}
	reply, _, _ := e.chat("player", "!vote 2", now)
	if !strings.Contains(reply, "changed") || b.Counts[0] != 0 || b.Counts[1] != 1 || b.Total != 1 {
		t.Fatal("vote change", reply)
	}
	b.AllowChanges = false
	e.chat("player", "!vote 3", now)
	if e.state.Votes["player"] != 1 {
		t.Fatal("locked vote changed")
	}
	for _, command := range []string{"!votes", "!maps", "!nextmap"} {
		if reply, handled, err := e.chat("other", command, now); reply == "" || !handled || err != nil {
			t.Fatal(command)
		}
	}
	line := fmt.Sprintf("[00:00 (%d)] CHAT[Squad][Player(Allies/spammer)]: !vote 1", now.Unix())
	f.commands = nil
	e.logsInitialized = true
	e.processLogs(line+"\n"+line, now)
	e.processLogs(strings.ReplaceAll(line, "!vote 1", "!vote 2"), now.Add(time.Second))
	if e.state.Votes["spammer"] != 0 {
		t.Fatal("spam cooldown bypassed")
	}
	messages := 0
	for _, c := range f.commands {
		if c == "MessagePlayer" {
			messages++
		}
	}
	if messages != 1 {
		t.Fatal("duplicate chat reply", messages)
	}
	data, _ := json.Marshal(b)
	if strings.Contains(string(data), "player") {
		t.Fatal("private IDs leaked")
	}
}
func TestResultConfirmedOnlyAfterReadbackAndActualStartResetsHistory(t *testing.T) {
	e, f, now := fixture(t)
	b := e.state.Ballot
	target := "wdevd_warfare_day"
	index := -1
	for i, c := range b.Candidates {
		if c.ID == target {
			index = i
		}
	}
	if index < 0 {
		target = b.Candidates[0].ID
		index = 0
	}
	e.chat("p", fmt.Sprintf("!vote %d", index+1), now)
	before := e.state.History[target]
	if err := e.finish(now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if b.Status != "completed" || e.state.Next != target {
		t.Fatal("winner not confirmed", b.Status, b.LastError)
	}
	after := e.state.History[target]
	if after.Played != before.Played || !after.LastPlayed.Equal(before.LastPlayed) {
		t.Fatal("priority reset on win")
	}
	f.session.MapID = target
	f.session.Remaining = intp(5000)
	for i, m := range f.sequence.Maps {
		if m.ID == target {
			f.sequence.CurrentIndex = intp(i + 1)
			break
		}
	}
	if err := e.Poll(now.Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if e.state.History[target].Played != before.Played+1 {
		t.Fatal("actual start not recorded")
	}
	for _, c := range f.commands {
		if c == "ChangeMap" || c == "SetSectorLayout" || c == "AddMapToRotation" || c == "SetMapShuffleEnabled" {
			t.Fatal("unsafe write", c)
		}
	}
}
func TestFailureRetriesDisconnectEarlyEndAndWriteGate(t *testing.T) {
	for _, mode := range []string{"move_failure", "readback_failure", "write_gate", "disconnect", "early_end"} {
		t.Run(mode, func(t *testing.T) {
			e, f, now := fixture(t)
			e.state.Ballot.Candidates = []Candidate{{Map: Catalog()["wdevd_warfare_day"], Priority: 10}}
			e.state.Ballot.Counts = []int{0}
			e.chat("p", "!vote 1", now)
			switch mode {
			case "move_failure":
				f.failMove = true
			case "readback_failure":
				f.ignoreMove = true
			case "write_gate":
				e.allowWrites = false
			case "disconnect":
				f.failRead = true
			case "early_end":
				f.session.MapID = "wdevg_warfare_day"
				f.session.Remaining = intp(5000)
				f.sequence.CurrentIndex = intp(7)
			}
			if mode == "disconnect" {
				before := len(f.commands)
				if e.Poll(now.Add(5*time.Second)) == nil {
					t.Fatal("disconnect not detected")
				}
				if e.state.Ballot.Status != "active" || len(f.commands) != before+1 {
					t.Fatal("disconnected ballot finalized")
				}
				return
			}
			if mode == "early_end" {
				e.Poll(now.Add(5 * time.Second))
				if e.state.Ballot.Status != "cancelled" {
					t.Fatal("early ballot not cancelled")
				}
				return
			}
			e.finish(now.Add(time.Second))
			for attempt := 1; attempt < 3; attempt++ {
				e.apply(now.Add(time.Duration(1+attempt*15) * time.Second))
			}
			b := e.state.Ballot
			if b.Status != "error" {
				t.Fatal("failure not terminal", b.Status, b.LastError)
			}
			if mode == "write_gate" && b.Attempts != 1 {
				t.Fatal("gate retried")
			}
			for _, text := range f.broadcasts {
				if strings.Contains(text, "Next map confirmed:") {
					t.Fatal("false success broadcast")
				}
			}
		})
	}
}
func TestRestartDuringVoteNoDuplicateResultOrHistory(t *testing.T) {
	e, f, now := fixture(t)
	e.chat("p", "!vote 1", now)
	id := e.state.Ballot.ID
	played := e.state.History[e.state.Current].Played
	restarted, err := New(e.store, f, true, e.seedingPath)
	if err != nil {
		t.Fatal(err)
	}
	if err = restarted.Poll(now.Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if restarted.state.Ballot.ID != id || restarted.state.Ballot.Total != 1 || restarted.state.History[e.state.Current].Played != played {
		t.Fatal("restart duplicated state")
	}
	restarted.finish(now.Add(6 * time.Second))
	attempts := restarted.state.Ballot.Attempts
	again, err := New(e.store, f, true, e.seedingPath)
	if err != nil {
		t.Fatal(err)
	}
	again.Poll(now.Add(10 * time.Second))
	if again.state.Ballot.Attempts != attempts {
		t.Fatal("result applied twice")
	}
}
func TestLostMoveResponseIsIdempotent(t *testing.T) {
	e, f, now := fixture(t)
	target := "wdevd_warfare_day"
	e.state.Ballot.Candidates = []Candidate{{Map: Catalog()[target], Priority: 10}}
	e.state.Ballot.Counts = []int{0}
	e.chat("p", "!vote 1", now)
	f.loseMoveReply = true
	e.finish(now.Add(time.Second))
	if e.state.Ballot.Status != "pending" {
		t.Fatal("not pending")
	}
	e.apply(now.Add(20 * time.Second))
	if e.state.Ballot.Status != "completed" {
		t.Fatal(e.state.Ballot.LastError)
	}
	moves := 0
	for _, c := range f.commands {
		if c == "MoveMapInSequence" {
			moves++
		}
	}
	if moves != 1 {
		t.Fatal("duplicate move", moves)
	}
}
func TestSeedingAndSimulationAndReset(t *testing.T) {
	e, f, now := fixture(t)
	e.state.Config.AllowSeeding = false
	path := e.seedingPath
	write := func(state string, players int, updated time.Time) {
		data, _ := json.Marshal(map[string]any{"state": state, "playerCount": players, "playerLimit": 40, "mapId": e.state.Current, "updatedAt": updated})
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("active", 39, now)
	if e.blocked(now) == "" {
		t.Fatal("seeding allowed")
	}
	write("active", 40, now)
	if e.blocked(now) != "" {
		t.Fatal("released seeding blocked")
	}
	write("active", 40, now.Add(-time.Minute))
	if e.blocked(now) == "" {
		t.Fatal("stale seeding allowed")
	}
	write("disabled", 0, now)
	if e.blocked(now) != "" {
		t.Fatal("disabled seeding blocked")
	}
	write("active", 39, now)
	e.Poll(now.Add(time.Second))
	if e.state.Ballot.Status != "cancelled" {
		t.Fatal("seeding phase did not cancel ballot")
	}
	before, _ := json.Marshal(e.state)
	commands := len(f.commands)
	result, err := e.Action(Action{Action: "simulate", SimulatedVotes: []int{1, 1, 2}}, now)
	if err != nil {
		t.Fatal(err)
	}
	if result.(Ballot).Total != 3 {
		t.Fatal("simulation tally")
	}
	after, _ := json.Marshal(e.state)
	if string(before) != string(after) || commands != len(f.commands) {
		t.Fatal("simulation had side effects")
	}
	if _, err = e.Action(Action{Action: "reset"}, now); err == nil {
		t.Fatal("reset lacked confirmation")
	}
}
func TestTimerResetAndLongGapInvalidateBallot(t *testing.T) {
	for _, mode := range []string{"timer", "gap"} {
		t.Run(mode, func(t *testing.T) {
			e, f, now := fixture(t)
			if mode == "timer" {
				f.session.Remaining = intp(5400)
				now = now.Add(5 * time.Second)
			} else {
				now = now.Add(2 * time.Hour)
			}
			e.Poll(now)
			if e.state.Ballot.Status == "active" || e.state.Ballot.Status == "pending" {
				t.Fatal("uncertain round resumed")
			}
		})
	}
}
func TestUnknownTimeDoesNotInventMatchDuration(t *testing.T) {
	e, f, now := fixture(t)
	e.cancel("test")
	e.state.AutoRound = ""
	f.session.Remaining = nil
	e.Poll(now.Add(5 * time.Second))
	if e.state.Ballot.Status == "active" {
		t.Fatal("automatic ballot without verified time")
	}
}

func TestPersistenceFailureCannotConfirmVoteOrApplyResult(t *testing.T) {
	e, f, now := fixture(t)
	e.store.Close()
	commands := len(f.commands)
	if _, _, err := e.chat("p", "!vote 1", now); err == nil {
		t.Fatal("vote acknowledged despite persistence failure")
	}
	if _, err := e.Action(Action{Action: "finish"}, now); err == nil {
		t.Fatal("failed storage did not block result")
	}
	if len(f.commands) != commands {
		t.Fatal("server write despite persistence failure")
	}
}

func TestAdministrativeTimerExtensionCannotRearmAutomaticVote(t *testing.T) {
	e, f, now := fixture(t)
	round := e.state.Round
	f.session.Remaining = intp(1800)
	if err := e.Poll(now.Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	f.session.Remaining = intp(800)
	if err := e.Poll(now.Add(10 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if e.state.Round != round || e.state.Ballot.Status == "active" {
		t.Fatal("timer extension rearmed automatic ballot")
	}
}
