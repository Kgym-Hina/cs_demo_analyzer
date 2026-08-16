package parser

import (
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Kgym-Hina/cs_demo_analyzer/internal/mapper/mirage"
	"github.com/Kgym-Hina/cs_demo_analyzer/internal/mapper/nuke"
	"github.com/Kgym-Hina/cs_demo_analyzer/internal/model"
	demoinfocs "github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs"
	"github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs/common"
	"github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs/events"
	msg "github.com/markus-wa/demoinfocs-golang/v5/pkg/demoinfocs/msg"
)

const (
	defaultRoundTimeSeconds = 115
)

const (
	eventMovement = "movement"
	eventKill     = "kill"
	eventDamage   = "damage"
	eventUtility  = "utility"
	eventBomb     = "bomb"
)

// Analyze parses one CS2 demo and returns the normalized match document.
func Analyze(path string) (model.Match, error) {
	return AnalyzeWithOptions(path, DefaultOptions())
}

// AnalyzeWithOptions parses one CS2 demo with caller-selected timeline options.
func AnalyzeWithOptions(path string, options Options) (model.Match, error) {
	if strings.TrimSpace(path) == "" {
		return model.Match{}, fmt.Errorf("demo path is empty")
	}
	if err := options.Validate(); err != nil {
		return model.Match{}, err
	}

	analyzer := newAnalyzer(path, options)
	parseErr := demoinfocs.ParseFile(path, func(p demoinfocs.Parser) error {
		analyzer.registerHandlers(p)
		return nil
	})
	if parseErr != nil && !errors.Is(parseErr, demoinfocs.ErrUnexpectedEndOfDemo) {
		return model.Match{}, parseErr
	}
	if errors.Is(parseErr, demoinfocs.ErrUnexpectedEndOfDemo) {
		analyzer.match.Warnings = append(analyzer.match.Warnings, "Demo ended unexpectedly; parsed rounds may be incomplete.")
	}

	if analyzer.active != nil {
		analyzer.finishRound(analyzer.lastParsedTime)
	}

	if analyzer.mapName == "" {
		return model.Match{}, fmt.Errorf("could not detect demo map")
	}
	if !isSupportedMap(analyzer.mapName) {
		return model.Match{}, fmt.Errorf("unsupported map %q: only de_mirage and de_nuke are supported", analyzer.mapName)
	}

	analyzer.match.Map = analyzer.mapName
	return analyzer.match, nil
}

type analyzer struct {
	mapper  areaMapper
	match   model.Match
	options Options

	mapName        string
	roundNumber    int
	active         *roundState
	lastParsedTime time.Duration
}

type roundState struct {
	round model.Round

	startTime  time.Duration
	lastSample time.Duration
	lastAreas  map[string]string
	windows    map[int]*windowState
}

type windowState struct {
	window   model.TimeWindow
	players  map[string]model.WindowPlayer
	timeline []model.TimelineEvent
}

type areaMapper interface {
	Area(x, y, z float64) string
}

type unknownMapper struct{}

func (unknownMapper) Area(x, y, z float64) string {
	return unknownArea
}

func newAnalyzer(path string, options Options) *analyzer {
	return &analyzer{
		mapper:  unknownMapper{},
		options: options,
		match: model.Match{
			FormatVersion: "1",
			Game:          "CS2",
			SourceFile:    filepath.Base(path),
			ConversionOptions: model.ConversionOptions{
				WindowSeconds:         options.WindowSeconds,
				SampleIntervalSeconds: options.SampleIntervalSeconds,
			},
			Rounds: make([]model.Round, 0),
		},
	}
}

