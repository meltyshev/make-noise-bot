package game

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/meltyshev/make-noise-bot/internal/store"
)

// WordNumberFormat is a standalone template. Literal prefix variants cannot
// contain digits, so it remains distinct from every ordinary prefix.
const WordNumberFormat = "слово123"

var wordNumberRe = regexp.MustCompile(`^\p{L}+\p{Nd}+$`)

// ParseAnswer applies chat input rules before the engine sees an attempt.
func ParseAnswer(message string, g store.Game, bruteForce bool) (Answer, bool) {
	answer := Answer{LevelID: g.LevelID, Explicit: markedCode(message)}
	switch {
	case strings.HasPrefix(message, "$"):
		if g.Engine != store.DozorClassic || g.PinnedLevel == nil {
			return Answer{}, false
		}
		answer.PinnedLevel = g.PinnedLevel
		answer.Code = strings.ToLower(message[1:])
	case strings.HasPrefix(message, "&"):
		answer.Bonus = true
		answer.Code = strings.TrimSpace(message[1:])
		if g.Engine != store.Encounter {
			answer.Code = strings.ToLower(answer.Code)
		}
	case answer.Explicit:
		if g.Engine == store.Encounter {
			answer.Code = strings.TrimSpace(message[1:])
		} else {
			answer.Code = strings.ToLower(message[1:])
		}
	case bruteForce:
		answer.Code = message
	default:
		var ok bool
		answer.Code, ok = matchCode(message, g.CodeFormats)
		return answer, ok
	}
	return answer, answer.Code != ""
}

// matchCode rewrites aliases to their first variant while keeping digits in place.
func matchCode(message string, formats [][]string) (string, bool) {
	if message == "" {
		return "", false
	}
	code := strings.ToLower(message)
	var nonDigits []rune
	for _, r := range code {
		if !unicode.IsDigit(r) {
			nonDigits = append(nonDigits, r)
		}
	}
	pattern := string(nonDigits)

	for _, format := range formats {
		if len(format) == 0 {
			continue
		}

		first := format[0]
		if len(format) == 1 && first == WordNumberFormat && wordNumberRe.MatchString(code) {
			return code, true
		}
		if first == pattern {
			return code, true
		}

		for _, variant := range format[1:] {
			if variant != pattern {
				continue
			}

			firstRunes := []rune(first)
			for i, search := range []rune(variant) {
				if i >= len(firstRunes) {
					break
				}
				code = replaceFirstRune(code, search, firstRunes[i])
			}
			return code, true
		}
	}

	return "", false
}

func markedCode(message string) bool {
	return len(message) > 1 && (message[0] == '!' || message[0] == '.')
}

func replaceFirstRune(s string, old, replacement rune) string {
	idx := strings.IndexRune(s, old)
	if idx < 0 {
		return s
	}
	return s[:idx] + string(replacement) + s[idx+len(string(old)):]
}
