package main

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestRewardDatabasePersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rewards.json")
	now := time.Date(2026, 10, 27, 12, 0, 0, 0, time.UTC)

	db := NewVIPRewardDatabase()

	if err := db.RegisterGranted("PLAYER1", now); err != nil {
		t.Fatal(err)
	}

	if err := db.Save(path); err != nil {
		t.Fatal(err)
	}

	restored, err := LoadVIPRewardDatabase(path)
	if err != nil {
		t.Fatal(err)
	}

	if len(restored.Rewards) != 1 {
		t.Fatalf("Erwartet 1 Reward, erhalten %d", len(restored.Rewards))
	}

	if restored.Rewards[0].ExpiresAt != now.Add(24*time.Hour) {
		t.Fatal("Ablaufzeit stimmt nicht")
	}
}

func TestRewardDatabaseDuplicate(t *testing.T) {
	db := NewVIPRewardDatabase()
	now := time.Now()

	if err := db.RegisterGranted("PLAYER1", now); err != nil {
		t.Fatal(err)
	}

	if err := db.RegisterGranted("PLAYER1", now); err == nil {
		t.Fatal("Doppelter Reward wurde zugelassen")
	}
}

func TestRewardDatabaseExpiry(t *testing.T) {
	db := NewVIPRewardDatabase()
	now := time.Now().UTC()

	db.RegisterGranted("PLAYER1", now)

	if got := db.ExpiredCandidates(now.Add(23 * time.Hour)); len(got) != 0 {
		t.Fatalf("Zu frueh abgelaufen: %v", got)
	}

	got := db.ExpiredCandidates(now.Add(24 * time.Hour))
	if !reflect.DeepEqual(got, []string{"PLAYER1"}) {
		t.Fatalf("Erwarteter Ablauf fehlt: %v", got)
	}
}

func TestRewardDatabasePermanentProtection(t *testing.T) {
	db := NewVIPRewardDatabase()
	now := time.Now().UTC()

	db.RegisterGranted("PLAYER1", now)

	if !db.Protect("PLAYER1") {
		t.Fatal("Schutz konnte nicht aktiviert werden")
	}

	got := db.ExpiredCandidates(now.Add(48 * time.Hour))

	if len(got) != 0 {
		t.Fatalf("Geschuetzter VIP darf nicht entfernt werden: %v", got)
	}
}

func TestRewardDatabaseUnmanagedVIP(t *testing.T) {
	db := NewVIPRewardDatabase()
	now := time.Now().UTC()

	db.Rewards = append(db.Rewards, VIPReward{
		PlayerID:         "CLANVIP",
		GrantedAt:        now,
		ExpiresAt:        now.Add(time.Hour),
		ManagedByRewards: false,
	})

	got := db.ExpiredCandidates(now.Add(48 * time.Hour))
	if len(got) != 0 {
		t.Fatalf("Fremder VIP darf nicht entfernt werden: %v", got)
	}
}