func (a *analyzer) registerHandlers(p demoinfocs.Parser) {
	p.RegisterNetMessageHandler(func(info *msg.CSVCMsg_ServerInfo) {
		if info != nil && info.GetMapName() != "" {
			a.mapName = strings.ToLower(strings.TrimSpace(info.GetMapName()))
			a.mapper = mapperForMap(a.mapName)
		}
	})

	p.RegisterEventHandler(func(e events.RoundStart) {
		a.onRoundStart(p, e)
	})
	p.RegisterEventHandler(func(events.RoundFreezetimeEnd) {
		a.recordStartSnapshot(p)
	})
	p.RegisterEventHandler(func(events.FrameDone) {
		a.samplePlayers(p)
	})
	p.RegisterEventHandler(func(e events.RoundEnd) {
		a.onRoundEnd(p, e)
	})
	p.RegisterEventHandler(func(e events.ScoreUpdated) {
		a.onScoreUpdated(e)
	})
	p.RegisterEventHandler(func(events.RoundEndOfficial) {
		if a.active != nil {
			a.finishRound(p.CurrentTime())
		}
	})

	p.RegisterEventHandler(func(e events.Kill) {
		a.onKill(p, e)
	})
	p.RegisterEventHandler(func(e events.PlayerHurt) {
		a.onPlayerHurt(p, e)
	})

	p.RegisterEventHandler(func(e events.SmokeStart) {
		a.onGrenade(p, e.GrenadeEvent, "Smoke", "started")
	})
	p.RegisterEventHandler(func(e events.FlashExplode) {
		a.onGrenade(p, e.GrenadeEvent, "Flash", "exploded")
	})
	p.RegisterEventHandler(func(e events.HeExplode) {
		a.onGrenade(p, e.GrenadeEvent, "HE", "exploded")
	})
	p.RegisterEventHandler(func(e events.DecoyStart) {
		a.onGrenade(p, e.GrenadeEvent, "Decoy", "started")
	})
	p.RegisterEventHandler(func(e events.InfernoStart) {
		a.onInferno(p, e)
	})

	p.RegisterEventHandler(func(e events.BombPlantBegin) {
		a.onBomb(p, e.Player, e.Site, "plant_started")
	})
	p.RegisterEventHandler(func(e events.BombPlanted) {
		a.onBomb(p, e.Player, e.Site, "planted")
	})
	p.RegisterEventHandler(func(e events.BombDefused) {
		a.onBomb(p, e.Player, e.Site, "defused")
	})
	p.RegisterEventHandler(func(e events.BombExplode) {
		a.onBomb(p, e.Player, e.Site, "exploded")
	})
}

func (a *analyzer) onRoundStart(p demoinfocs.Parser, e events.RoundStart) {
	if p.GameState().IsWarmupPeriod() {
		return
	}

	if a.active != nil {
		a.finishRound(p.CurrentTime())
	}

	a.roundNumber++
	timeLimit := e.TimeLimit
	if timeLimit <= 0 {
		timeLimit = defaultRoundTimeSeconds
	}

	a.active = &roundState{
		round: model.Round{
			Number:           a.roundNumber,
			TimeLimitSeconds: timeLimit,
			Teams:            make([]model.TeamSnapshot, 0, 2),
			Players:          make([]model.PlayerSnapshot, 0, 10),
			Windows:          make([]model.TimeWindow, 0),
			Timeline:         make([]model.TimelineEvent, 0),
			Deaths:           make([]model.PlayerDeath, 0),
			Result:           model.RoundResult{Status: "Unknown"},
		},
		startTime:  p.CurrentTime(),
		lastSample: -a.options.sampleInterval(),
		lastAreas:  make(map[string]string),
		windows:    make(map[int]*windowState),
	}
	a.lastParsedTime = p.CurrentTime()
}

func (a *analyzer) onRoundEnd(p demoinfocs.Parser, e events.RoundEnd) {
	if a.active == nil {
		return
	}

	a.recordStartSnapshot(p)
	a.active.round.Result = model.RoundResult{
		Winner: sideName(e.Winner),
		Status: roundStatus(e.Winner),
		Reason: roundEndReason(e.Reason, e.Message),
	}
	a.finishRound(p.CurrentTime())
}

func (a *analyzer) onScoreUpdated(e events.ScoreUpdated) {
	if a.active == nil || e.TeamState == nil || e.NewScore <= e.OldScore {
		return
	}
	if a.active.round.Result.Status != "" && a.active.round.Result.Status != "Unknown" {
		return
	}

	a.active.round.Result = model.RoundResult{
		Winner: sideName(e.TeamState.Team()),
		Status: roundStatus(e.TeamState.Team()),
		Reason: "Score updated",
	}
}

