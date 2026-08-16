package mirage

import "math"

const Unknown = "Unknown"

// Mapper converts Mirage world coordinates into coarse, player-facing callouts.
// The bounds intentionally describe zones rather than individual props. This keeps
// the output useful for review while avoiding a tick-by-tick coordinate dump.
type Mapper struct {
	regions []region
}

type region struct {
	name    string
	minX    float64
	maxX    float64
	minY    float64
	maxY    float64
	centerX float64
	centerY float64
}

func NewMapper() Mapper {
	regions := []region{
		// Bombsites and spawns are checked before the wider route areas.
		{name: "A Site", minX: -1300, maxX: 520, minY: -2750, maxY: -2050, centerX: -400, centerY: -2350},
		{name: "B Site", minX: -2600, maxX: -1400, minY: 100, maxY: 700, centerX: -2000, centerY: 400},
		{name: "T Spawn", minX: 980, maxX: 1750, minY: -650, maxY: 200, centerX: 1370, centerY: -200},
		{name: "CT Spawn", minX: -2250, maxX: -1250, minY: -2600, maxY: -1300, centerX: -1750, centerY: -1950},
		{name: "B Apartments", minX: -2550, maxX: -1400, minY: 700, maxY: 1000, centerX: -1975, centerY: 825},
		{name: "Market", minX: -3050, maxX: -2050, minY: -1000, maxY: 50, centerX: -2550, centerY: -475},
		{name: "Palace", minX: 780, maxX: 1600, minY: -1900, maxY: -650, centerX: 1200, centerY: -1300},
		{name: "A Ramp", minX: 180, maxX: 1050, minY: -1800, maxY: -850, centerX: 615, centerY: -1325},
		{name: "Jungle", minX: -1350, maxX: -250, minY: -1850, maxY: -950, centerX: -800, centerY: -1400},
		{name: "Connector", minX: -720, maxX: 80, minY: -1550, maxY: -780, centerX: -320, centerY: -1165},
		{name: "Stairs", minX: -800, maxX: -200, minY: -1850, maxY: -1250, centerX: -500, centerY: -1550},
		{name: "Top Mid", minX: -220, maxX: 700, minY: -260, maxY: 360, centerX: 240, centerY: 50},
		{name: "Top Mid", minX: 250, maxX: 850, minY: -1300, maxY: -650, centerX: 475, centerY: -900},
		{name: "Mid", minX: -650, maxX: 350, minY: -1250, maxY: -650, centerX: -160, centerY: -887},
		{name: "Window", minX: -1900, maxX: -760, minY: -1300, maxY: -450, centerX: -1330, centerY: -900},
		{name: "Ladder Room", minX: -1350, maxX: -700, minY: -350, maxY: 150, centerX: -1010, centerY: -100},
		{name: "Underpass", minX: -1000, maxX: -200, minY: 100, maxY: 800, centerX: -475, centerY: 412},
		{name: "Short", minX: -850, maxX: 350, minY: -800, maxY: -100, centerX: -125, centerY: -425},
		{name: "Side Alley", minX: 620, maxX: 1150, minY: 150, maxY: 650, centerX: 885, centerY: 400},
	}

	return Mapper{regions: regions}
}

func (m Mapper) Area(x, y, _ float64) string {
	if x == 0 && y == 0 {
		// The origin is a valid Top Mid position on Mirage. It is not an
		// indication that the parser lost the player's coordinates.
		return "Top Mid"
	}

	for _, candidate := range m.regions {
		if x >= candidate.minX && x <= candidate.maxX && y >= candidate.minY && y <= candidate.maxY {
			return candidate.name
		}
	}

	if len(m.regions) == 0 {
		return Unknown
	}

	// A coarse nearest-zone fallback is more useful to an LLM than a raw
	// coordinate when a player is on a stair, ledge, or map edge.
	nearest := m.regions[0]
	nearestDistance := math.MaxFloat64
	for _, candidate := range m.regions {
		dx := float64(x - candidate.centerX)
		dy := float64(y - candidate.centerY)
		distance := dx*dx + dy*dy
		if distance < nearestDistance {
			nearest = candidate
			nearestDistance = distance
		}
	}

	return nearest.name
}
