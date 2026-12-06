package game

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/meltyshev/make-noise-bot/internal/htmltext"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

type classicSnapshot struct {
	link  string
	level map[string]any // nil when there is no active level
}

func (s *classicSnapshot) LevelNumber() *int {
	if s.level == nil {
		return nil
	}
	n, _ := asInt(s.level["levelNumber"])
	return new(n)
}

func (s *classicSnapshot) Progress() string {
	if s.level == nil {
		return ""
	}

	codesNeeded := asString(s.level["neededCodes"])
	if n, ok := asInt(s.level["neededCodes"]); ok && n == 0 {
		codesNeeded = asString(s.level["totalCodes"])
	}

	progress := []string{fmt.Sprintf("%s/%s", asString(s.level["codesFounded"]), codesNeeded)}

	if truthy(s.level["bonusCodesTotal"]) {
		progress = append(progress, fmt.Sprintf(
			"%s/%s",
			asString(s.level["bonusCodesFounded"]),
			asString(s.level["bonusCodesTotal"]),
		))
	}

	progress = append(progress, asString(s.level["timeOnLevel"]))
	return strings.Join(progress, " ")
}

func (s *classicSnapshot) TimeOnLevel() (int, bool) {
	if s.level == nil {
		return 0, false
	}
	return parseClock(asString(s.level["timeOnLevel"]))
}

// parseClock reads "H:MM:SS" and "MM:SS" into seconds.
func parseClock(value string) (int, bool) {
	parts := strings.Split(strings.TrimSpace(value), ":")
	if len(parts) < 2 || len(parts) > 3 {
		return 0, false
	}

	total := 0
	for _, part := range parts {
		number, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || number < 0 {
			return 0, false
		}
		total = total*60 + number
	}
	return total, true
}

// Question appends the location comment, which the lite engine already keeps
// inside the level text.
func (s *classicSnapshot) Question() string {
	if s.level == nil {
		return ""
	}

	question := htmltext.Convert(asString(s.level["question"]), s.link)
	notes := htmltext.Convert(asString(s.level["locationComment"]), s.link)
	if notes == "" {
		return question
	}

	notes = "<b>" + texts.NotesHeader + "</b>\n" + notes
	if question == "" {
		return notes
	}
	return question + "\n\n" + notes
}

func (s *classicSnapshot) Bonuses(selected *int) (string, []Bonus) {
	return spoilerList(s, s.spoilers(), selected)
}

func (s *classicSnapshot) Sectors() []Sector {
	if s.level == nil {
		return nil
	}

	koline := asString(s.level["koline"])
	rows := strings.Split(koline, "<br>")
	if len(rows) < 2 {
		return nil
	}
	return dozorSectors(rows[:len(rows)-1], classicCodes)
}

func classicCodes(row string) []SectorCode {
	codes := dozorCodes(row)
	for i, code := range codes {
		hazard, _, _ := strings.Cut(code.Label, ":")
		codes[i].Label = hazardLabel(hazard)
	}
	return codes
}

func (s *classicSnapshot) Notices() []LevelNotice {
	var hints []LevelNotice
	for i := 1; i <= 2; i++ {
		hint := s.level[fmt.Sprintf("hint%d", i)]
		if truthy(hint) {
			hints = append(hints, hintNotice(i, htmltext.Convert(asString(hint), s.link)))
		}
	}
	return appendOpenSpoilers(hints, s.spoilers())
}

func (s *classicSnapshot) spoilers() []spoiler {
	if s.level == nil {
		return nil
	}
	spoilers, ok := s.level["spoilers"].([]any)
	if !ok {
		return nil
	}

	var out []spoiler
	for _, item := range spoilers {
		entry, ok := item.(map[string]any)
		if !ok {
			continue
		}
		number, ok := asInt(entry["spoilerNumber"])
		if !ok {
			continue
		}
		// A closed spoiler carries an empty text, so the answer is the same
		// shape whether the team has opened it or not.
		out = append(out, spoiler{
			Number: number,
			Open:   truthy(entry["spoilerSolved"]),
			Text:   htmltext.Convert(asString(entry["spoilerText"]), s.link),
		})
	}
	return out
}

// asInt accepts both numbers and numeric strings.
func asInt(v any) (int, bool) {
	switch value := v.(type) {
	case json.Number:
		n, err := value.Int64()
		if err != nil {
			f, ferr := value.Float64()
			if ferr != nil {
				return 0, false
			}
			return int(f), true
		}
		return int(n), true
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return 0, false
		}
		return n, true
	case float64:
		return int(value), true
	default:
		return 0, false
	}
}

func asString(v any) string {
	switch value := v.(type) {
	case string:
		// The engine escapes the level HTML for JavaScript before it encodes
		// the JSON, so quotes arrive still escaped and need unescaping twice.
		return strings.ReplaceAll(value, `\"`, `"`)
	case json.Number:
		return value.String()
	case nil:
		return ""
	default:
		return fmt.Sprint(value)
	}
}

// truthy treats null, false, 0, "" and empty containers as false.
func truthy(v any) bool {
	switch value := v.(type) {
	case nil:
		return false
	case bool:
		return value
	case string:
		return value != ""
	case json.Number:
		f, err := value.Float64()
		return err == nil && f != 0
	case float64:
		return value != 0
	case []any:
		return len(value) > 0
	case map[string]any:
		return len(value) > 0
	default:
		return true
	}
}
