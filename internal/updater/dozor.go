package updater

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"

	"github.com/meltyshev/make-noise-bot/internal/game"
	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

func dozorChanges(previous store.Observation, snap game.Snapshot) (store.Observation, levelChanges) {
	next := previous
	next.LevelNumber = snap.LevelNumber()
	next.LevelTask = levelTask(snap)
	next.LevelTime = timeOnLevel(snap)
	changes := levelChanges{newLevel: isNewLevel(previous, next)}
	if levelGone(previous, next) {
		changes.ended = texts.LevelGone
	}
	if changes.newLevel || next.LevelNumber == nil {
		next.HintNumber = nil
		next.SolvedSpoilers = nil
	}
	if next.LevelNumber == nil {
		return next, changes
	}
	changes.taskChanged = previous.LevelTask != "" && previous.LevelTask != next.LevelTask
	lastHint := next.HintNumber
	for _, item := range snap.Notices() {
		switch item.Kind {
		case game.HintNotice:
			if lastHint != nil && item.Number <= *lastHint {
				continue
			}
			if next.HintNumber == nil || item.Number > *next.HintNumber {
				next.HintNumber = new(item.Number)
			}
		case game.SpoilerNotice:
			if slices.Contains(next.SolvedSpoilers, item.Number) {
				continue
			}
			next.SolvedSpoilers = append(next.SolvedSpoilers, item.Number)
		}
		changes.notices = append(changes.notices, item)
	}
	return next, changes
}

// levelStartWindow is how long after a restart the timer still looks fresh.
const levelStartWindow = 120

// isNewLevel votes on three independent signals, because the engine renumbers
// levels when an organizer deletes one and rewrites the task when they fix a
// typo. Two signals have to agree, so neither alone can announce a level.
func isNewLevel(previous, current store.Observation) bool {
	if current.LevelNumber == nil {
		return false
	}

	signals := 0
	if !intPtrEqual(previous.LevelNumber, current.LevelNumber) {
		signals++
	}
	if previous.LevelTask != current.LevelTask {
		signals++
	}
	if timerRestarted(previous.LevelTime, current.LevelTime) {
		signals++
	}
	return signals >= 2
}

// levelGone reports the moment the engine stops serving a level. A failed
// request never gets here, so an empty answer is the engine's own word.
func levelGone(previous, current store.Observation) bool {
	return previous.LevelNumber != nil && current.LevelNumber == nil
}

// timerRestarted looks for a timer that fell back to the start of a level,
// which a countdown ticking down does not do.
func timerRestarted(previous, current *int) bool {
	if previous == nil || current == nil {
		return false
	}
	return *current < *previous && *current <= levelStartWindow
}

// levelTask fingerprints what the team has to solve: the texts and the code
// layout, but not the codes they entered, the timer or the hints, which all
// change while the level stays the same.
func levelTask(snap game.Snapshot) string {
	if snap.LevelNumber() == nil {
		return ""
	}

	var text strings.Builder
	text.WriteString(snap.Question())
	for _, sector := range snap.Sectors() {
		text.WriteString("\x00" + sector.Name)
		for _, code := range sector.Codes {
			fmt.Fprintf(&text, "|%d:%s", code.Number, code.Label)
		}
	}

	digest := sha256.Sum256([]byte(text.String()))
	return hex.EncodeToString(digest[:])[:16]
}

func timeOnLevel(snap game.Snapshot) *int {
	seconds, ok := snap.TimeOnLevel()
	if !ok {
		return nil
	}
	return &seconds
}
