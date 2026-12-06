package updater

import (
	"context"
	"slices"

	"github.com/meltyshev/make-noise-bot/internal/game"
	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

type levelChanges struct {
	newLevel    bool
	taskChanged bool
	ended       string
	notices     []game.LevelNotice
}

func (u *Updater) observe(ctx context.Context, runID string, snap game.Snapshot, origin int64, answered []string) string {
	g, ok := u.store.Game()
	if !ok || g.RunID != runID {
		return ""
	}
	var next store.Observation
	var changes levelChanges
	if en, ok := snap.(*game.EncounterSnapshot); ok {
		next, changes = encounterChanges(g.Observation, en)
	} else {
		next, changes = dozorChanges(g.Observation, snap)
	}
	if sameObservation(g.Observation, next) {
		return ""
	}
	if err := u.store.UpdateRun(runID, func(current *store.Game) { current.Observation = next }); err != nil {
		u.report(err)
		return ""
	}
	switch {
	case changes.newLevel:
		u.announceLevel(ctx, g, snap.Question())
	case changes.ended != "":
		u.announce(ctx, runID, changes.ended, changes.ended, buttonRow(texts.ButtonStopGame, texts.CallbackStopGame+":"+runID))
	case changes.taskChanged:
		if question := snap.Question(); question != "" {
			u.announce(ctx, runID, question, texts.TaskChanged, nil)
		}
	}
	return u.announceNotices(ctx, runID, changes.notices, origin, answered)
}

func sameObservation(previous, current store.Observation) bool {
	return intPtrEqual(previous.LevelNumber, current.LevelNumber) &&
		previous.LevelTask == current.LevelTask &&
		intPtrEqual(previous.LevelTime, current.LevelTime) &&
		previous.LevelID == current.LevelID && previous.Finished == current.Finished &&
		intPtrEqual(previous.HintNumber, current.HintNumber) &&
		slices.Equal(previous.SolvedSpoilers, current.SolvedSpoilers) &&
		slices.Equal(previous.SeenUpdates, current.SeenUpdates)
}

func intPtrEqual(a, b *int) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
