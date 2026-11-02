package seeding

type Player struct {
	ID   string `json:"iD"`
	Name string `json:"name"`
	Team int `json:"team"`
        Role int `json:"role"`
	Platoon string `json:"platoon"`
	PlatoonIndex int `json:"platoonIndex"`

	WorldPosition struct {
		X float64 `json:"x"`
		Y float64 `json:"y"`
		Z float64 `json:"z"`
	} `json:"worldPosition"`
}

type Zone struct {
	Axis string
	MinX float64
	MaxX float64
}

func ViolatesSeeding(p Player, zone Zone) bool {
	switch zone.Axis {

	case "x", "":
		// Blue left, red right.
		switch p.Team {
		case 1:
			return p.WorldPosition.X > zone.MaxX
		case 6:
			return p.WorldPosition.X < zone.MinX
		}

	case "x-reversed":
		// Van Tuong: red left, blue right.
		switch p.Team {
		case 1:
			return p.WorldPosition.X < zone.MinX
		case 6:
			return p.WorldPosition.X > zone.MaxX
		}

	case "y":
		// Blue bottom, red top.
		switch p.Team {
		case 1:
			return p.WorldPosition.Y < zone.MinX
		case 6:
			return p.WorldPosition.Y > zone.MaxX
		}
	}

	return false
}
