package inferno

import "github.com/Kgym-Hina/cs_demo_analyzer/internal/mapper/zone"

const Unknown = zone.Unknown

// Mapper provides coarse Inferno callouts for grenade landing points and
// players whose demo does not expose a LastPlaceName.
type Mapper struct{ zone.Mapper }

func NewMapper() Mapper {
	return Mapper{Mapper: zone.New2D([]zone.Region{
		{Name: "A Site", MinX: 1150, MaxX: 2550, MinY: -250, MaxY: 650, CenterX: 1850, CenterY: 200},
		{Name: "B Site", MinX: -200, MaxX: 900, MinY: 2350, MaxY: 3300, CenterX: 350, CenterY: 2800},
		{Name: "T Spawn", MinX: -2050, MaxX: -1150, MinY: 150, MaxY: 1050, CenterX: -1650, CenterY: 600},
		{Name: "CT Spawn", MinX: 2050, MaxX: 2850, MinY: 1450, MaxY: 2400, CenterX: 2450, CenterY: 1950},

		{Name: "Banana", MinX: -750, MaxX: 300, MinY: 1900, MaxY: 3150, CenterX: -250, CenterY: 2500},
		{Name: "Top Banana", MinX: -1050, MaxX: -350, MinY: 1350, MaxY: 2250, CenterX: -700, CenterY: 1800},
		{Name: "Second Mid", MinX: -1250, MaxX: -300, MinY: 700, MaxY: 1550, CenterX: -775, CenterY: 1125},
		{Name: "Mid", MinX: -500, MaxX: 850, MinY: 900, MaxY: 1900, CenterX: 175, CenterY: 1400},
		{Name: "Arch", MinX: 700, MaxX: 1500, MinY: 900, MaxY: 1800, CenterX: 1100, CenterY: 1350},
		{Name: "Library", MinX: 750, MaxX: 1500, MinY: 1700, MaxY: 2550, CenterX: 1125, CenterY: 2125},
		{Name: "Long", MinX: 1050, MaxX: 2100, MinY: 700, MaxY: 1500, CenterX: 1575, CenterY: 1100},
		{Name: "Short", MinX: 800, MaxX: 1700, MinY: 350, MaxY: 1000, CenterX: 1250, CenterY: 675},
		{Name: "Apartments", MinX: -50, MaxX: 1050, MinY: 450, MaxY: 1100, CenterX: 500, CenterY: 775},
		{Name: "Pit", MinX: 1050, MaxX: 2050, MinY: -500, MaxY: 350, CenterX: 1550, CenterY: -75},
		{Name: "Graveyard", MinX: 400, MaxX: 1250, MinY: -250, MaxY: 500, CenterX: 825, CenterY: 125},
		{Name: "Church", MinX: -700, MaxX: 200, MinY: 2250, MaxY: 3300, CenterX: -250, CenterY: 2775},
		{Name: "Boiler", MinX: -500, MaxX: 300, MinY: 350, MaxY: 1050, CenterX: -100, CenterY: 700},
		{Name: "T Ramp", MinX: -1750, MaxX: -850, MinY: 850, MaxY: 1700, CenterX: -1300, CenterY: 1275},
	})}
}
