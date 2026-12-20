package seeding

import "strings"

type MapProfile struct {
	MapID    string
	Zone     Zone
	Verified bool
}

var ApprovedMaps = map[string]MapProfile{
	// X-axis maps
	"wdevg_warfare_day": {
		MapID:    "wdevg_warfare_day",
		Zone:     Zone{Axis: "x", MinX: -20000, MaxX: 20000},
		Verified: true,
	},
	"wdevd_warfare_day": {
		MapID:    "wdevd_warfare_day",
		Zone:     Zone{Axis: "x", MinX: -20000, MaxX: 20000},
		Verified: true,
	},
	"wdevb_warfare_day": {
		MapID:    "wdevb_warfare_day",
		Zone:     Zone{Axis: "x", MinX: -20000, MaxX: 20000},
		Verified: true,
	},
	"wdeve_warfare_day": {
		MapID:    "wdeve_warfare_day",
		Zone:     Zone{Axis: "x", MinX: -20000, MaxX: 20000},
		Verified: true,
	},
	"wdeva_warfare_day": {
		MapID:    "wdeva_warfare_day",
		Zone:     Zone{Axis: "x-reversed", MinX: -20000, MaxX: 20000},
		Verified: true,
	},

	// Y-axis maps
	"wdevc_warfare_day": {
		MapID:    "wdevc_warfare_day",
		Zone:     Zone{Axis: "y", MinX: -20000, MaxX: 20000},
		Verified: true,
	},
	"wdevf_warfare_day": {
		MapID:    "wdevf_warfare_day",
		Zone:     Zone{Axis: "y", MinX: -20000, MaxX: 20000},
		Verified: true,
	},
}

func GetApprovedZone(session ServerSession) (Zone, bool) {
	if !strings.EqualFold(session.GameMode, "Warfare") {
		return Zone{}, false
	}

	profile, found := ApprovedMaps[session.MapID]
	if !found {
		return Zone{}, false
	}

	return profile.Zone, true
}

func IsVerifiedMap(mapID string) bool {
	profile, found := ApprovedMaps[mapID]
	return found && profile.Verified
}
