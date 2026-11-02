package main

import (
	"github.com/Sledro/hllrcon/rcon"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type expiryFakeRCON struct {
	commands []string
	vip      bool
}

func (f *expiryFakeRCON) Execute(cmd string, body any) (*rcon.Response, error) {
	f.commands = append(f.commands, cmd)
	switch cmd {
	case "GetServerInformation":
		ids := []string{}
		if f.vip {
			ids = append(ids, "PLAYER1")
		}
		return &rcon.Response{StatusCode: 200, ContentBody: map[string]any{"VipPlayerIds": ids}}, nil
	case "RemoveVip":
		f.vip = false
		return &rcon.Response{StatusCode: 200}, nil
	default:
		return &rcon.Response{StatusCode: 200}, nil
	}
}
func TestLiveExpiryAndProtection(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().UTC()
	fake := &expiryFakeRCON{vip: true}
	db := NewVIPRewardDatabase()
	if err := db.RegisterGranted("PLAYER1", now.Add(-25*time.Hour)); err != nil {
		t.Fatal(err)
	}
	journal := NewVIPGrantJournal()
	journal.Prepare("PLAYER1", now.Add(-25*time.Hour))
	journal.MarkDispatching("PLAYER1")
	journal.Confirm("PLAYER1")
	dbpath := filepath.Join(dir, "rewards.json")
	jpath := filepath.Join(dir, "journal.json")
	ppath := filepath.Join(dir, "permanent-vips.json")
	if err := db.Save(dbpath); err != nil {
		t.Fatal(err)
	}
	if err := journal.Save(jpath); err != nil {
		t.Fatal(err)
	}
	write := func(ids string) {
		t.Helper()
		if err := os.WriteFile(ppath, []byte(`{"version":1,"type":"reisfeld-permanent-vip-protection","protected_player_ids":`+ids+`}`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(`["PLAYER1"]`)
	c := &RewardGrantController{EnableGrants: true, Client: fake, Database: &db, Journal: &journal, DatabasePath: dbpath, JournalPath: jpath, ProtectionPath: ppath}
	if err := c.Expire(now); err != nil {
		t.Fatal(err)
	}
	if len(fake.commands) != 0 {
		t.Fatalf("protected player was touched: %v", fake.commands)
	}
	write(`[]`)
	if err := c.Expire(now); err != nil {
		t.Fatal(err)
	}
	if len(fake.commands) != 2 || fake.commands[1] != "RemoveVip" {
		t.Fatalf("wrong commands: %v", fake.commands)
	}
	if len(c.Database.Rewards) != 0 || len(c.Journal.Intents) != 0 {
		t.Fatal("expiry not persisted")
	}
	if err := c.Expire(now); err != nil {
		t.Fatal(err)
	}
	if len(fake.commands) != 2 {
		t.Fatal("duplicate RemoveVip")
	}
}
func TestExpiryFailsClosedOnMissingExclusion(t *testing.T) {
	dir := t.TempDir()
	fake := &expiryFakeRCON{vip: true}
	db := NewVIPRewardDatabase()
	journal := NewVIPGrantJournal()
	c := &RewardGrantController{EnableGrants: true, Client: fake, Database: &db, Journal: &journal, DatabasePath: filepath.Join(dir, "db"), JournalPath: filepath.Join(dir, "journal"), ProtectionPath: filepath.Join(dir, "missing")}
	if err := c.Expire(time.Now()); err == nil {
		t.Fatal("missing protection accepted")
	}
	if len(fake.commands) != 0 {
		t.Fatal("RCON called")
	}
}
