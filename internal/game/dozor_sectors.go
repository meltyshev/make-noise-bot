package game

import (
	"strings"
	"unicode"
)

// dozorSectors numbers main and bonus codes separately across all rows.
func dozorSectors(rows []string, parseCodes func(string) []SectorCode) []Sector {
	var main, bonus []Sector
	mainCount, bonusCount := 0, 0
	for _, row := range rows {
		idx := strings.LastIndex(row, ": ")
		if idx < 0 {
			continue
		}
		name := strings.TrimLeftFunc(row[:idx], unicode.IsSpace)
		name = strings.ReplaceAll(name, ":", ",")
		name = strings.ReplaceAll(name, "  ", " ")
		sector := Sector{Name: capitalize(name), Codes: parseCodes(row[idx+2:])}
		if strings.HasSuffix(name, "основные коды") {
			numberCodes(sector.Codes, mainCount)
			mainCount += len(sector.Codes)
			main = append(main, sector)
		} else {
			numberCodes(sector.Codes, bonusCount)
			bonusCount += len(sector.Codes)
			bonus = append(bonus, sector)
		}
	}
	return append(main, bonus...)
}

func numberCodes(codes []SectorCode, offset int) {
	for i := range codes {
		codes[i].Number = offset + i + 1
	}
}

func dozorCodes(row string) []SectorCode {
	var codes []SectorCode
	for raw := range strings.SplitSeq(row, ", ") {
		hazard := raw
		entered := strings.HasPrefix(raw, "<")
		if entered {
			if inner, ok := firstBetween(raw, ">", "<"); ok {
				hazard = inner
			}
		}
		codes = append(codes, SectorCode{Label: hazardLabel(hazard), Entered: entered})
	}
	return codes
}

func hazardLabel(hazard string) string {
	if hazard == "null" {
		return "N"
	}
	return hazard
}

func capitalize(s string) string {
	runes := []rune(strings.ToLower(s))
	if len(runes) > 0 {
		runes[0] = unicode.ToUpper(runes[0])
	}
	return string(runes)
}

func firstBetween(s, from, to string) (string, bool) {
	_, rest, ok := strings.Cut(s, from)
	if !ok {
		return "", false
	}
	value, _, ok := strings.Cut(rest, to)
	if !ok {
		return "", false
	}
	return value, true
}

// betweenRows returns the pieces strictly between delimiters; the head and
// the tail are dropped.
func betweenRows(block, delimiter string) []string {
	parts := strings.Split(block, delimiter)
	if len(parts) < 3 {
		return nil
	}
	return parts[1 : len(parts)-1]
}
