package mapper

import "strings"

// NormalizePlaceName turns Source 2 place names into stable, readable labels.
// The game emits map-specific names such as BombsiteA and TSpawn; the aliases
// below keep those names consistent across maps and demo versions.
func NormalizePlaceName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}

	key := strings.ToLower(strings.NewReplacer("_", " ", "-", " ").Replace(name))
	key = strings.Join(strings.Fields(key), " ")
	compact := strings.ReplaceAll(key, " ", "")
	aliases := map[string]string{
		"bombsitea":               "A Site",
		"bombsiteb":               "B Site",
		"bombsite a":              "A Site",
		"bombsite b":              "B Site",
		"bomb site a":             "A Site",
		"bomb site b":             "B Site",
		"a site":                  "A Site",
		"b site":                  "B Site",
		"tspawn":                  "T Spawn",
		"t spawn":                 "T Spawn",
		"terrorist spawn":         "T Spawn",
		"ctspawn":                 "CT Spawn",
		"ct spawn":                "CT Spawn",
		"counter terrorist spawn": "CT Spawn",
		"counter-terrorist spawn": "CT Spawn",
		"mid":                     "Mid",
		"middle":                  "Mid",
		"topmid":                  "Top Mid",
		"top mid":                 "Top Mid",
		"amain":                   "A Main",
		"a main":                  "A Main",
		"bmain":                   "B Main",
		"b main":                  "B Main",
		"aramp":                   "A Ramp",
		"a ramp":                  "A Ramp",
		"bramp":                   "B Ramp",
		"b ramp":                  "B Ramp",
		"bottom ramp":             "Bottom Ramp",
		"hutroof":                 "Hut Roof",
		"lockerroom":              "Lockers",
		"roof":                    "T Roof",
		"secondmid":               "Second Mid",
		"second mid":              "Second Mid",
		"topofbanana":             "Top Banana",
		"top of banana":           "Top Banana",
		"topofmid":                "Top Mid",
		"top of mid":              "Top Mid",
		"lowermid":                "Lower Mid",
		"lower mid":               "Lower Mid",
		"tramp":                   "T Ramp",
		"t ramp":                  "T Ramp",
		"backalley":               "Back Alley",
		"back alley":              "Back Alley",
		"mainhall":                "Main Hall",
		"main hall":               "Main Hall",
		"sidehall":                "Side Hall",
		"side hall":               "Side Hall",
		"sideentrance":            "Side Entrance",
		"side entrance":           "Side Entrance",
		"tsidelower":              "T Side Lower",
		"t side lower":            "T Side Lower",
		"tsideupper":              "T Side Upper",
		"t side upper":            "T Side Upper",
		"quad":                    "Quad",
		"water":                   "Water",
		"apartments":              "Apartments",
		"apps":                    "Apartments",
		"bapps":                   "B Apartments",
		"b apartments":            "B Apartments",
		"brownhalls":              "Brown Halls",
		"brown halls":             "Brown Halls",
		"oldbomb":                 "Old Bomb",
		"old bomb":                "Old Bomb",
	}
	if value, ok := aliases[key]; ok {
		return value
	}
	if value, ok := aliases[compact]; ok {
		return value
	}

	return name
}
