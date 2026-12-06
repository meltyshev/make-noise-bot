package game

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"html"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/meltyshev/make-noise-bot/internal/htmltext"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

type EncounterSnapshot struct {
	link          string
	Event         *int
	LevelSequence int
	Level         *encounterLevel
	EngineAction  struct {
		LevelID                  int
		LevelAction, BonusAction struct {
			Answer          string
			IsCorrectAnswer *bool
		}
	}
}

type encounterLevel struct {
	LevelID              int
	Number               int
	Name                 string
	Timeout              int
	TimeoutSecondsRemain *int
	StartTime            struct{ Timestamp int64 }
	RequiredSectorsCount int
	PassedSectorsCount   *int
	SectorsLeftToClose   *int
	IsPassed             bool
	Dismissed            bool
	HasAnswerBlockRule   bool
	BlockDuration        int
	BlockTargetID        int
	AttemptsNumber       int `json:"AttemtsNumber"`
	AttemptsPeriod       int `json:"AttemtsPeriod"`
	Tasks                []struct{ TaskText string }
	Messages             []encounterMessage
	Helps                []encounterHint
	Sectors              []encounterSector
	Bonuses              []encounterBonus
}

type encounterMessage struct {
	MessageID   int
	MessageText string
}

type encounterHint struct {
	HelpID        int
	Number        int
	RemainSeconds int
	HelpText      string
}

type encounterSector struct {
	SectorID   int
	Order      int
	Name       string
	IsAnswered bool
	Answer     json.RawMessage
}

type encounterBonus struct {
	BonusID        int
	Number         int
	Name           string
	Help           string
	Task           string
	IsAnswered     bool
	Expired        bool
	SecondsToStart int
	Answer         json.RawMessage
}

func (s *EncounterSnapshot) transition() bool {
	switch *s.Event {
	case 16, 18, 19, 20, 21, 22:
		return true
	}
	return false
}

// WaitingReason is set while a signed-in account is waiting for the game,
// the team roster or its application. These states have no playable level.
func (s *EncounterSnapshot) WaitingReason() string {
	switch *s.Event {
	case 5:
		return texts.EncounterNotStarted
	case 7, 8:
		return texts.EncounterNoApplication
	case 9:
		return texts.EncounterAdmissionPending
	case 10:
		return texts.EncounterNoTeam
	case 11:
		return texts.EncounterPlayerInactive
	case 12:
		return texts.EncounterNoLevels
	case 13:
		return texts.EncounterTeamLimitExceeded
	}
	return ""
}

func (s *EncounterSnapshot) Finished() bool { return *s.Event == 6 || *s.Event == 17 }

func (s *EncounterSnapshot) ID() int {
	if *s.Event != 0 || s.Level == nil {
		return 0
	}
	return s.Level.LevelID
}

func (s *EncounterSnapshot) LevelNumber() *int {
	if s.ID() == 0 {
		return nil
	}
	return &s.Level.Number
}

func (s *EncounterSnapshot) TimeOnLevel() (int, bool) {
	if s.ID() == 0 {
		return 0, false
	}
	l := s.Level
	if l.StartTime.Timestamp > 0 {
		return max(0, int(time.Now().Unix()-l.StartTime.Timestamp)), true
	}
	if l.Timeout > 0 && l.TimeoutSecondsRemain != nil {
		return max(0, l.Timeout-*l.TimeoutSecondsRemain), true
	}
	return 0, false
}

func (s *EncounterSnapshot) Progress() string {
	if s.ID() == 0 {
		if reason := s.WaitingReason(); reason != "" {
			return reason
		}
		return texts.EncounterFinished
	}
	l := s.Level
	taken := 0
	for _, sector := range l.Sectors {
		if sector.IsAnswered {
			taken++
		}
	}
	if l.PassedSectorsCount != nil {
		taken = *l.PassedSectorsCount
	}
	required := l.RequiredSectorsCount
	if required <= 0 {
		required = len(l.Sectors)
		if l.SectorsLeftToClose != nil {
			required = taken + *l.SectorsLeftToClose
		}
	}
	parts := []string{fmt.Sprintf("%d/%d", taken, max(1, required))}
	if len(l.Bonuses) > 0 {
		n := 0
		for _, b := range l.Bonuses {
			if b.IsAnswered {
				n++
			}
		}
		parts = append(parts, fmt.Sprintf("%d/%d", n, len(l.Bonuses)))
	}
	if sec, ok := s.TimeOnLevel(); ok {
		parts = append(parts, fmt.Sprintf("%02d:%02d:%02d", sec/3600, sec/60%60, sec%60))
	}
	return strings.Join(parts, " ")
}

