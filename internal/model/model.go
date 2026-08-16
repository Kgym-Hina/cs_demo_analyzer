package model

// Match is the stable, LLM-friendly representation written to JSON.
type Match struct {
	FormatVersion     string            `json:"format_version"`
	Game              string            `json:"game"`
	Map               string            `json:"map"`
	SourceFile        string            `json:"source_file"`
	ConversionOptions ConversionOptions `json:"conversion_options"`
	Warnings          []string          `json:"warnings,omitempty"`
	Rounds            []Round           `json:"rounds"`
}

type ConversionOptions struct {
	WindowSeconds         int `json:"window_seconds"`
	SampleIntervalSeconds int `json:"sample_interval_seconds"`
}

type Round struct {
	Number           int              `json:"round"`
	TimeLimitSeconds int              `json:"time_limit_seconds"`
	Teams            []TeamSnapshot   `json:"teams"`
	Players          []PlayerSnapshot `json:"players"`
	Windows          []TimeWindow     `json:"windows"`
	Timeline         []TimelineEvent  `json:"timeline"`
	Deaths           []PlayerDeath    `json:"deaths"`
	Result           RoundResult      `json:"result"`
}

type TeamSnapshot struct {
	Side           string   `json:"side"`
	Name           string   `json:"name,omitempty"`
	Score          int      `json:"score"`
	Money          int      `json:"money"`
	EquipmentValue int      `json:"equipment_value"`
	Players        []string `json:"players"`
}

type PlayerSnapshot struct {
	Name      string   `json:"name"`
	Side      string   `json:"side"`
	Money     int      `json:"money"`
	Weapon    string   `json:"weapon,omitempty"`
	Weapons   []string `json:"weapons"`
	Armor     int      `json:"armor"`
	Helmet    bool     `json:"helmet"`
	Equipment []string `json:"equipment"`
}

type TimeWindow struct {
	Start    string          `json:"start"`
	End      string          `json:"end"`
	Players  []WindowPlayer  `json:"players"`
	Timeline []TimelineEvent `json:"timeline"`
}

type WindowPlayer struct {
	Name  string `json:"name"`
	Side  string `json:"side"`
	Area  string `json:"area"`
	Alive bool   `json:"alive"`
}

type TimelineEvent struct {
	Time           string  `json:"time"`
	ElapsedSeconds float64 `json:"elapsed_seconds"`
	Type           string  `json:"type"`
	Side           string  `json:"side,omitempty"`
	Player         string  `json:"player,omitempty"`
	Target         string  `json:"target,omitempty"`
	Area           string  `json:"area,omitempty"`
	From           string  `json:"from,omitempty"`
	To             string  `json:"to,omitempty"`
	Damage         int     `json:"damage,omitempty"`
	Weapon         string  `json:"weapon,omitempty"`
	Utility        string  `json:"utility,omitempty"`
	Action         string  `json:"action,omitempty"`
	Site           string  `json:"site,omitempty"`
	Headshot       bool    `json:"headshot,omitempty"`
	Wallbang       bool    `json:"wallbang,omitempty"`
	Details        string  `json:"details,omitempty"`
}

type PlayerDeath struct {
	Player         string  `json:"player"`
	Killer         string  `json:"killer,omitempty"`
	Time           string  `json:"time"`
	ElapsedSeconds float64 `json:"elapsed_seconds"`
	Area           string  `json:"area,omitempty"`
}

type RoundResult struct {
	Winner string `json:"winner"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}
