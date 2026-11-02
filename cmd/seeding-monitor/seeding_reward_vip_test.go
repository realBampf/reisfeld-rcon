package main

import (
	"reflect"
	"testing"
)

func TestVIPListObject(t *testing.T) {
	existing, err := parseVIPIDs(
		map[string]any{
			"VipPlayerIds": []string{"PERMA1", "PERMA2"},
		},
	)
	if err != nil || !existing["PERMA1"] || !existing["PERMA2"] {
		t.Fatalf("VIP-Liste ungueltig: %v / %v", existing, err)
	}
}

func TestVIPListEncodedString(t *testing.T) {
	existing, err := parseVIPIDs(
		`{"VipPlayerIds":["PERMA1"]}`,
	)
	if err != nil || !existing["PERMA1"] {
		t.Fatalf("Stringformat ungueltig: %v / %v", existing, err)
	}
}

func TestVIPListEmpty(t *testing.T) {
	existing, err := parseVIPIDs(
		map[string]any{"VipPlayerIds": []string{}},
	)
	if err != nil || len(existing) != 0 {
		t.Fatalf("Leere VIP-Liste ungueltig: %v / %v", existing, err)
	}
}

func TestVIPListInvalidFailsClosed(t *testing.T) {
	if _, err := parseVIPIDs(`{}`); err == nil {
		t.Fatal("Fehlende VIP-Liste muss einen Fehler liefern")
	}
}

func TestVIPFilterKeepsPermanentVIP(t *testing.T) {
	eligible := []string{"PERMA1", "PLAYER2", "PLAYER3"}
	existing := map[string]bool{"PERMA1": true}

	got := filterNewVIPCandidates(eligible, existing)
	want := []string{"PLAYER2", "PLAYER3"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Erwartet %v, erhalten %v", want, got)
	}
}

func TestVIPListLiveObjectFormat(t *testing.T) {
	got, err := parseVIPIDs(map[string]any{"vipPlayers": []map[string]string{
		{"iD": "CLAN1", "comment": ""},
		{"iD": "CLAN2", "comment": ""},
	}})
	if err != nil || !got["CLAN1"] || !got["CLAN2"] || len(got) != 2 {
		t.Fatalf("vipPlayers Objektformat: %v %v", got, err)
	}
}

func TestVIPListMissingOrMalformedFailsClosed(t *testing.T) {
	for _, input := range []any{
		map[string]any{"vipPlayers": nil},
		map[string]any{"vipPlayers": []any{map[string]string{"comment": ""}}},
		map[string]any{"VipPlayerIds": []string{"A", "A"}},
	} {
		if _, err := parseVIPIDs(input); err == nil {
			t.Fatalf("Ungueltige VIP-Antwort akzeptiert: %v", input)
		}
	}
}
