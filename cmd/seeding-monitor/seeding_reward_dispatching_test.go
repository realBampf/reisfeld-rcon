package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestVIPGrantJournalDispatching(t *testing.T) {
	j := NewVIPGrantJournal()

	if err := j.Prepare("PLAYER1", time.Now()); err != nil {
		t.Fatal(err)
	}

	if err := j.Confirm("PLAYER1"); err == nil {
		t.Fatal("Bestaetigung ohne Dispatching zugelassen")
	}

	if err := j.MarkDispatching("PLAYER1"); err != nil {
		t.Fatal(err)
	}

	if err := j.MarkDispatching("PLAYER1"); err == nil {
		t.Fatal("Doppeltes Dispatching zugelassen")
	}

	if err := j.Confirm("PLAYER1"); err != nil {
		t.Fatal(err)
	}

	if err := j.MarkDispatching("PLAYER1"); err == nil {
		t.Fatal("Bestaetigten Auftrag erneut gestartet")
	}
}

func TestVIPGrantJournalDispatchingSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.json")
	j := NewVIPGrantJournal()

	if err := j.Prepare("PLAYER1", time.Now()); err != nil {
		t.Fatal(err)
	}

	if err := j.MarkDispatching("PLAYER1"); err != nil {
		t.Fatal(err)
	}

	if err := j.Save(path); err != nil {
		t.Fatal(err)
	}

	restored, err := LoadVIPGrantJournal(path)
	if err != nil {
		t.Fatal(err)
	}

	if len(restored.Intents) != 1 ||
		restored.Intents[0].Status != "dispatching" {
		t.Fatal("Unsicherer Auftragsstatus verloren")
	}

	if err := restored.MarkDispatching("PLAYER1"); err == nil {
		t.Fatal("Unklaren Auftrag erneut freigegeben")
	}
}
