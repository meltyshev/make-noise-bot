package bot

import (
	"encoding/json"
	"slices"
	"strings"
	"unicode"

	"github.com/meltyshev/make-noise-bot/internal/game"
	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

type formatPreset struct {
	ID      string // Included in Telegram callbacks, independent of menu order.
	Label   string
	Formats [][]string
}

var formatPresets = []formatPreset{
	{"0", texts.PresetDigitsOnly, [][]string{{""}}},
	{"3", texts.PresetWordNumber, [][]string{{game.WordNumberFormat}}},
	{"1", texts.PresetDR, [][]string{{"dr", "др", "--"}}},
	{"2", texts.PresetDRMoscow, [][]string{{"dr", "др"}, {"rd", "рд"}, {"d", "д"}, {"r", "р"}}},
}

func formatsEqual(a, b [][]string) bool {
	return slices.EqualFunc(a, b, slices.Equal)
}

// formatsLabel shows a preset name, the manual syntax, or JSON as a last
// resort for configs the friendly syntax cannot express.
func formatsLabel(formats [][]string) string {
	if len(formats) == 0 {
		return texts.PresetManualOnly
	}
	for _, preset := range formatPresets {
		if formatsEqual(formats, preset.Formats) {
			return preset.Label
		}
	}

	var groups []string
	for _, group := range formats {
		for _, variant := range group {
			if variant == "" || strings.ContainsAny(variant, ",=") {
				raw, _ := json.Marshal(formats)
				return string(raw)
			}
		}
		groups = append(groups, strings.Join(group, "="))
	}
	return strings.Join(groups, ", ")
}

// parseCodeFormats accepts alias groups ("dr=др=--, rd=рд") or a JSON array.
func parseCodeFormats(input string) ([][]string, bool) {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil, false
	}

	if strings.HasPrefix(input, "[") {
		var formats [][]string
		if json.Unmarshal([]byte(input), &formats) != nil {
			return nil, false
		}
		if formats == nil {
			formats = [][]string{}
		}
		return formats, true
	}

	var formats [][]string
	for rawGroup := range strings.SplitSeq(input, ",") {
		if strings.EqualFold(strings.TrimSpace(rawGroup), game.WordNumberFormat) {
			formats = append(formats, []string{game.WordNumberFormat})
			continue
		}
		var group []string
		for rawVariant := range strings.SplitSeq(rawGroup, "=") {
			variant := strings.ToLower(strings.TrimSpace(rawVariant))
			if variant == "" || strings.ContainsFunc(variant, unicode.IsDigit) {
				return nil, false
			}
			group = append(group, variant)
		}
		formats = append(formats, group)
	}
	return formats, true
}

// applyFormats also updates a running game in the selected engine family.
func (a *App) applyFormats(formats [][]string) error {
	return a.store.Update(func(d *store.Data) {
		d.SetCodeFormats(formats)
	})
}
