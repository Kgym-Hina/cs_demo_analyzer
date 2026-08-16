package nuke

import "math"

const Unknown = "Unknown"

// Mapper converts Nuke world coordinates into coarse callouts. Nuke has two
// playable levels, so the vertical bounds are part of every region.
type Mapper struct {
	regions []region
}

type region struct {
	name             string
	minX, maxX       float64
	minY, maxY       float64
	minZ, maxZ       float64
	centerX, centerY float64
	centerZ          float64
}

func NewMapper() Mapper {
	return Mapper{regions: []region{
		// Bombsites and spawns are checked before the wider route areas.
		{name: "A Site", minX: -100, maxX: 950, minY: -650, maxY: 250, minZ: -495, maxZ: 300, centerX: 400, centerY: -150, centerZ: -200},
		{name: "B Site", minX: -2150, maxX: -1250, minY: 200, maxY: 1100, minZ: -1800, maxZ: -495, centerX: -1700, centerY: 650, centerZ: -850},
		{name: "T Spawn", minX: -2250, maxX: -1600, minY: -1350, maxY: -850, minZ: -500, maxZ: 100, centerX: -1900, centerY: -1100, centerZ: -350},
		{name: "CT Spawn", minX: 2200, maxX: 2850, minY: -750, maxY: -100, minZ: -500, maxZ: 100, centerX: 2500, centerY: -420, centerZ: -290},

		// Lower level.
		{name: "Window", minX: -1450, maxX: -900, minY: 450, maxY: 950, minZ: -1800, maxZ: -495, centerX: -1175, centerY: 700, centerZ: -850},
		{name: "Decon", minX: -2150, maxX: -1450, minY: -50, maxY: 550, minZ: -1800, maxZ: -495, centerX: -1800, centerY: 250, centerZ: -850},
		{name: "Back Vents", minX: -1650, maxX: -950, minY: -300, maxY: 500, minZ: -1800, maxZ: -495, centerX: -1300, centerY: 100, centerZ: -850},
		{name: "Tunnels", minX: -1200, maxX: -350, minY: 0, maxY: 700, minZ: -1800, maxZ: -495, centerX: -750, centerY: 350, centerZ: -850},
		{name: "Doors", minX: -1150, maxX: -500, minY: 250, maxY: 700, minZ: -1800, maxZ: -495, centerX: -825, centerY: 475, centerZ: -850},
		{name: "Dark", minX: -1650, maxX: -1200, minY: 200, maxY: 650, minZ: -1800, maxZ: -495, centerX: -1425, centerY: 425, centerZ: -850},
		{name: "Secret", minX: -1150, maxX: -350, minY: -1550, maxY: -800, minZ: -1400, maxZ: -495, centerX: -750, centerY: -1150, centerZ: -900},
		{name: "Bottom Ramp", minX: 250, maxX: 1000, minY: 450, maxY: 1150, minZ: -1800, maxZ: -495, centerX: 625, centerY: 800, centerZ: -900},

		// Upper level and outside.
		{name: "T Roof", minX: -2050, maxX: -1300, minY: -850, maxY: -300, minZ: -50, maxZ: 500, centerX: -1675, centerY: -575, centerZ: 150},
		{name: "Silo", minX: -1050, maxX: -500, minY: -900, maxY: -300, minZ: -50, maxZ: 800, centerX: -775, centerY: -600, centerZ: 250},
		{name: "T Red", minX: -1050, maxX: -350, minY: -1400, maxY: -950, minZ: -500, maxZ: 100, centerX: -700, centerY: -1175, centerZ: -300},
		{name: "Outside", minX: -1500, maxX: 500, minY: -1550, maxY: -750, minZ: -500, maxZ: 150, centerX: -500, centerY: -1150, centerZ: -300},
		{name: "Garage", minX: 850, maxX: 1800, minY: -1500, maxY: -700, minZ: -500, maxZ: 150, centerX: 1325, centerY: -1100, centerZ: -300},
		{name: "CT Red", minX: 200, maxX: 900, minY: -1500, maxY: -950, minZ: -500, maxZ: 150, centerX: 550, centerY: -1225, centerZ: -300},
		{name: "Main", minX: 350, maxX: 1000, minY: -1150, maxY: -500, minZ: -500, maxZ: 300, centerX: 675, centerY: -825, centerZ: -150},
		{name: "Lobby", minX: -1300, maxX: -550, minY: -1100, maxY: -350, minZ: -500, maxZ: 300, centerX: -925, centerY: -725, centerZ: -150},
		{name: "Squeaky", minX: -1050, maxX: -550, minY: -1200, maxY: -650, minZ: -500, maxZ: 300, centerX: -800, centerY: -925, centerZ: -150},
		{name: "Hut", minX: -650, maxX: 50, minY: -900, maxY: -400, minZ: -500, maxZ: 300, centerX: -300, centerY: -650, centerZ: -150},
		{name: "Radio", minX: -850, maxX: -250, minY: -500, maxY: 150, minZ: -500, maxZ: 300, centerX: -550, centerY: -175, centerZ: -150},
		{name: "Trophy", minX: -450, maxX: 150, minY: -250, maxY: 350, minZ: -500, maxZ: 300, centerX: -150, centerY: 50, centerZ: -150},
		{name: "Control", minX: 100, maxX: 800, minY: 250, maxY: 850, minZ: -500, maxZ: 300, centerX: 450, centerY: 550, centerZ: -150},
		{name: "Ramp", minX: 250, maxX: 1000, minY: 450, maxY: 1150, minZ: -495, maxZ: 300, centerX: 625, centerY: 800, centerZ: -150},
		{name: "Rafters", minX: 300, maxX: 1000, minY: -100, maxY: 450, minZ: 0, maxZ: 500, centerX: 650, centerY: 175, centerZ: 200},
		{name: "Heaven", minX: 900, maxX: 1800, minY: -650, maxY: 50, minZ: -50, maxZ: 650, centerX: 1350, centerY: -300, centerZ: 250},
		{name: "Hell", minX: 900, maxX: 1700, minY: -1050, maxY: -300, minZ: -700, maxZ: 0, centerX: 1300, centerY: -675, centerZ: -350},
		{name: "Lockers", minX: 1400, maxX: 2150, minY: -850, maxY: -250, minZ: -500, maxZ: 300, centerX: 1775, centerY: -550, centerZ: -150},
		{name: "CT Box", minX: 1750, maxX: 2300, minY: -850, maxY: -300, minZ: -500, maxZ: 300, centerX: 2025, centerY: -575, centerZ: -150},
		{name: "Vent", minX: -350, maxX: 150, minY: -700, maxY: -250, minZ: -1400, maxZ: 300, centerX: -100, centerY: -475, centerZ: -400},
	}}
}

func (m Mapper) Area(x, y, z float64) string {
	for _, candidate := range m.regions {
		if x >= candidate.minX && x <= candidate.maxX &&
			y >= candidate.minY && y <= candidate.maxY &&
			z >= candidate.minZ && z <= candidate.maxZ {
			return candidate.name
		}
	}

	if len(m.regions) == 0 {
		return Unknown
	}

	// When a player is on a ledge or map edge, use the nearest region on the
	// same level before falling back to any nearby callout.
	lower := z < -495
	nearest := m.regions[0]
	nearestDistance := math.MaxFloat64
	for _, candidate := range m.regions {
		candidateLower := candidate.centerZ < -495
		levelPenalty := 0.0
		if lower != candidateLower {
			levelPenalty = 1000000
		}
		dx := x - candidate.centerX
		dy := y - candidate.centerY
		dz := z - candidate.centerZ
		distance := dx*dx + dy*dy + dz*dz + levelPenalty
		if distance < nearestDistance {
			nearest = candidate
			nearestDistance = distance
		}
	}

	return nearest.name
}
