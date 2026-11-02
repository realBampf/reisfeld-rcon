package main

import (
	"strings"

	"github.com/Sledro/hllrcon/seeding"
)

// playerHasSquad prueft, ob ein Spieler einem Squad zugeordnet ist.
// Ein Spieler ohne Squad darf spaeter nicht sanktioniert werden.
func playerHasSquad(p seeding.Player) bool {
	return p.Role == 20 || strings.TrimSpace(p.Platoon) != ""
}
