package ancient

import "github.com/Kgym-Hina/cs_demo_analyzer/internal/mapper/zone"

const Unknown = zone.Unknown

// Mapper provides coarse Ancient callouts for grenade landing points and
// players whose demo does not expose a LastPlaceName.
type Mapper struct{ zone.Mapper }

func NewMapper() Mapper {
	return Mapper{Mapper: zone.New2D([]zone.Region{
		{Name: "A Site", MinX: -2950, MaxX: -1700, MinY: 600, MaxY: 1700, CenterX: -2325, CenterY: 1150},
		{Name: "B Site", MinX: 900, MaxX: 2300, MinY: -200, MaxY: 900, CenterX: 1600, CenterY: 350},
		{Name: "T Spawn", MinX: -900, MaxX: 200, MinY: -2500, MaxY: -1450, CenterX: -350, CenterY: -1950},
		{Name: "CT Spawn", MinX: -1300, MaxX: -450, MinY: 1250, MaxY: 2200, CenterX: -875, CenterY: 1725},

		{Name: "A Main", MinX: -2900, MaxX: -1700, MinY: -250, MaxY: 800, CenterX: -2300, CenterY: 275},
		{Name: "A Ramp", MinX: -2500, MaxX: -1450, MinY: -550, MaxY: 400, CenterX: -1975, CenterY: -75},
		{Name: "Temple", MinX: -3200, MaxX: -2150, MinY: 1250, MaxY: 2300, CenterX: -2675, CenterY: 1775},
		{Name: "Donut", MinX: -1900, MaxX: -800, MinY: 750, MaxY: 1700, CenterX: -1350, CenterY: 1225},
		{Name: "Mid", MinX: -1200, MaxX: 400, MinY: -350, MaxY: 1000, CenterX: -400, CenterY: 325},
		{Name: "Top Mid", MinX: -1000, MaxX: 250, MinY: 600, MaxY: 1500, CenterX: -375, CenterY: 1050},
		{Name: "Jungle", MinX: -1200, MaxX: -300, MinY: 1150, MaxY: 2050, CenterX: -750, CenterY: 1600},
		{Name: "Cave", MinX: -100, MaxX: 950, MinY: -200, MaxY: 900, CenterX: 425, CenterY: 350},
		{Name: "B Main", MinX: 500, MaxX: 1750, MinY: -850, MaxY: 150, CenterX: 1125, CenterY: -350},
		{Name: "B Ramp", MinX: 850, MaxX: 1900, MinY: 700, MaxY: 1550, CenterX: 1375, CenterY: 1125},
		{Name: "Ruins", MinX: 1300, MaxX: 2550, MinY: 1000, MaxY: 2100, CenterX: 1925, CenterY: 1550},
		{Name: "Alley", MinX: -500, MaxX: 800, MinY: -1600, MaxY: -650, CenterX: 150, CenterY: -1125},
		{Name: "House", MinX: -1800, MaxX: -650, MinY: -1500, MaxY: -650, CenterX: -1225, CenterY: -1075},
	})}
}
