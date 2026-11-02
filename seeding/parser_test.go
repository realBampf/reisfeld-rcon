package seeding

import "testing"

func TestParsePlayers(t *testing.T) {
	body := `{
        "players": [{
            "iD": "test-player",
            "name": "ExamplePlayer",
            "team": 1,
            "worldPosition": {
                "x": -156.403,
                "y": 58.315,
                "z": 203.744
            }
        }]
    }`

	players, err := ParsePlayers(body)
	if err != nil {
		t.Fatal(err)
	}

	if len(players) != 1 {
		t.Fatalf("expected 1 player, got %d", len(players))
	}

	if players[0].Name != "ExamplePlayer" ||
		players[0].Team != 1 ||
		players[0].WorldPosition.X != -156.403 {
		t.Fatalf("unexpected player data: %+v", players[0])
	}
}
