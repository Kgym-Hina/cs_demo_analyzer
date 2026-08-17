package mapper

import (
	"strings"

	"github.com/Kgym-Hina/cs_demo_analyzer/internal/mapper/ancient"
	"github.com/Kgym-Hina/cs_demo_analyzer/internal/mapper/inferno"
	"github.com/Kgym-Hina/cs_demo_analyzer/internal/mapper/mirage"
	"github.com/Kgym-Hina/cs_demo_analyzer/internal/mapper/nuke"
	"github.com/Kgym-Hina/cs_demo_analyzer/internal/mapper/train"
)

// AreaMapper converts world coordinates into a semantic map area.
type AreaMapper interface {
	Area(x, y, z float64) string
}

// Definition describes the parser behavior for one supported map.
type Definition struct {
	Name            string
	DisplayName     string
	AreaMapper      AreaMapper
	PreferPlaceName bool
}

// Lookup returns the map definition for a CS2 map name.
func Lookup(name string) (Definition, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "de_mirage":
		return Definition{Name: "de_mirage", DisplayName: "Mirage", AreaMapper: mirage.NewMapper()}, true
	case "de_nuke":
		return Definition{Name: "de_nuke", DisplayName: "Nuke", AreaMapper: nuke.NewMapper(), PreferPlaceName: true}, true
	case "de_inferno":
		return Definition{Name: "de_inferno", DisplayName: "Inferno", AreaMapper: inferno.NewMapper(), PreferPlaceName: true}, true
	case "de_ancient":
		return Definition{Name: "de_ancient", DisplayName: "Ancient", AreaMapper: ancient.NewMapper(), PreferPlaceName: true}, true
	case "de_train":
		return Definition{Name: "de_train", DisplayName: "Train", AreaMapper: train.NewMapper(), PreferPlaceName: true}, true
	default:
		return Definition{}, false
	}
}

func SupportedMaps() []string {
	return []string{"de_mirage", "de_nuke", "de_inferno", "de_ancient", "de_train"}
}

func DisplayName(name string) string {
	if definition, ok := Lookup(name); ok {
		return definition.DisplayName
	}
	if strings.TrimSpace(name) == "" {
		return "Unknown"
	}
	return name
}
