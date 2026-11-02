package main

import (
	"github.com/Sledro/hllrcon/rcon"
	"testing"
)

type attendanceFixture struct{ body any }

func (fixture attendanceFixture) Execute(string, any) (*rcon.Response, error) {
	return &rcon.Response{StatusCode: 200, ContentBody: fixture.body}, nil
}

func TestRewardAttendanceIncludesPlayersWithoutCoordinates(t *testing.T) {
	fixture := attendanceFixture{body: `{"players":[{"iD":"A","name":"Spawn screen"},{"iD":"B","worldPosition":null}]}`}
	players, err := getRewardPlayers(fixture)
	if err != nil || len(players) != 2 || players[0].ID != "A" || players[1].ID != "B" {
		t.Fatalf("players=%v err=%v", players, err)
	}
}

func TestRewardAttendanceRejectsDuplicateAndMissingIDs(t *testing.T) {
	for _, body := range []string{`{"players":[{"iD":"A"},{"iD":"A"}]}`, `{"players":[{}]}`} {
		if _, err := getRewardPlayers(attendanceFixture{body: body}); err == nil {
			t.Fatalf("accepted %s", body)
		}
	}
}
