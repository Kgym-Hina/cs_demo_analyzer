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
	name     string
	minX     float64
	maxX     float64
	minY     float64
	maxY     float64
	centerX  float64
	centerY  float64
	priority int
}

func NewMapper() Mapper {
	regions := []region{
		// Bombsites and spawns are checked before the wider route areas.
		{name: "A Site", minX: -650, maxX: 520, minY: -2550, maxY: -1600, centerX: -50, centerY: -2075, priority: 100},
		{name: "B Site", minX: -2550, maxX: -1450, minY: -650, maxY: 350, centerX: -2000, centerY: -150, priority: 100},
		{name: "T Spawn", minX: 980, maxX: 1750, minY: -650, maxY: 250, centerX: 1370, centerY: -200, priority: 100},
		{name: "CT Spawn", minX: -2250, maxX: -1250, minY: -2600, maxY: -1300, centerX: -1750, centerY: -1950, priority: 100},
		{name: "B Apartments", minX: -2550, maxX: -1400, minY: 0, maxY: 950, centerX: -1975, centerY: 475, priority: 95},
		{name: "Market", minX: -3050, maxX: -2050, minY: -1000, maxY: 50, centerX: -2550, centerY: -475, priority: 95},
		{name: "Palace", minX: 780, maxX: 1550, minY: -2600, maxY: -1450, centerX: 1165, centerY: -2025, priority: 95},
		{name: "A Ramp", minX: 180, maxX: 1050, minY: -1800, maxY: -850, centerX: 615, centerY: -1325, priority: 90},
		{name: "Jungle", minX: -1350, maxX: -250, minY: -1850, maxY: -950, centerX: -800, centerY: -1400, priority: 85},
		{name: "Connector", minX: -720, maxX: 80, minY: -1550, maxY: -780, centerX: -320, centerY: -1165, priority: 85},
		{name: "Stairs", minX: 20, maxX: 470, minY: -1850, maxY: -1250, centerX: 245, centerY: -1550, priority: 80},
		{name: "Top Mid", minX: -220, maxX: 700, minY: -260, maxY: 360, centerX: 240, centerY: 50, priority: 80},
		{name: "Mid", minX: -650, maxX: 620, minY: -980, maxY: -120, centerX: -15, centerY: -550, priority: 75},
		{name: "Window", minX: -1900, maxX: -760, minY: -950, maxY: -100, centerX: -1330, centerY: -525, priority: 75},
		{name: "Underpass", minX: -1320, maxX: -470, minY: -1250, maxY: -300, centerX: -895, centerY: -775, priority: 70},
		{name: "Short", minX: -1450, maxX: -420, minY: 120, maxY: 850, centerX: -935, centerY: 485, priority: 70},
		{name: "Catwalk", minX: -850, maxX: 120, minY: 50, maxY: 700, centerX: -365, centerY: 375, priority: 65},
		{name: "Side Alley", minX: 620, maxX: 1150, minY: -850, maxY: 250, centerX: 885, centerY: -300, priority: 60},
	}

	return Mapper{regions: regions}
}

func (m Mapper) Area(x, y float64) string {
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
