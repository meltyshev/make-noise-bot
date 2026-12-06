package game

import (
	"testing"

	"github.com/meltyshev/make-noise-bot/internal/store"
)

var defaultFormats = [][]string{{"dr", "др", "--"}}

func TestParseAnswer(t *testing.T) {
	wordNumber := [][]string{{WordNumberFormat}}
	tests := []struct {
		name    string
		message string
		formats [][]string
		want    string
		wantOK  bool
	}{
		{name: "canonical form passes through", message: "dr123", formats: defaultFormats, want: "dr123", wantOK: true},
		{name: "cyrillic variant is rewritten", message: "др123", formats: defaultFormats, want: "dr123", wantOK: true},
		{name: "dashes variant is rewritten", message: "--123", formats: defaultFormats, want: "dr123", wantOK: true},
		{name: "uppercase is lowered first", message: "ДР123", formats: defaultFormats, want: "dr123", wantOK: true},
		{name: "digits between letters keep positions", message: "д1р2", formats: defaultFormats, want: "d1r2", wantOK: true},
		{name: "exclamation mark forces the code", message: "!whatever", formats: defaultFormats, want: "whatever", wantOK: true},
		{name: "dot forces the code", message: ".код", formats: defaultFormats, want: "код", wantOK: true},
		{name: "mark strips only one char", message: "!!x", formats: defaultFormats, want: "!x", wantOK: true},
		{name: "plain chatter is not a code", message: "привет", formats: defaultFormats, want: "", wantOK: false},
		{name: "wrong letters are not a code", message: "xy123", formats: defaultFormats, want: "", wantOK: false},
		{name: "digits only match empty pattern format", message: "123", formats: [][]string{{""}}, want: "123", wantOK: true},
		{name: "digits only with default formats are not a code", message: "123", formats: defaultFormats, want: "", wantOK: false},
		{name: "empty formats accept nothing", message: "dr123", formats: nil, want: "", wantOK: false},
		{name: "word with trailing digits", message: "Солнце123", formats: wordNumber, want: "солнце123", wantOK: true},
		{name: "latin word with a single digit", message: "Sun0", formats: wordNumber, want: "sun0", wantOK: true},
		{name: "word without digits", message: "солнце", formats: wordNumber},
		{name: "digits without a word", message: "123", formats: wordNumber},
		{name: "space between word and digits", message: "солнце 123", formats: wordNumber},
		{name: "digits within word", message: "с1н2", formats: wordNumber},
		{name: "punctuation in word", message: "а-б12", formats: wordNumber},
		{name: "a lone mark is not a code", message: "!", formats: defaultFormats, want: "", wantOK: false},
		{name: "second format wins", message: "кр7", formats: [][]string{{"dr", "др"}, {"kr", "кр"}}, want: "kr7", wantOK: true},
		{name: "variant longer than canonical is trimmed by zip", message: "дрр5", formats: [][]string{{"dr", "дрр"}}, want: "drр5", wantOK: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			answer, ok := ParseAnswer(tt.message, store.Game{Engine: store.DozorClassic, CodeFormats: tt.formats}, false)
			got := answer.Code
			if ok != tt.wantOK || got != tt.want {
				t.Fatalf("ParseAnswer(%q) = (%q, %v), want (%q, %v)", tt.message, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestMarkedCode(t *testing.T) {
	for _, message := range []string{"!dr12", ".dr12", "!x", ".код"} {
		if !markedCode(message) {
			t.Errorf("markedCode(%q) = false, want true", message)
		}
	}
	for _, message := range []string{"dr12", "код", "", "!", ".", "1.2"} {
		if markedCode(message) {
			t.Errorf("markedCode(%q) = true, want false", message)
		}
	}
}
