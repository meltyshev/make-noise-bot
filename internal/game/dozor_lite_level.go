package game

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	xhtml "golang.org/x/net/html"

	"github.com/meltyshev/make-noise-bot/internal/htmltext"
)

var (
	liteLevelNumberRe = regexp.MustCompile(`<!--levelNumberBegin-->(\d+)<!--levelNumberEnd-->`)
	liteQuestionRe    = regexp.MustCompile(`(?s)<!--levelTextBegin-->(.*?)<!--levelTextEnd-->`)
	liteSectorsRe     = regexp.MustCompile(`<strong>Коды сложности</strong>(.*?)</div>`)
	liteProgressRe    = regexp.MustCompile(`\(Всего - (\d+) ?(, для прохождения достаточно любых (\d+) ?)?, принято - (\d+)\)`)
	liteTimeRe        = regexp.MustCompile(`<!--timeOnLevelBegin (\d+) timeOnLevelEnd-->`)
	liteHintsRe       = regexp.MustCompile(`(?s)<!--LevelClue(\d+)Text-->(.*?)<!--LevelClue\d+TextEnd-->`)

	// Spoilers follow the level text. Closed spoilers can appear with or
	// without the wrapper used for open spoilers.
	liteSpoilerAreaRe   = regexp.MustCompile(`(?s)<!--levelTextEnd-->(.*?)(?:<!--bonusCodeCount|<!--mainCodeCount|<!--difficultyCods|<div class='dcodes'|<p>Введите код)`)
	liteSpoilerBlockRe  = regexp.MustCompile(`<div class=['"]?spoiler['"]?[^>]*>`)
	liteSpoilerTitleRe  = regexp.MustCompile(`(?is)<div class=['"]?title['"]?[^>]*>\s*Спойлер\s*(?:№\s*)?(\d*)[^<]*</div>`)
	liteSpoilerClosedRe = regexp.MustCompile(`(?i)спойлер\s*№\s*(\d+)`)
)

type liteSnapshot struct {
	link string
	data string
}

func (s *liteSnapshot) LevelNumber() *int {
	match := liteLevelNumberRe.FindStringSubmatch(s.data)
	if match == nil {
		return nil
	}
	n, err := strconv.Atoi(match[1])
	if err != nil {
		return nil
	}
	return new(n)
}

func (s *liteSnapshot) Progress() string {
	var progress []string

	if match := liteProgressRe.FindStringSubmatch(s.data); match != nil {
		codesNeeded := match[1]
		if match[3] != "" {
			codesNeeded = match[3]
		}
		progress = append(progress, fmt.Sprintf("%s/%s", match[4], codesNeeded))
	}

	if match := liteTimeRe.FindStringSubmatch(s.data); match != nil {
		total, err := strconv.Atoi(match[1])
		if err == nil {
			progress = append(progress, fmt.Sprintf("%02d:%02d:%02d", total/3600, total/60%60, total%60))
		}
	}

	return strings.Join(progress, " ")
}

func (s *liteSnapshot) TimeOnLevel() (int, bool) {
	match := liteTimeRe.FindStringSubmatch(s.data)
	if match == nil {
		return 0, false
	}
	seconds, err := strconv.Atoi(match[1])
	if err != nil {
		return 0, false
	}
	return seconds, true
}

func (s *liteSnapshot) Question() string {
	match := liteQuestionRe.FindStringSubmatch(s.data)
	if match == nil {
		return ""
	}
	return htmltext.Convert(match[1], s.link)
}

func (s *liteSnapshot) Bonuses(selected *int) (string, []Bonus) {
	return spoilerList(s, s.spoilers(), selected)
}

func (s *liteSnapshot) Sectors() []Sector {
	blockMatch := liteSectorsRe.FindStringSubmatch(s.data)
	if blockMatch == nil {
		return nil
	}

	return dozorSectors(betweenRows(blockMatch[1], "<br>"), liteCodes)
}