func (a *analyzer) recordStartSnapshot(p demoinfocs.Parser) {
	if a.active == nil || len(a.active.round.Players) > 0 {
		return
	}

	players := playingPlayers(p)
	if len(players) == 0 {
		return
	}

	for _, player := range players {
		snapshot := playerSnapshot(player)
		if snapshot.Side == "" || snapshot.Name == "" {
			continue
		}
		a.active.round.Players = append(a.active.round.Players, snapshot)
	}
	sort.Slice(a.active.round.Players, func(i, j int) bool {
		if a.active.round.Players[i].Side != a.active.round.Players[j].Side {
			return a.active.round.Players[i].Side < a.active.round.Players[j].Side
		}
		return a.active.round.Players[i].Name < a.active.round.Players[j].Name
	})

	for _, team := range []common.Team{common.TeamTerrorists, common.TeamCounterTerrorists} {
		state := p.GameState().Team(team)
		members := p.GameState().Participants().TeamMembers(team)
		snapshot := model.TeamSnapshot{
			Side:    sideName(team),
			Players: make([]string, 0, len(members)),
		}
		if state != nil {
			snapshot.Name = state.ClanName()
			snapshot.Score = state.Score()
		}
		for _, member := range members {
			if member == nil || member.Name == "" {
				continue
			}
			snapshot.Players = append(snapshot.Players, member.Name)
			snapshot.Money += member.Money()
			snapshot.EquipmentValue += member.EquipmentValueFreezeTimeEnd()
			if member.EquipmentValueFreezeTimeEnd() == 0 {
				snapshot.EquipmentValue += member.EquipmentValueCurrent()
			}
		}
		sort.Strings(snapshot.Players)
		a.active.round.Teams = append(a.active.round.Teams, snapshot)
	}

	a.lastParsedTime = p.CurrentTime()
}

func (a *analyzer) samplePlayers(p demoinfocs.Parser) {
	if a.active == nil || p.GameState().IsWarmupPeriod() {
		return
	}

	now := p.CurrentTime()
	a.lastParsedTime = now
	if !p.GameState().IsFreezetimePeriod() {
		a.recordStartSnapshot(p)
	}
	if now-a.active.lastSample < a.options.sampleInterval() {
		return
	}
	a.active.lastSample = now

	elapsed := a.elapsedSeconds(now)
	window := a.ensureWindow(elapsed)
	for _, player := range playingPlayers(p) {
		if player == nil || player.Name == "" {
			continue
		}

		area := a.playerArea(player)
		window.players[player.Name] = model.WindowPlayer{
			Name:  player.Name,
			Side:  sideName(player.Team),
			Area:  area,
			Alive: player.IsAlive(),
		}

		previousArea := a.active.lastAreas[player.Name]
		if previousArea != "" && previousArea != area && area != unknownArea {
			a.appendEventAt(elapsed, model.TimelineEvent{
				Type:   eventMovement,
				Side:   sideName(player.Team),
				Player: player.Name,
				Area:   area,
				From:   previousArea,
				To:     area,
			})
		}
		a.active.lastAreas[player.Name] = area
	}
}

func (a *analyzer) onKill(p demoinfocs.Parser, e events.Kill) {
	if a.active == nil {
		return
	}

	elapsed := a.elapsedSeconds(p.CurrentTime())
	killer := playerName(e.Killer)
	victim := playerName(e.Victim)
	area := a.playerArea(e.Killer)
	if area == unknownArea {
		area = a.playerArea(e.Victim)
	}

	a.appendEventAt(elapsed, model.TimelineEvent{
		Type:     eventKill,
		Side:     sideName(playerTeam(e.Killer)),
		Player:   killer,
		Target:   victim,
		Area:     area,
		Weapon:   equipmentName(e.Weapon),
		Headshot: e.IsHeadshot,
		Wallbang: e.IsWallBang(),
	})

	if victim != "" {
		a.active.round.Deaths = append(a.active.round.Deaths, model.PlayerDeath{
			Player:         victim,
			Killer:         killer,
			Time:           formatRoundClock(a.active.round.TimeLimitSeconds, elapsed),
			ElapsedSeconds: elapsed,
			Area:           area,
		})
	}
}

func (a *analyzer) onPlayerHurt(p demoinfocs.Parser, e events.PlayerHurt) {
	if a.active == nil || e.Player == nil {
		return
	}

	damage := e.HealthDamageTaken
	if damage == 0 {
		damage = e.HealthDamage
	}
	area := a.playerArea(e.Attacker)
	if area == unknownArea {
		area = a.playerArea(e.Player)
	}

	a.appendEventAt(a.elapsedSeconds(p.CurrentTime()), model.TimelineEvent{
		Type:   eventDamage,
		Side:   sideName(playerTeam(e.Attacker)),
		Player: playerName(e.Attacker),
		Target: playerName(e.Player),
		Area:   area,
		Damage: damage,
		Weapon: equipmentName(e.Weapon),
	})
}

