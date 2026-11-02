package main

import (
	"errors"
	"github.com/Sledro/hllrcon/rcon"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type uncertainRemovalRCON struct{ removes int }

func (f *uncertainRemovalRCON) Execute(cmd string, body any) (*rcon.Response, error) {
	switch cmd {
	case "GetServerInformation":
		return &rcon.Response{StatusCode: 200, ContentBody: map[string]any{"VipPlayerIds": []string{"PLAYER1"}}}, nil
	case "RemoveVip":
		f.removes++
		return nil, errors.New("connection dropped")
	}
	return &rcon.Response{StatusCode: 200}, nil
}
func TestUncertainRemovalIsNeverRetried(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().UTC()
	r := &uncertainRemovalRCON{}
	db := NewVIPRewardDatabase()
	if err := db.RegisterGranted("PLAYER1", now.Add(-25*time.Hour)); err != nil {
		t.Fatal(err)
	}
	journal := NewVIPGrantJournal()
	if err := journal.Prepare("PLAYER1", now.Add(-25*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := journal.MarkDispatching("PLAYER1"); err != nil {
		t.Fatal(err)
	}
	if err := journal.Confirm("PLAYER1"); err != nil {
		t.Fatal(err)
	}
	dbp := filepath.Join(dir, "rewards.json")
	jp := filepath.Join(dir, "journal.json")
	pp := filepath.Join(dir, "permanent-vips.json")
	if err := db.Save(dbp); err != nil {
		t.Fatal(err)
	}
	if err := journal.Save(jp); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pp, []byte(`{"version":1,"type":"reisfeld-permanent-vip-protection","protected_player_ids":[]}`), 0600); err != nil {
		t.Fatal(err)
	}
	c := &RewardGrantController{EnableGrants: true, Client: r, Database: &db, Journal: &journal, DatabasePath: dbp, JournalPath: jp, ProtectionPath: pp}
	if err := c.Expire(now); err == nil {
		t.Fatal("expected uncertain failure")
	}
	if err := c.Expire(now); err == nil {
		t.Fatal("expected blocked replay")
	}
	if r.removes != 1 {
		t.Fatalf("RemoveVip called %d times", r.removes)
	}
}
