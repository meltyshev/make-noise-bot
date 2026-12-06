package game

import (
	"fmt"

	"github.com/meltyshev/make-noise-bot/internal/texts"
)

type NoticeKind int

const (
	HintNotice NoticeKind = iota
	MessageNotice
	BonusNotice
	SpoilerNotice
)

// LevelNotice carries the heading for events-only chats and the revealed text.
// Encounter keys identify events on a level. Dozor numbers hints and spoilers.
type LevelNotice struct {
	Key, Heading, Text string
	Kind               NoticeKind
	Number             int
}

func (n LevelNotice) Full() string {
	if n.Text == "" {
		return n.Heading
	}
	return n.Heading + "\n\n" + n.Text
}

func hintNotice(number int, text string) LevelNotice {
	return LevelNotice{Kind: HintNotice, Number: number, Heading: fmt.Sprintf(texts.HintNoticeFmt, number), Text: text}
}

func (s spoiler) notice() LevelNotice {
	return LevelNotice{Kind: SpoilerNotice, Number: s.Number, Heading: fmt.Sprintf(texts.SpoilerOpenedFmt, s.Number), Text: s.Text}
}

func appendOpenSpoilers(hints []LevelNotice, spoilers []spoiler) []LevelNotice {
	for _, item := range spoilers {
		if item.Open {
			hints = append(hints, item.notice())
		}
	}
	return hints
}
