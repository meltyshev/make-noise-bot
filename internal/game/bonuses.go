package game

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"html"

	"github.com/meltyshev/make-noise-bot/internal/texts"
)

// Bonus is an Encounter bonus or Dozor spoiler, with HTML details for the selected item.
type Bonus struct {
	ID             int
	Label, Details string
	Open           bool
}

type spoiler struct {
	Number int
	Open   bool
	Text   string
}

// spoilerList binds buttons to the task because Dozor can reuse a level number.
func spoilerList(s Snapshot, spoilers []spoiler, selected *int) (string, []Bonus) {
	number := s.LevelNumber()
	if number == nil || len(spoilers) == 0 {
		return "", nil
	}
	hash := sha256.Sum256(fmt.Appendf(nil, "%d\x00%s", *number, s.Question()))
	var items []Bonus
	for _, spoiler := range spoilers {
		label := fmt.Sprintf(texts.SpoilerLabelFmt, spoiler.Number)
		item := Bonus{ID: spoiler.Number, Label: label, Open: spoiler.Open}
		if selected != nil && *selected == spoiler.Number {
			if spoiler.Open {
				item.Details = spoiler.notice().Full()
			} else {
				item.Details = label + "\n\n" + html.EscapeString(texts.SpoilerClosed)
			}
		}
		items = append(items, item)
	}
	return base64.RawURLEncoding.EncodeToString(hash[:8]), items
}
