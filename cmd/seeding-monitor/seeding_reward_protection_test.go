package main

import (
	"testing"
	"time"
)

func TestProtectedVIPNeverRemoved(t *testing.T) {
	db := NewVIPRewardDatabase()
	now := time.Now()

	db.RegisterGranted("CLANVIP", now.Add(-48*time.Hour))

	protected := map[string]bool{
		"CLANVIP": true,
	}

	if CanAutomaticallyRemoveVIP("CLANVIP", &db, protected, now) {
		t.Fatal("Geschuetzter VIP zur Entfernung freigegeben")
	}
}

func TestRewardVIPExpiryAllowed(t *testing.T) {
	db := NewVIPRewardDatabase()
	now := time.Now()

	db.RegisterGranted("REWARD1", now.Add(-48*time.Hour))

	protected := map[string]bool{}

	if !CanAutomaticallyRemoveVIP("REWARD1", &db, protected, now) {
		t.Fatal("Abgelaufener Reward nicht erkannt")
	}
}

func TestVIPRemovalFailsClosed(t *testing.T) {
	db := NewVIPRewardDatabase()
	now := time.Now()

	db.RegisterGranted("REWARD1", now.Add(-48*time.Hour))

	if CanAutomaticallyRemoveVIP("REWARD1", &db, nil, now) {
		t.Fatal("Entfernung ohne Schutzliste zugelassen")
	}
}

func TestUnknownVIPNeverRemoved(t *testing.T) {
	db := NewVIPRewardDatabase()

	if CanAutomaticallyRemoveVIP(
		"UNKNOWN",
		&db,
		map[string]bool{},
		time.Now(),
	) {
		t.Fatal("Unbekannter VIP zur Entfernung freigegeben")
	}
}
