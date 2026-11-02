package seeding

// IsRedeployed erkennt Spieler ohne aktive Weltposition.
// Bei HLL Vietnam liefert RCON im Redeploy-Bildschirm
// nach unseren bisherigen Tests (0,0,0).
func IsRedeployed(p Player) bool {
	return p.WorldPosition.X == 0 &&
		p.WorldPosition.Y == 0 &&
		p.WorldPosition.Z == 0
}
