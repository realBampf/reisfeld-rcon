package main

import (
	"testing"
	"time"
)

func TestRewardPermanentVIPGuard(t *testing.T) {
	fake := &fakeRewardRCON{}
	controller := newTestRewardController(t, fake)

	controller.PermanentVIPs = map[string]bool{
		"CLANVIP": true,
	}

	if err := controller.Grant("CLANVIP", time.Now()); err == nil {
		t.Fatal("Geschuetzter VIP wurde nicht blockiert")
	}

	if len(fake.calls) != 0 {
		t.Fatalf("RCON trotz Schutzliste aufgerufen: %v", fake.calls)
	}
}

func TestRewardMissingProtectionList(t *testing.T) {
	fake := &fakeRewardRCON{}
	controller := newTestRewardController(t, fake)

	controller.PermanentVIPs = nil

	if err := controller.Grant("PLAYER1", time.Now()); err == nil {
		t.Fatal("Fehlende Schutzliste nicht erkannt")
	}

	if len(fake.calls) != 0 {
		t.Fatal("RCON trotz fehlender Schutzliste aufgerufen")
	}
}
