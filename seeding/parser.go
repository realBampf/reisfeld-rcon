package seeding

import (
	"encoding/json"
	"fmt"
)

type playerList struct {
	Players []Player `json:"players"`
}

func ParsePlayers(body any) ([]Player, error) {
	var data []byte
	var err error

	if text, ok := body.(string); ok {
		data = []byte(text)
	} else {
		data, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encode RCON response: %w", err)
		}
	}

	var result playerList
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("decode players: %w", err)
	}

	if result.Players == nil {
		return nil, fmt.Errorf("players field missing")
	}

	return result.Players, nil
}
