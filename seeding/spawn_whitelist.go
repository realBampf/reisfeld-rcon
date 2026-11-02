package seeding

import "math"

const spawnWhitelistRadius = 500.0

type preSpawnPosition struct {
    X float64
    Y float64
}

// Bekannte RCON-Positionen vor dem ersten Spawn.
// Mehrere Positionen pro Karte sind moeglich.
var preSpawnPositions = map[string][]preSpawnPosition{
    "wdevd_warfare_day": {
        {X: -94034.76879544699, Y: -51778.174182598355},
        {X: -94072.48475052473, Y: 27358.435313490976},
    },
    "wdevb_warfare_day": {
        {X: -92271.76254320296, Y: 51725.597146360626},
    },
}

func IsSpawnWhitelisted(mapID string, p Player) bool {
    if p.Team != 1 && p.Team != 6 {
        return false
    }

    positions, found := preSpawnPositions[mapID]
    if !found {
        return false
    }

    x := p.WorldPosition.X
    y := p.WorldPosition.Y

    if math.IsNaN(x) || math.IsNaN(y) ||
        math.IsInf(x, 0) || math.IsInf(y, 0) {
        return false
    }

    for _, position := range positions {
        dx := x - position.X
        dy := y - position.Y

        if dx*dx+dy*dy <= spawnWhitelistRadius*spawnWhitelistRadius {
            return true
        }
    }

    return false
}
