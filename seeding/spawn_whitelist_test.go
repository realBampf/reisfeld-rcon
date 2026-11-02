package seeding

import "testing"

func TestSpawnWhitelist(t *testing.T) {
    tests := []struct {
        name     string
        mapID    string
        team     int
        x, y     float64
        expected bool
    }{
        {"Dak To Vietnam", "wdevd_warfare_day", 6, -94034.7688, -51778.1742, true},
        {"Dak To USA", "wdevd_warfare_day", 1, -94034.7688, -51778.1742, true},
        {"Dak To Vietnam Deployment nach Mapwechsel", "wdevd_warfare_day", 6, -94072.48475052473, 27358.435313490976, true},
        {"Dak To Nahe Position", "wdevd_warfare_day", 6, -93900, -51700, true},
        {"Dak To Ausserhalb Radius", "wdevd_warfare_day", 6, -93000, -51778, false},

        {"Quang Ngai Vietnam", "wdevb_warfare_day", 6, -92271.7625, 51725.5971, true},
        {"Quang Ngai USA", "wdevb_warfare_day", 1, -92271.7625, 51725.5971, true},
        {"Quang Ngai Nahe Position", "wdevb_warfare_day", 6, -92150, 51800, true},
        {"Quang Ngai Ausserhalb Radius", "wdevb_warfare_day", 1, -91000, 51725, false},

        {"Andere Karte", "wdeve_warfare_day", 6, -94034.7688, -51778.1742, false},
        {"Unbekanntes Team", "wdevd_warfare_day", 0, -94034.7688, -51778.1742, false},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            p := Player{Team: tt.team}
            p.WorldPosition.X = tt.x
            p.WorldPosition.Y = tt.y

            result := IsSpawnWhitelisted(tt.mapID, p)

            if result != tt.expected {
                t.Errorf("expected %v, got %v", tt.expected, result)
            }
        })
    }
}
