package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Sledro/hllrcon/rcon"
)

// parseVIPIDs wertet ausschliesslich die dokumentierte
// VipPlayerIds-Liste aus. Unbekannte Formate sind Fehler.
func parseVIPIDs(body any) (map[string]bool, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	// RCON kann ContentBody als JSON-kodierten String liefern.
	var encoded string
	if json.Unmarshal(raw, &encoded) == nil {
		raw = []byte(encoded)
	}

	var payload struct {
		VipPlayerIds []string        `json:"VipPlayerIds"`
		VIPPlayers   json.RawMessage `json:"vipPlayers"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("VIP-Antwort ungueltig: %w", err)
	}

	ids := make(map[string]bool)
	var playerIDs []string
	if payload.VipPlayerIds != nil {
		playerIDs = payload.VipPlayerIds
	} else if payload.VIPPlayers != nil {
		var players []struct {
			ID string `json:"iD"`
		}
		if err := json.Unmarshal(payload.VIPPlayers, &players); err != nil || players == nil {
			return nil, errors.New("vipPlayers-Format ungueltig")
		}
		for _, player := range players {
			playerIDs = append(playerIDs, player.ID)
		}
	} else {
		return nil, errors.New("VIP-Liste fehlt")
	}
	for _, id := range playerIDs {
		id = strings.TrimSpace(id)
		if id == "" || ids[id] {
			return nil, errors.New("Leere oder doppelte VIP-ID")
		}
		ids[id] = true
	}

	return ids, nil
}

// getExistingVIPs fuehrt ausschliesslich eine Leseabfrage aus.
func getExistingVIPs(client *rcon.Client) (map[string]bool, error) {
	resp, err := client.Execute(
		"GetServerInformation",
		map[string]string{
			"Name":  "vipplayers",
			"Value": "",
		},
	)
	if err != nil {
		return nil, err
	}

	if resp == nil || resp.StatusCode != 200 {
		return nil, errors.New("VIP-Abfrage fehlgeschlagen")
	}

	return parseVIPIDs(resp.ContentBody)
}

// filterNewVIPCandidates schliesst bestehende VIPs aus.
func filterNewVIPCandidates(
	eligible []string,
	existing map[string]bool,
) []string {
	result := make([]string, 0, len(eligible))

	for _, id := range eligible {
		if id != "" && !existing[id] {
			result = append(result, id)
		}
	}

	return result
}