func (a *analyzer) onGrenade(p demoinfocs.Parser, grenade events.GrenadeEvent, utility, action string) {
	if a.active == nil {
		return
	}

	thrower := grenade.Thrower
	if thrower == nil && grenade.Grenade != nil {
		thrower = grenade.Grenade.Owner
	}

	a.appendEventAt(a.elapsedSeconds(p.CurrentTime()), model.TimelineEvent{
		Type:    eventUtility,
		Side:    sideName(playerTeam(thrower)),
		Player:  playerName(thrower),
		Area:    a.mapper.Area(grenade.Position.X, grenade.Position.Y, grenade.Position.Z),
		Utility: utility,
		Action:  action,
	})
}

func (a *analyzer) onInferno(p demoinfocs.Parser, event events.InfernoStart) {
	if a.active == nil || event.Inferno == nil || event.Inferno.Entity == nil {
		return
	}

	thrower := event.Inferno.Thrower()
	position := event.Inferno.Entity.Position()
	a.appendEventAt(a.elapsedSeconds(p.CurrentTime()), model.TimelineEvent{
		Type:    eventUtility,
		Side:    sideName(playerTeam(thrower)),
		Player:  playerName(thrower),
		Area:    a.mapper.Area(position.X, position.Y, position.Z),
		Utility: "Molotov/Incendiary",
		Action:  "started",
	})
}

func (a *analyzer) onBomb(p demoinfocs.Parser, player *common.Player, site events.Bombsite, action string) {
	if a.active == nil {
		return
	}

	siteName := string(site)
	if siteName == "\x00" {
		siteName = ""
	}
	area := a.playerArea(player)
	if site == events.BombsiteA {
		area = "A Site"
	} else if site == events.BombsiteB {
		area = "B Site"
	}
	a.appendEventAt(a.elapsedSeconds(p.CurrentTime()), model.TimelineEvent{
		Type:   eventBomb,
		Side:   sideName(playerTeam(player)),
		Player: playerName(player),
		Area:   area,
		Action: action,
		Site:   siteName,
	})
}

func (a *analyzer) appendEventAt(elapsed float64, event model.TimelineEvent) {
	if a.active == nil {
		return
	}
	if elapsed < 0 {
		elapsed = 0
	}
	event.ElapsedSeconds = elapsed
	event.Time = formatRoundClock(a.active.round.TimeLimitSeconds, elapsed)
	window := a.ensureWindow(elapsed)
	window.timeline = append(window.timeline, event)
}

func (a *analyzer) ensureWindow(elapsed float64) *windowState {
	if elapsed < 0 {
		elapsed = 0
	}
	limit := float64(a.active.round.TimeLimitSeconds)
	if elapsed > limit {
		elapsed = limit
	}
	index := int(math.Floor(elapsed / float64(a.options.WindowSeconds)))
	startElapsed := float64(index * a.options.WindowSeconds)
	endElapsed := math.Min(startElapsed+float64(a.options.WindowSeconds), limit)

	if existing, ok := a.active.windows[index]; ok {
		return existing
	}

	created := &windowState{
		window: model.TimeWindow{
			Start:    formatRoundClock(a.active.round.TimeLimitSeconds, startElapsed),
			End:      formatRoundClock(a.active.round.TimeLimitSeconds, endElapsed),
			Players:  make([]model.WindowPlayer, 0),
			Timeline: make([]model.TimelineEvent, 0),
		},
		players:  make(map[string]model.WindowPlayer),
		timeline: make([]model.TimelineEvent, 0),
	}
	a.active.windows[index] = created
	return created
}

