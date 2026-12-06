package bot

import (
	"testing"

	"github.com/meltyshev/make-noise-bot/internal/game"
	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

func TestParseCodeFormats(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		want   [][]string
		wantOK bool
	}{
		{
			name:   "single group",
			input:  "dr=др=--",
			want:   [][]string{{"dr", "др", "--"}},
			wantOK: true,
		},
		{
			name:   "moscow style",
			input:  "dr=др, rd=рд, d=д, r=р",
			want:   [][]string{{"dr", "др"}, {"rd", "рд"}, {"d", "д"}, {"r", "р"}},
			wantOK: true,
		},
		{
			name:   "group without synonyms",
			input:  "dr",
			want:   [][]string{{"dr"}},
			wantOK: true,
		},
		{
			name:   "input is lowercased and trimmed",
			input:  " DR = ДР ",
			want:   [][]string{{"dr", "др"}},
			wantOK: true,
		},
		{
			name:   "json alias groups",
			input:  `[["dr", "др"]]`,
			want:   [][]string{{"dr", "др"}},
			wantOK: true,
		},
		{name: "empty input", input: "  ", wantOK: false},
		{name: "empty variant", input: "dr=", wantOK: false},
		{name: "empty group", input: "dr,,rd", wantOK: false},
		{name: "digits in variant", input: "dr1=др", wantOK: false},
		{name: "word and number template with an alias", input: "слово123=др", wantOK: false},
		{name: "broken json", input: "[[", wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseCodeFormats(tt.input)
			if ok != tt.wantOK {
				t.Fatalf("parseCodeFormats(%q) ok = %v, want %v", tt.input, ok, tt.wantOK)
			}
			if ok && !formatsEqual(got, tt.want) {
				t.Errorf("parseCodeFormats(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestFormatsLabel(t *testing.T) {
	if got := formatsLabel(nil); got != texts.PresetManualOnly {
		t.Errorf("empty formats = %q, want %q", got, texts.PresetManualOnly)
	}
	if got := formatsLabel([][]string{{game.WordNumberFormat}}); got != texts.PresetWordNumber {
		t.Errorf("word and number preset = %q, want %q", got, texts.PresetWordNumber)
	}
	if got := formatsLabel([][]string{{""}}); got != texts.PresetDigitsOnly {
		t.Errorf("digits preset = %q", got)
	}
	if got := formatsLabel([][]string{{"dr", "др", "--"}}); got != texts.PresetDR {
		t.Errorf("dr preset = %q", got)
	}
	if got := formatsLabel([][]string{{"dr", "др"}, {"rd", "рд"}, {"d", "д"}, {"r", "р"}}); got != texts.PresetDRMoscow {
		t.Errorf("moscow preset = %q", got)
	}
	if got := formatsLabel([][]string{{"kr", "кр"}}); got != "kr=кр" {
		t.Errorf("custom = %q", got)
	}
	// Configs the friendly syntax cannot express fall back to JSON.
	if got := formatsLabel([][]string{{"a,b"}}); got != `[["a,b"]]` {
		t.Errorf("json fallback = %q", got)
	}
}

func TestFormatsRoundTrip(t *testing.T) {
	custom := [][]string{{"kr", "кр"}, {"x", "х"}, {game.WordNumberFormat}}
	parsed, ok := parseCodeFormats(formatsLabel(custom))
	if !ok || !formatsEqual(parsed, custom) {
		t.Errorf("custom round trip = %v, ok=%v", parsed, ok)
	}
}

func TestRenderFormatsMenu(t *testing.T) {
	d := testData()
	_, keyboard := renderFormatsMenu(d)
	want := []struct{ label, callback string }{
		{mark(true, "Только ручной ввод"), "gc:fmtoff"},
		{"Только цифры", "gc:fmtp:0"},
		{"Слово + число", "gc:fmtp:3"},
		{"DR", "gc:fmtp:1"},
		{"DR Москва", "gc:fmtp:2"},
		{"Ввести вручную", "gc:fmtm"},
		{texts.ButtonBack, "gc:menu"},
	}
	if len(keyboard) != len(want) {
		t.Fatalf("menu has %d rows, want %d", len(keyboard), len(want))
	}
	for i, row := range keyboard {
		if len(row) != 1 || row[0].Text != want[i].label || row[0].CallbackData != want[i].callback {
			t.Errorf("row %d = %+v, want %+v", i, row, want[i])
		}
	}
	d.GameConfig.Engine = store.DozorClassic
	_, classicKeyboard := renderFormatsMenu(d)
	findButton(t, classicKeyboard, mark(true, texts.PresetDR))
}