func (s *EncounterSnapshot) Sectors() []Sector {
	if s.ID() == 0 {
		return nil
	}
	var codes []SectorCode
	for _, v := range s.Level.Sectors {
		codes = append(codes, SectorCode{Number: v.Order, Label: strings.Join(strings.Fields(v.Name), " "), Entered: v.IsAnswered})
	}
	if len(codes) == 0 {
		return nil
	}
	return []Sector{{NamedCodes: true, Name: texts.EncounterSectors, Codes: codes}}
}

func (s *EncounterSnapshot) Question() string {
	if s.ID() == 0 {
		return s.Progress()
	}
	l := s.Level
	title := fmt.Sprintf(texts.EncounterLevelFmt, l.Number)
	if name := strings.TrimSpace(l.Name); name != "" {
		title += ". " + html.EscapeString(name)
	}
	parts := []string{title}
	if l.HasAnswerBlockRule {
		scope := texts.EncounterLimitPlayer
		if l.BlockTargetID == 2 {
			scope = texts.EncounterLimitTeam
		}
		parts = append(parts, fmt.Sprintf(texts.EncounterAttemptLimitFmt, l.AttemptsNumber, l.AttemptsPeriod, scope))
	}
	for _, t := range l.Tasks {
		if task := htmltext.ConvertLines(t.TaskText, s.link); task != "" {
			parts = append(parts, task)
		}
	}
	for _, m := range l.Messages {
		if body := htmltext.Convert(m.MessageText, s.link); body != "" {
			parts = append(parts, body)
		}
	}
	return strings.Join(parts, "\n\n")
}

func (s *EncounterSnapshot) hints() []LevelNotice {
	if s.ID() == 0 {
		return nil
	}
	var items []LevelNotice
	for _, h := range s.Level.Helps {
		if h.RemainSeconds > 0 || h.HelpText == "" {
			continue
		}
		item := hintNotice(h.Number, htmltext.Convert(h.HelpText, s.link))
		item.Key = fmt.Sprintf("h%d", h.HelpID)
		items = append(items, item)
	}
	return items
}

// Notices returns published content with stable keys scoped to this level.
func (s *EncounterSnapshot) Notices() []LevelNotice {
	if s.ID() == 0 {
		return nil
	}
	items := s.hints()
	for _, m := range s.Level.Messages {
		items = append(items, LevelNotice{Kind: MessageNotice, Key: fmt.Sprintf("m%d", m.MessageID), Heading: texts.EncounterOrganizerMessage, Text: htmltext.Convert(m.MessageText, s.link)})
	}
	for _, b := range s.Level.Bonuses {
		if !b.IsAnswered {
			continue
		}
		label := bonusLabel(b.Number, b.Name)
		items = append(items, LevelNotice{Key: bonusKey(b.BonusID), Heading: fmt.Sprintf(texts.BonusOpenedFmt, html.EscapeString(label)), Text: htmltext.Convert(b.Help, s.link), Kind: BonusNotice})
	}
	return items
}

func bonusKey(id int) string { return "b" + strconv.Itoa(id) }
func bonusLabel(number int, name string) string {
	if name = strings.Join(strings.Fields(name), " "); name != "" {
		return fmt.Sprintf(texts.BonusNamedLabelFmt, name)
	}
	return fmt.Sprintf(texts.BonusLabelFmt, number)
}

func (s *EncounterSnapshot) TaskHash() string {
	if s.ID() == 0 {
		return ""
	}
	h := sha256.New()
	for _, t := range s.Level.Tasks {
		fmt.Fprintf(h, "%s\x00", t.TaskText)
	}
	fmt.Fprintf(h, "%d", s.Level.RequiredSectorsCount)
	return fmt.Sprintf("%x", h.Sum(nil)[:8])
}

