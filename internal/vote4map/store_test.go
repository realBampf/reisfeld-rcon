package vote4map

import (
	"path/filepath"
	"testing"
	"time"
)

func TestStorePersistenceAndServerIsolation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.sqlite")
	store, err := Open(path, "server-A")
	if err != nil {
		t.Fatal(err)
	}
	s := testState()
	s.Current = "wdeva_warfare_day"
	s.History[s.Current] = History{Played: 3, LastPlayed: time.Now().UTC()}
	s.AutoRound = "round1"
	s.Votes["private-id"] = 2
	if err = store.Save(s, "test", map[string]string{"action": "save"}); err != nil {
		t.Fatal(err)
	}
	store.Close()
	store, err = Open(path, "server-A")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	got, err := store.Load()
	if err != nil || got.History[s.Current].Played != 3 || got.Votes["private-id"] != 2 || got.AutoRound != "round1" {
		t.Fatalf("persistence: %+v %v", got, err)
	}
	events, err := store.Events()
	if err != nil || len(events) != 1 {
		t.Fatal("audit persistence", err)
	}
	other, err := Open(path, "server-B")
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	blank, err := other.Load()
	if err != nil || blank.Current != "" {
		t.Fatal("server isolation", err)
	}
}
