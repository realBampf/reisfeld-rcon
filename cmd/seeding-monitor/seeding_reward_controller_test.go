package main

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/Sledro/hllrcon/rcon"
)

type fakeRewardRCON struct {
	calls   []string
	vipIDs  []string
	addFail bool
}

func (f *fakeRewardRCON) Execute(command string, body any) (*rcon.Response, error) {
	f.calls = append(f.calls, command)

	switch command {
	case "GetServerInformation":
		return &rcon.Response{
			StatusCode: 200,
			ContentBody: map[string]any{
				"VipPlayerIds": append([]string{}, f.vipIDs...),
			},
		}, nil

	case "AddVip":
		if f.addFail {
			return nil, errors.New("simulierter Verbindungsabbruch")
		}
		return &rcon.Response{StatusCode: 200}, nil

	case "MessagePlayer":
		return &rcon.Response{StatusCode: 200}, nil

	default:
		return nil, errors.New("Unerwarteter RCON-Befehl")
	}
}

func newTestRewardController(
	t *testing.T,
	fake *fakeRewardRCON,
) *RewardGrantController {
	t.Helper()

	dir := t.TempDir()
	db := NewVIPRewardDatabase()
	journal := NewVIPGrantJournal()

	return &RewardGrantController{
		EnableGrants:  true,
		PermanentVIPs: map[string]bool{},
		Client:        fake,
		Database:      &db,
		Journal:       &journal,
		DatabasePath:  filepath.Join(dir, "rewards.json"),
		JournalPath:   filepath.Join(dir, "journal.json"),
	}
}

func TestRewardGrantSuccess(t *testing.T) {
	fake := &fakeRewardRCON{}
	controller := newTestRewardController(t, fake)
	now := time.Now().UTC()

	if err := controller.Grant("PLAYER1", now); err != nil {
		t.Fatal(err)
	}

	expected := []string{
		"GetServerInformation",
		"AddVip",
		"MessagePlayer",
	}

	if len(fake.calls) != len(expected) {
		t.Fatalf("Unerwartete Befehle: %v", fake.calls)
	}

	for i := range expected {
		if fake.calls[i] != expected[i] {
			t.Fatalf("Falsche Reihenfolge: %v", fake.calls)
		}
	}

	db, err := LoadVIPRewardDatabase(controller.DatabasePath)
	if err != nil || len(db.Rewards) != 1 {
		t.Fatalf("Reward nicht gespeichert: %v", err)
	}

	journal, err := LoadVIPGrantJournal(controller.JournalPath)
	if err != nil || len(journal.Intents) != 1 ||
		journal.Intents[0].Status != "confirmed" {
		t.Fatalf("Journal nicht bestaetigt: %v", err)
	}
}

func TestRewardGrantExistingVIP(t *testing.T) {
	fake := &fakeRewardRCON{
		vipIDs: []string{"CLANVIP"},
	}
	controller := newTestRewardController(t, fake)

	if err := controller.Grant("CLANVIP", time.Now()); err == nil {
		t.Fatal("Bestehender VIP nicht ausgeschlossen")
	}

	if len(fake.calls) != 1 ||
		fake.calls[0] != "GetServerInformation" {
		t.Fatalf("Unerlaubte RCON-Aktion: %v", fake.calls)
	}
}

func TestRewardGrantConnectionFailure(t *testing.T) {
	fake := &fakeRewardRCON{addFail: true}
	controller := newTestRewardController(t, fake)

	if err := controller.Grant("PLAYER1", time.Now()); err == nil {
		t.Fatal("Verbindungsfehler nicht erkannt")
	}

	journal, err := LoadVIPGrantJournal(controller.JournalPath)
	if err != nil {
		t.Fatal(err)
	}

	if len(journal.Intents) != 1 ||
		journal.Intents[0].Status != "dispatching" {
		t.Fatalf("Unklarer Status verloren: %+v", journal.Intents)
	}

	before := len(fake.calls)

	if err := controller.Grant("PLAYER1", time.Now()); err == nil {
		t.Fatal("Doppelte Vergabe zugelassen")
	}

	if len(fake.calls) != before {
		t.Fatal("Unerlaubter zweiter RCON-Aufruf")
	}
}

func TestRewardGrantDisabledByDefault(t *testing.T) {
	fake := &fakeRewardRCON{}
	controller := newTestRewardController(t, fake)

	controller.EnableGrants = false

	err := controller.Grant("PLAYER1", time.Now())

	if !errors.Is(err, ErrRewardDryRun) {
		t.Fatalf("Dry-Run-Sperre fehlt: %v", err)
	}

	if len(fake.calls) != 0 {
		t.Fatalf("RCON-Aufrufe trotz Dry-Run: %v", fake.calls)
	}
}