func (a *analyzer) finishRound(endTime time.Duration) {
	if a.active == nil {
		return
	}
	if a.active.round.Result.Status == "" {
		a.active.round.Result.Status = "Unknown"
	}

	elapsed := a.elapsedSeconds(endTime)
	if elapsed < 0 {
		elapsed = 0
	}
	lastWindow := int(math.Floor(elapsed / float64(a.options.WindowSeconds)))
	if elapsed >= float64(a.active.round.TimeLimitSeconds) {
		lastWindow = int(math.Ceil(float64(a.active.round.TimeLimitSeconds)/float64(a.options.WindowSeconds))) - 1
	}
	if lastWindow < 0 {
		lastWindow = 0
	}
	for index := 0; index <= lastWindow; index++ {
		a.ensureWindow(float64(index * a.options.WindowSeconds))
	}

	windowIndexes := make([]int, 0, len(a.active.windows))
	for index := range a.active.windows {
		windowIndexes = append(windowIndexes, index)
	}
	sort.Ints(windowIndexes)

	a.active.round.Windows = make([]model.TimeWindow, 0, len(windowIndexes))
	a.active.round.Timeline = make([]model.TimelineEvent, 0)
	for _, index := range windowIndexes {
		state := a.active.windows[index]
		state.window.Players = sortedWindowPlayers(state.players)
		sort.SliceStable(state.timeline, func(i, j int) bool {
			return state.timeline[i].ElapsedSeconds < state.timeline[j].ElapsedSeconds
		})
		state.window.Timeline = append([]model.TimelineEvent(nil), state.timeline...)
		a.active.round.Windows = append(a.active.round.Windows, state.window)
		a.active.round.Timeline = append(a.active.round.Timeline, state.timeline...)
	}

	sort.SliceStable(a.active.round.Timeline, func(i, j int) bool {
		return a.active.round.Timeline[i].ElapsedSeconds < a.active.round.Timeline[j].ElapsedSeconds
	})
	sort.SliceStable(a.active.round.Deaths, func(i, j int) bool {
		return a.active.round.Deaths[i].ElapsedSeconds < a.active.round.Deaths[j].ElapsedSeconds
	})

	a.match.Rounds = append(a.match.Rounds, a.active.round)
	a.active = nil
}

func (a *analyzer) elapsedSeconds(now time.Duration) float64 {
	if a.active == nil {
		return 0
	}
	a.lastParsedTime = now
	return math.Max(0, float64(now-a.active.startTime)/float64(time.Second))
}

func (a *analyzer) playerArea(player *common.Player) string {
	if player == nil {
		return unknownArea
	}
	if isNuke(a.mapName) {
		if area := normalizePlaceName(player.LastPlaceName()); area != "" {
			return area
		}
	}
	if a.mapper == nil {
		return unknownArea
	}
	position := player.Position()
	return a.mapper.Area(position.X, position.Y, position.Z)
}

func playingPlayers(p demoinfocs.Parser) []*common.Player {
	players := p.GameState().Participants().Playing()
	sort.SliceStable(players, func(i, j int) bool {
		if players[i] == nil {
			return false
		}
		if players[j] == nil {
			return true
		}
		return players[i].Name < players[j].Name
	})
	return players
}

func sortedWindowPlayers(players map[string]model.WindowPlayer) []model.WindowPlayer {
	result := make([]model.WindowPlayer, 0, len(players))
	for _, player := range players {
		result = append(result, player)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Side != result[j].Side {
			return result[i].Side < result[j].Side
		}
		return result[i].Name < result[j].Name
	})
	return result
}

func playerSnapshot(player *common.Player) model.PlayerSnapshot {
	snapshot := model.PlayerSnapshot{
		Name:      player.Name,
		Side:      sideName(player.Team),
		Money:     player.Money(),
		Armor:     player.Armor(),
		Helmet:    player.HasHelmet(),
		Weapons:   make([]string, 0),
		Equipment: make([]string, 0),
	}

	type namedWeapon struct {
		name     string
		priority int
	}
	guns := make([]namedWeapon, 0)
	for _, item := range player.Weapons() {
		if item == nil || item.Type == common.EqUnknown {
			continue
		}
		name := equipmentName(item)
		if name == "" {
			continue
		}
		switch item.Type.Class() {
		case common.EqClassPistols:
			guns = append(guns, namedWeapon{name: name, priority: 1})
		case common.EqClassSMG, common.EqClassHeavy:
			guns = append(guns, namedWeapon{name: name, priority: 2})
		case common.EqClassRifle:
			guns = append(guns, namedWeapon{name: name, priority: 3})
		case common.EqClassGrenade:
			snapshot.Equipment = append(snapshot.Equipment, name)
		case common.EqClassEquipment:
			if item.Type != common.EqKnife && item.Type != common.EqKevlar && item.Type != common.EqHelmet {
				snapshot.Equipment = append(snapshot.Equipment, name)
			}
		}
	}
	if snapshot.Armor > 0 {
		snapshot.Equipment = append([]string{"Armor"}, snapshot.Equipment...)
	}
	if snapshot.Helmet {
		snapshot.Equipment = append(snapshot.Equipment, "Helmet")
	}

	sort.Slice(guns, func(i, j int) bool {
		if guns[i].priority != guns[j].priority {
			return guns[i].priority > guns[j].priority
		}
		return guns[i].name < guns[j].name
	})
	for _, gun := range guns {
		snapshot.Weapons = append(snapshot.Weapons, gun.name)
	}
	if len(snapshot.Weapons) > 0 {
		snapshot.Weapon = snapshot.Weapons[0]
	} else if active := player.ActiveWeapon(); active != nil {
		snapshot.Weapon = equipmentName(active)
	}

	sort.Strings(snapshot.Equipment)
	return snapshot
}

