package updater

import (
	"github.com/meltyshev/make-noise-bot/internal/game"
	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

func encounterChanges(previous store.Observation, s *game.EncounterSnapshot) (store.Observation, levelChanges) {
	// Waiting can interrupt a live level until the team regains access.
	if s.WaitingReason() != "" {
		return previous, levelChanges{}
	}
	next := previous
	next.LevelID = s.ID()
	next.LevelNumber = s.LevelNumber()
	next.LevelTask = s.TaskHash()
	next.Finished = s.Finished()
	idChanged := next.LevelID != previous.LevelID
	if idChanged {
		next.SeenUpdates = nil
	}

	var changes levelChanges
	changes.newLevel = next.LevelID != 0 && (idChanged || previous.LevelNumber == nil)
	changes.taskChanged = next.LevelID != 0 && next.LevelTask != previous.LevelTask
	if next.Finished && !previous.Finished {
		changes.ended = texts.EncounterFinished
	}
	seen := make(map[string]bool, len(next.SeenUpdates))
	for _, key := range next.SeenUpdates {
		seen[key] = true
	}
	for _, item := range s.Notices() {
		if seen[item.Key] {
			continue
		}
		seen[item.Key] = true
		next.SeenUpdates = append(next.SeenUpdates, item.Key)
		if item.Kind == game.MessageNotice && (changes.newLevel || changes.taskChanged) {
			// The full task card already includes the organizer's message.
			continue
		}
		if item.Kind == game.BonusNotice && idChanged {
			// Bonuses already open on arrival are available on the board.
			continue
		}
		changes.notices = append(changes.notices, item)
	}
	return next, changes
}
