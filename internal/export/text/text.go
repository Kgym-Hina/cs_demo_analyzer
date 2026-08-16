package textexport

import (
	"fmt"
	"os"
	"strings"

	"github.com/Kgym-Hina/cs_demo_analyzer/internal/model"
)

func Write(path string, match model.Match) error {
	if err := os.WriteFile(path, []byte(Render(match)), 0o644); err != nil {
		return fmt.Errorf("write text %q: %w", path, err)
	}
	return nil
}

func Render(match model.Match) string {
	var output strings.Builder
	output.WriteString("CS2 DEMO ANALYSIS\n")
	fmt.Fprintf(&output, "Map: %s\n", displayMap(match.Map))
	fmt.Fprintf(&output, "Rounds: %d\n", len(match.Rounds))
	fmt.Fprintf(&output, "Window: %ds | Position sample: %ds\n\n", match.ConversionOptions.WindowSeconds, match.ConversionOptions.SampleIntervalSeconds)
	if len(match.Warnings) > 0 {
		output.WriteString("Warnings:\n")
		for _, warning := range match.Warnings {
			fmt.Fprintf(&output, "- %s\n", warning)
		}
		output.WriteString("\n")
	}

	for index, round := range match.Rounds {
		if index > 0 {
			output.WriteString("\n")
		}
		writeRound(&output, round)
	}

	return output.String()
}

func writeRound(output *strings.Builder, round model.Round) {
	fmt.Fprintf(output, "ROUND %d\n", round.Number)
	fmt.Fprintf(output, "Time limit: %s\n", clock(round.TimeLimitSeconds))

	if len(round.Teams) > 0 {
		output.WriteString("Teams:\n")
		for _, team := range round.Teams {
			name := team.Name
			if name == "" {
				name = "Unknown team"
			}
			fmt.Fprintf(output, "%s: %s | Score %d | $%d | Equipment $%d\n", team.Side, name, team.Score, team.Money, team.EquipmentValue)
		}
	}

	if len(round.Players) > 0 {
		output.WriteString("\nStart:\n")
		for _, player := range round.Players {
			parts := []string{fmt.Sprintf("$%d", player.Money)}
			if player.Weapon != "" {
				parts = append(parts, player.Weapon)
			}
			parts = append(parts, player.Equipment...)
			if len(parts) == 1 && len(player.Weapons) > 0 {
				parts = append(parts, strings.Join(player.Weapons, ", "))
			}
			fmt.Fprintf(output, "%s (%s): %s\n", player.Name, player.Side, strings.Join(parts, " | "))
		}
	}

	for _, window := range round.Windows {
		output.WriteString("\n")
		fmt.Fprintf(output, "[%s - %s]\n", window.Start, window.End)
		writeWindow(output, window)
	}

	fmt.Fprintf(output, "\nResult: %s", round.Result.Status)
	if round.Result.Reason != "" {
		fmt.Fprintf(output, " | %s", round.Result.Reason)
	}
	output.WriteString("\n")

	if len(round.Deaths) > 0 {
		output.WriteString("\nDeaths:\n")
		for _, death := range round.Deaths {
			killer := death.Killer
			if killer == "" {
				killer = "World"
			}
			fmt.Fprintf(output, "%s %s killed by %s", death.Time, death.Player, killer)
			if death.Area != "" {
				fmt.Fprintf(output, " @ %s", death.Area)
			}
			output.WriteString("\n")
		}
	}
}

func writeWindow(output *strings.Builder, window model.TimeWindow) {
	if len(window.Players) > 0 {
		output.WriteString("Positions:\n")
		for _, player := range window.Players {
			status := "alive"
			if !player.Alive {
				status = "dead"
			}
			fmt.Fprintf(output, "%s (%s): %s | %s\n", player.Name, player.Side, player.Area, status)
		}
	}

	writeEvents(output, "Movement", window.Timeline, "movement")
	writeEvents(output, "Combat", window.Timeline, "kill")
	writeEvents(output, "Damage", window.Timeline, "damage")
	writeEvents(output, "Utility", window.Timeline, "utility")
	writeEvents(output, "Bomb", window.Timeline, "bomb")
}

func writeEvents(output *strings.Builder, title string, events []model.TimelineEvent, eventType string) {
	lines := make([]string, 0)
	for _, event := range events {
		if event.Type != eventType {
			continue
		}
		lines = append(lines, formatEvent(event))
	}
	if len(lines) == 0 {
		return
	}
	output.WriteString(title + ":\n")
	for _, line := range lines {
		output.WriteString(line + "\n")
	}
}

func formatEvent(event model.TimelineEvent) string {
	switch event.Type {
	case "movement":
		return fmt.Sprintf("%s: %s: %s -> %s", event.Time, event.Player, event.From, event.To)
	case "kill":
		killer := event.Player
		if killer == "" {
			killer = "World"
		}
		line := fmt.Sprintf("%s %s killed %s", event.Time, killer, event.Target)
		if event.Area != "" {
			line += " @ " + event.Area
		}
		if event.Weapon != "" {
			line += " | " + event.Weapon
		}
		if event.Headshot {
			line += " | HS"
		}
		if event.Wallbang {
			line += " | wallbang"
		}
		return line
	case "damage":
		line := fmt.Sprintf("%s %s -> %s: %d damage", event.Time, event.Player, event.Target, event.Damage)
		if event.Area != "" {
			line += " @ " + event.Area
		}
		if event.Weapon != "" {
			line += " | " + event.Weapon
		}
		return line
	case "utility":
		line := fmt.Sprintf("%s %s %s", event.Time, event.Player, strings.ToLower(event.Utility))
		if event.Action != "" {
			line += " " + event.Action
		}
		if event.Area != "" {
			line += " @ " + event.Area
		}
		return line
	case "bomb":
		line := fmt.Sprintf("%s %s bomb %s", event.Time, event.Player, strings.ReplaceAll(event.Action, "_", " "))
		if event.Site != "" {
			line += " at " + event.Site + " site"
		}
		if event.Area != "" {
			line += " @ " + event.Area
		}
		return line
	default:
		return fmt.Sprintf("%s %s", event.Time, event.Details)
	}
}

func displayMap(name string) string {
	switch name {
	case "de_mirage":
		return "Mirage"
	case "de_nuke":
		return "Nuke"
	}
	if name == "" {
		return "Unknown"
	}
	return name
}

func clock(seconds int) string {
	if seconds < 0 {
		seconds = 0
	}
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}
