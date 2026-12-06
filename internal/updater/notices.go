package updater

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/meltyshev/make-noise-bot/internal/game"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

// announceNotices returns the items attributed to a player's answer for their
// direct reply. The same chat gets the remaining items through its subscription.
func (u *Updater) announceNotices(ctx context.Context, runID string, items []game.LevelNotice, origin int64, answered []string) string {
	if len(items) == 0 {
		return ""
	}
	g, ok := u.store.Game()
	if !ok || g.RunID != runID {
		return ""
	}
	var direct, other []game.LevelNotice
	if len(answered) > 0 {
		for _, item := range items {
			if slices.Contains(answered, item.Key) {
				direct = append(direct, item)
			} else {
				other = append(other, item)
			}
		}
	}
	for _, sub := range g.Subscriptions {
		batch := items
		if sub.ChatID == origin && len(direct) > 0 {
			batch = other
		}
		if msg := noticeBatch(batch, sub.EventsOnly); msg != "" {
			u.sendTo(ctx, runID, sub.ChatID, msg, nil)
		}
	}
	return noticeBatch(direct, false)
}

// noticeBatch summarizes four or more openings. Individual texts stay on the board.
func noticeBatch(items []game.LevelNotice, short bool) string {
	var bonuses, spoilers int
	for _, item := range items {
		switch item.Kind {
		case game.BonusNotice:
			bonuses++
		case game.SpoilerNotice:
			spoilers++
		}
	}
	const maxIndividual = 3
	var parts []string
	for _, item := range items {
		if (item.Kind == game.BonusNotice && bonuses > maxIndividual) || (item.Kind == game.SpoilerNotice && spoilers > maxIndividual) {
			continue
		}
		if short {
			parts = append(parts, item.Heading)
		} else {
			parts = append(parts, item.Full())
		}
	}
	if bonuses > maxIndividual {
		parts = append(parts, fmt.Sprintf(texts.BonusBatchFmt, bonuses))
	}
	if spoilers > maxIndividual {
		parts = append(parts, fmt.Sprintf(texts.SpoilerBatchFmt, spoilers))
	}
	return strings.Join(parts, "\n\n")
}
