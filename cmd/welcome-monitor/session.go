package main

import (
	"errors"

	"github.com/Sledro/hllrcon/rcon"
	"github.com/Sledro/hllrcon/seeding"
)

func getSession(client *rcon.Client) (seeding.ServerSession, error) {
	response, err := client.Execute(
		"GetServerInformation",
		map[string]string{"Name": "session", "Value": ""},
	)
	if err != nil {
		return seeding.ServerSession{}, err
	}

	if response == nil || response.StatusCode != 200 {
		return seeding.ServerSession{}, errors.New("Ungueltige Session-Antwort")
	}

	return seeding.ParseSession(response.ContentBody)
}
