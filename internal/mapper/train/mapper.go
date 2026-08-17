package train

import "github.com/Kgym-Hina/cs_demo_analyzer/internal/mapper/zone"

const Unknown = zone.Unknown

// Mapper provides coarse Train callouts, including the lower level used by
// the modern layout.
type Mapper struct{ zone.Mapper }

func NewMapper() Mapper {
	return Mapper{Mapper: zone.New3D([]zone.Region{
		{Name: "A Site", MinX: 350, MaxX: 1450, MinY: 450, MaxY: 1450, MinZ: -50, MaxZ: 600, CenterX: 900, CenterY: 950, CenterZ: 150},
		{Name: "B Site", MinX: -650, MaxX: 450, MinY: -1650, MaxY: -650, MinZ: -50, MaxZ: 600, CenterX: -100, CenterY: -1150, CenterZ: 150},
		{Name: "T Spawn", MinX: -2000, MaxX: -950, MinY: -1500, MaxY: -650, MinZ: -50, MaxZ: 500, CenterX: -1475, CenterY: -1075, CenterZ: 150},
		{Name: "CT Spawn", MinX: 1500, MaxX: 2550, MinY: 850, MaxY: 1750, MinZ: -50, MaxZ: 500, CenterX: 2025, CenterY: 1300, CenterZ: 150},

		{Name: "Ivy", MinX: -1200, MaxX: -350, MinY: 250, MaxY: 1200, MinZ: -50, MaxZ: 550, CenterX: -775, CenterY: 725, CenterZ: 150},
		{Name: "Popdog", MinX: -850, MaxX: -100, MinY: -500, MaxY: 500, MinZ: -50, MaxZ: 650, CenterX: -475, CenterY: 0, CenterZ: 180},
		{Name: "Brown Halls", MinX: -1550, MaxX: -750, MinY: -100, MaxY: 800, MinZ: -50, MaxZ: 550, CenterX: -1150, CenterY: 350, CenterZ: 150},
		{Name: "Inner", MinX: -350, MaxX: 750, MinY: -400, MaxY: 650, MinZ: -50, MaxZ: 600, CenterX: 200, CenterY: 125, CenterZ: 150},
		{Name: "Outer", MinX: 450, MaxX: 1650, MinY: -800, MaxY: 100, MinZ: -50, MaxZ: 650, CenterX: 1050, CenterY: -350, CenterZ: 150},
		{Name: "T Main", MinX: -1600, MaxX: -500, MinY: -1450, MaxY: -650, MinZ: -50, MaxZ: 550, CenterX: -1050, CenterY: -1050, CenterZ: 150},
		{Name: "B Main", MinX: -650, MaxX: 450, MinY: -1650, MaxY: -850, MinZ: -50, MaxZ: 550, CenterX: -100, CenterY: -1250, CenterZ: 150},
		{Name: "Connector", MinX: 650, MaxX: 1450, MinY: 150, MaxY: 1050, MinZ: -50, MaxZ: 650, CenterX: 1050, CenterY: 600, CenterZ: 150},
		{Name: "Z", MinX: 100, MaxX: 1000, MinY: 600, MaxY: 1500, MinZ: -50, MaxZ: 650, CenterX: 550, CenterY: 1050, CenterZ: 150},
		{Name: "Heaven", MinX: -250, MaxX: 850, MinY: 450, MaxY: 1250, MinZ: 500, MaxZ: 1400, CenterX: 300, CenterY: 850, CenterZ: 800},
		{Name: "Hell", MinX: -250, MaxX: 850, MinY: 450, MaxY: 1250, MinZ: -800, MaxZ: -50, CenterX: 300, CenterY: 850, CenterZ: -350},
		{Name: "Ladder", MinX: -900, MaxX: 50, MinY: 350, MaxY: 1100, MinZ: -1600, MaxZ: -50, CenterX: -425, CenterY: 725, CenterZ: -750},
		{Name: "Underpass", MinX: -1400, MaxX: 300, MinY: -1800, MaxY: -900, MinZ: -1800, MaxZ: -50, CenterX: -550, CenterY: -1350, CenterZ: -800},
	})}
}
