package seeding

import (
	"encoding/json"
	"fmt"
)

type ServerSession struct {
	MapID       string `json:"mapId"`
	MapName     string `json:"mapName"`
	GameMode    string `json:"gameMode"`
	PlayerCount int    `json:"playerCount"`
}

func ParseSession(body any) (ServerSession, error) {
	var result ServerSession
	var data []byte
	var err error

	if s, ok := body.(string); ok {
		data = []byte(s)
	} else {
		data, err = json.Marshal(body)
		if err != nil {
			return result, err
		}
	}

	if err := json.Unmarshal(data, &result); err != nil {
		return result, err
	}

	if result.MapID == "" || result.GameMode == "" {
		return result, fmt.Errorf("missing map ID or game mode")
	}

	return result, nil
}