func answerMatches(raw json.RawMessage, code string) bool {
	var answer string
	if len(raw) == 0 {
		return false
	}
	if raw[0] == '{' {
		var entry struct{ Answer string }
		if json.Unmarshal(raw, &entry) != nil {
			return false
		}
		answer = entry.Answer
	} else if json.Unmarshal(raw, &answer) != nil {
		return false
	}
	return strings.EqualFold(answer, code)
}

func (s *EncounterSnapshot) matches(code string, includeSectors bool) []string {
	var keys []string
	if s.ID() == 0 {
		return nil
	}
	if includeSectors {
		for _, v := range s.Level.Sectors {
			if v.IsAnswered && answerMatches(v.Answer, code) {
				keys = append(keys, fmt.Sprintf("s%d", v.SectorID))
			}
		}
	}
	for _, v := range s.Level.Bonuses {
		if v.IsAnswered && answerMatches(v.Answer, code) {
			keys = append(keys, bonusKey(v.BonusID))
		}
	}
	return keys
}

func (s *EncounterSnapshot) result(before *EncounterSnapshot, code, action string) AnswerResult {
	if reason := s.WaitingReason(); reason != "" {
		return AnswerResult{Message: reason}
	}
	a := s.EngineAction.LevelAction
	if action == "BonusAction" {
		a = s.EngineAction.BonusAction
	}
	if (a.Answer != "" && !strings.EqualFold(a.Answer, code)) || (s.EngineAction.LevelID != 0 && s.EngineAction.LevelID != before.ID()) {
		return AnswerResult{Message: texts.EncounterResultUnknown}
	}
	if *s.Event == 19 || *s.Event == 22 {
		return AnswerResult{Message: texts.EncounterTimeout, Accepted: a.IsCorrectAnswer != nil && *a.IsCorrectAnswer}
	}
	if a.IsCorrectAnswer == nil {
		if s.ID() != 0 && action == "LevelAction" && s.Level.HasAnswerBlockRule && s.Level.BlockDuration > 0 {
			return AnswerResult{Message: texts.EncounterTimeout}
		}
		switch *s.Event {
		case 6, 17:
			return AnswerResult{Message: texts.EncounterFinished}
		}
		if s.transition() {
			return AnswerResult{Message: texts.EncounterLevelChanged}
		}
		return AnswerResult{Message: texts.EncounterResultUnknown}
	}
	if !*a.IsCorrectAnswer {
		return AnswerResult{Message: texts.EncounterCodeRejected}
	}
	if s.ID() == before.ID() {
		old := before.matches(code, action == "LevelAction")
		matches := s.matches(code, action == "LevelAction")
		if len(matches) > 0 && !slices.ContainsFunc(matches, func(k string) bool { return !slices.Contains(old, k) }) {
			return AnswerResult{Message: texts.EncounterCodeAlreadyAccepted}
		}
	}
	return AnswerResult{Accepted: true, Message: texts.EncounterCodeAccepted}
}

func (s *EncounterSnapshot) Bonuses(selected *int) (string, []Bonus) {
	if s.ID() == 0 {
		return "", nil
	}
	var list []Bonus
	for _, v := range s.Level.Bonuses {
		label := bonusLabel(v.Number, v.Name)
		info := Bonus{ID: v.BonusID, Label: label, Open: v.IsAnswered}
		if selected == nil || *selected != v.BonusID {
			list = append(list, info)
			continue
		}
		title := html.EscapeString(label)
		var body string
		switch {
		case v.IsAnswered:
			title = fmt.Sprintf(texts.BonusOpenedFmt, title)
			body = htmltext.Convert(v.Help, s.link)
		case v.Expired:
			body = texts.BonusExpired
		case v.SecondsToStart > 0:
			body = texts.BonusUpcoming
		default:
			body = htmltext.ConvertLines(v.Task, s.link)
		}
		if body != "" {
			title += "\n\n" + body
		}
		info.Details = title
		list = append(list, info)
	}
	return strconv.Itoa(s.ID()), list
}