func playerName(player *common.Player) string {
	if player == nil {
		return ""
	}
	return player.Name
}

func playerTeam(player *common.Player) common.Team {
	if player == nil {
		return common.TeamUnassigned
	}
	return player.Team
}

func sideName(team common.Team) string {
	switch team {
	case common.TeamTerrorists:
		return "T"
	case common.TeamCounterTerrorists:
		return "CT"
	default:
		return ""
	}
}

func equipmentName(item *common.Equipment) string {
	if item == nil || item.Type == common.EqUnknown {
		return ""
	}
	return item.Type.String()
}

func roundStatus(team common.Team) string {
	switch team {
	case common.TeamTerrorists:
		return "T Win"
	case common.TeamCounterTerrorists:
		return "CT Win"
	default:
		return "Draw"
	}
}

func roundEndReason(reason events.RoundEndReason, message string) string {
	known := map[events.RoundEndReason]string{
		events.RoundEndReasonTargetBombed:        "Target bombed",
		events.RoundEndReasonBombDefused:         "Bomb defused",
		events.RoundEndReasonCTWin:               "CT elimination/objective",
		events.RoundEndReasonTerroristsWin:       "T elimination/objective",
		events.RoundEndReasonDraw:                "Draw",
		events.RoundEndReasonTerroristsSurrender: "T surrender",
		events.RoundEndReasonCTSurrender:         "CT surrender",
	}
	if value, ok := known[reason]; ok {
		return value
	}
	return strings.TrimSpace(message)
}

func formatRoundClock(timeLimit int, elapsed float64) string {
	remaining := float64(timeLimit) - elapsed
	if remaining < 0 {
		remaining = 0
	}
	seconds := int(math.Ceil(remaining - 1e-9))
	if seconds < 0 {
		seconds = 0
	}
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

const unknownArea = "Unknown"

func mapperForMap(name string) areaMapper {
	switch {
	case isMirage(name):
		return mirage.NewMapper()
	case isNuke(name):
		return nuke.NewMapper()
	default:
		return unknownMapper{}
	}
}

func isSupportedMap(name string) bool {
	return isMirage(name) || isNuke(name)
}

func isMirage(name string) bool {
	return strings.EqualFold(strings.TrimSpace(name), "de_mirage")
}

func isNuke(name string) bool {
	return strings.EqualFold(strings.TrimSpace(name), "de_nuke")
}

func normalizePlaceName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}

	key := strings.ToLower(strings.NewReplacer("_", " ", "-", " ").Replace(name))
	key = strings.Join(strings.Fields(key), " ")
	switch key {
	case "bombsitea", "bombsite a", "bomb site a", "a site":
		return "A Site"
	case "bombsiteb", "bombsite b", "bomb site b", "b site":
		return "B Site"
	case "tspawn", "t spawn", "terrorist spawn":
		return "T Spawn"
	case "ctspawn", "ct spawn", "counter terrorist spawn", "counter-terrorist spawn":
		return "CT Spawn"
	case "hutroof":
		return "Hut Roof"
	case "lockerroom":
		return "Lockers"
	case "roof":
		return "T Roof"
	case "a ramp":
		return "Ramp"
	case "b ramp", "bottom ramp":
		return "Bottom Ramp"
	case "mid", "middle":
		return "Mid"
	}

	return name
}
