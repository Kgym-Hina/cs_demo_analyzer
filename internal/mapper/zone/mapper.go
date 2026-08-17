package zone

import "math"

const Unknown = "Unknown"

// Region describes a coarse semantic area in world coordinates. The mapper is
// deliberately zone-based: it is used to label events, not to expose raw
// player positions.
type Region struct {
	Name string

	MinX, MaxX float64
	MinY, MaxY float64
	MinZ, MaxZ float64

	CenterX, CenterY, CenterZ float64
}

// Mapper converts world coordinates to the nearest configured region.
type Mapper struct {
	regions []Region
	useZ    bool
}

func New2D(regions []Region) Mapper {
	return Mapper{regions: regions}
}

func New3D(regions []Region) Mapper {
	return Mapper{regions: regions, useZ: true}
}

func (m Mapper) Area(x, y, z float64) string {
	for _, candidate := range m.regions {
		if x < candidate.MinX || x > candidate.MaxX || y < candidate.MinY || y > candidate.MaxY {
			continue
		}
		if m.useZ && (z < candidate.MinZ || z > candidate.MaxZ) {
			continue
		}
		return candidate.Name
	}

	if len(m.regions) == 0 {
		return Unknown
	}

	nearest := m.regions[0]
	nearestDistance := math.MaxFloat64
	for _, candidate := range m.regions {
		dx := x - candidate.CenterX
		dy := y - candidate.CenterY
		distance := dx*dx + dy*dy
		if m.useZ {
			dz := z - candidate.CenterZ
			distance += dz * dz
			if (z < -50) != (candidate.CenterZ < -50) {
				distance += 1000000
			}
		}
		if distance < nearestDistance {
			nearest = candidate
			nearestDistance = distance
		}
	}

	return nearest.Name
}
