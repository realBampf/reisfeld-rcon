package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestVIPGrantJournalPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.json")
	now := time.Now().UTC()

	journal := NewVIPGrantJournal()
	if err := journal.Prepare("PLAYER1", now); err != nil {
		t.Fatal(err)
	}

	if err := journal.Save(path); err != nil {
		t.Fatal(err)
	}

	restored, err := LoadVIPGrantJournal(path)
	if err != nil {
		t.Fatal(err)
	}

	if len(restored.Intents) != 1 ||
		restored.Intents[0].Status != "prepared" {
		t.Fatal("Offener Vergabeauftrag wurde nicht wiederhergestellt")
	}
}

func TestVIPGrantJournalDuplicate(t *testing.T) {
	journal := NewVIPGrantJournal()
	now := time.Now()

	if err := journal.Prepare("PLAYER1", now); err != nil {
		t.Fatal(err)
	}

	if err := journal.Prepare("PLAYER1", now); err == nil {
		t.Fatal("Doppelte Vergabevorbereitung zugelassen")
	}
}

func TestVIPGrantJournalConfirm(t *testing.T) {
	journal := NewVIPGrantJournal()

	if err := journal.Prepare("PLAYER1", time.Now()); err != nil {
		t.Fatal(err)
	}

	if err := journal.MarkDispatching("PLAYER1"); err != nil {
		t.Fatal(err)
	}

	if err := journal.Confirm("PLAYER1"); err != nil {
		t.Fatal(err)
	}

	if journal.Intents[0].Status != "confirmed" {
		t.Fatal("Vergabeauftrag wurde nicht bestaetigt")
	}

	if err := journal.Confirm("PLAYER1"); err == nil {
		t.Fatal("Doppelte Bestaetigung zugelassen")
	}
}

func TestVIPGrantJournalInvalidFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.json")
	if err := os.WriteFile(path, []byte("kaputt"), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := LoadVIPGrantJournal(path); err == nil {
		t.Fatal("Ungueltige Datei muss abgelehnt werden")
	}
}