func liteCodes(row string) []SectorCode {
	rest, nonstandard := strings.CutPrefix(row, "<br />")
	if !nonstandard {
		return dozorCodes(row)
	}

	var codes []SectorCode
	for raw := range strings.SplitSeq(rest, "<br />") {
		hazard, ok := firstBetween(raw, "(", ")")
		if !ok {
			hazard = raw
		}
		codes = append(codes, SectorCode{Label: hazardLabel(hazard), Entered: strings.HasPrefix(raw, "<")})
	}
	return codes
}

func (s *liteSnapshot) Notices() []LevelNotice {
	var hints []LevelNotice
	for _, match := range liteHintsRe.FindAllStringSubmatch(s.data, -1) {
		number, err := strconv.Atoi(match[1])
		if text := htmltext.Convert(match[2], s.link); err == nil && text != "" {
			hints = append(hints, hintNotice(number, text))
		}
	}
	return appendOpenSpoilers(hints, s.spoilers())
}

// spoilers reads both forms, using page order when an open block's title
// omits its number.
func (s *liteSnapshot) spoilers() []spoiler {
	area := liteSpoilerAreaRe.FindStringSubmatch(s.data)
	if area == nil {
		return nil
	}
	region := area[1]

	type entry struct {
		at     int
		number int
		open   bool
		text   string
	}
	var (
		entries []entry
		blocks  [][2]int
	)

	for _, marker := range liteSpoilerBlockRe.FindAllStringIndex(region, -1) {
		if insideAny(blocks, marker[0]) {
			continue
		}
		body, after := divBody(region, marker[1])
		blocks = append(blocks, [2]int{marker[0], after})

		number := 0
		if title := liteSpoilerTitleRe.FindStringSubmatchIndex(body); title != nil {
			if digits := body[title[2]:title[3]]; digits != "" {
				number, _ = strconv.Atoi(digits)
			}
			body = body[title[1]:]
		}
		item := entry{at: marker[0], number: number}
		if !liteSpoilerHasCodeInput(body) {
			item.open = true
			item.text = htmltext.Convert(body, s.link)
		}
		entries = append(entries, item)
	}

	for _, closed := range liteSpoilerClosedRe.FindAllStringSubmatchIndex(region, -1) {
		if insideAny(blocks, closed[0]) {
			continue
		}
		number, err := strconv.Atoi(region[closed[2]:closed[3]])
		if err != nil {
			continue
		}
		entries = append(entries, entry{at: closed[0], number: number})
	}

	slices.SortFunc(entries, func(a, b entry) int { return cmp.Compare(a.at, b.at) })

	spoilers := make([]spoiler, 0, len(entries))
	for i, item := range entries {
		if item.number == 0 {
			item.number = i + 1
		}
		spoilers = append(spoilers, spoiler{Number: item.number, Open: item.open, Text: item.text})
	}
	return spoilers
}

// liteSpoilerHasCodeInput finds the unlock field, which disappears once
// the spoiler opens.
func liteSpoilerHasCodeInput(body string) bool {
	z := xhtml.NewTokenizer(strings.NewReader(body))
	for {
		switch z.Next() {
		case xhtml.ErrorToken:
			return false
		case xhtml.StartTagToken, xhtml.SelfClosingTagToken:
			tok := z.Token()
			if tok.Data != "input" {
				continue
			}
			for _, attr := range tok.Attr {
				if attr.Key == "name" && attr.Val == "spoilerCode" {
					return true
				}
			}
		}
	}
}

// insideAny prevents a block's title or text from being counted again as
// a separate closed spoiler.
func insideAny(blocks [][2]int, at int) bool {
	for _, block := range blocks {
		if at >= block[0] && at < block[1] {
			return true
		}
	}
	return false
}

// divBody returns the content of a div whose opening tag ends at from, and
// the position right after its closing tag.
func divBody(region string, from int) (string, int) {
	depth := 1
	for at := from; at < len(region); {
		opening := strings.Index(region[at:], "<div")
		closing := strings.Index(region[at:], "</div>")
		if closing < 0 {
			break
		}

		if opening >= 0 && opening < closing {
			depth++
			at += opening + len("<div")
			continue
		}

		depth--
		if depth == 0 {
			return region[from : at+closing], at + closing + len("</div>")
		}
		at += closing + len("</div>")
	}
	return region[from:], len(region)
}
