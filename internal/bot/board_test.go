package bot

import (
	"strings"
	"testing"

	"github.com/meltyshev/make-noise-bot/internal/game"
)

func TestFormatSector(t *testing.T) {
	sector := game.Sector{
		Name: "Основные коды",
		Codes: []game.SectorCode{
			{Number: 1, Label: "1.2", Entered: true},
			{Number: 2, Label: "N"},
			{Number: 3, Label: "2"},
			{Number: 4, Label: "1.5", Entered: true},
			{Number: 5, Label: "3"},
		},
	}

	// 5 codes: columns are [1 2] and [4 5], the middle code 3 goes last.
	want := strings.Join([]string{
		"Основные коды:",
		" 1) 1.2 ok    4) 1.5 ok",
		" 2) N        5) 3    ",
		" 3) 2    ",
	}, "\n")

	if got := formatSector(sector); got != want {
		t.Errorf("formatSector:\n%q\nwant:\n%q", got, want)
	}
}

func TestFormatSectorEven(t *testing.T) {
	sector := game.Sector{
		Name: "Бонусные коды",
		Codes: []game.SectorCode{
			{Number: 1, Label: "1"},
			{Number: 2, Label: "2", Entered: true},
		},
	}
	want := strings.Join([]string{
		"Бонусные коды:",
		" 1) 1        2) 2  ok",
	}, "\n")
	if got := formatSector(sector); got != want {
		t.Errorf("formatSector:\n%q\nwant:\n%q", got, want)
	}
}

func TestNamedSectorLayout(t *testing.T) {
	sector := game.Sector{NamedCodes: true, Name: "S", Codes: []game.SectorCode{
		{Number: 1, Label: "1+", Entered: true}, {Number: 2, Label: "AB"},
	}}
	compact := formatSector(sector)
	if strings.Count(compact, "\n") != 1 || !strings.Contains(compact, "2) AB") {
		t.Errorf("compact board = %q", compact)
	}
	sector.Codes[1].Label = strings.Repeat("界", 40)
	rows := strings.Split(formatSector(sector), "\n")
	if len(rows) != 3 || !strings.HasSuffix(rows[2], "...") || !strings.Contains(rows[1], "ok") {
		t.Errorf("named board = %q", rows)
	}
	if got := boardLabel(strings.Repeat("ж", 20), 20); len([]rune(got)) != 20 || strings.HasSuffix(got, "...") {
		t.Errorf("exact fit = %q", got)
	}
}
