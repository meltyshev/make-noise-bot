// Package game talks to the Encounter and Dozor game engines.
package game

import "context"

// Answer carries the player's input and the level it targets. LevelID binds
// Encounter submissions to the observed level. PinnedLevel targets a Classic level.
type Answer struct {
	Code        string
	Bonus       bool
	Explicit    bool
	LevelID     int
	PinnedLevel *int
}

// AnswerResult includes the boards observed during submission, when supplied
// by the engine. OpenedBonuses identifies notices to include in the player's reply.
type AnswerResult struct {
	Before, After Snapshot
	OpenedBonuses []string
	Message       string
	StatusCode    int // 0 when the engine gave no recognizable status
	Accepted      bool
}

type SectorCode struct {
	Number  int
	Label   string
	Entered bool
}

type Sector struct {
	NamedCodes bool
	Name       string
	Codes      []SectorCode
}

// Snapshot is one loaded view of the engine state.
type Snapshot interface {
	LevelNumber() *int // nil when there is no level
	Progress() string  // "" when unavailable
	// Question carries the task with the engine's notes about it.
	Question() string
	Sectors() []Sector // nil when unavailable
	// Bonuses returns a compact level key and renders details only for the selected item.
	Bonuses(selected *int) (levelKey string, items []Bonus)
	Notices() []LevelNotice
	TimeOnLevel() (int, bool) // seconds, false when the engine hides it
}

// Engine reads the team's board and submits codes for a single game run.
type Engine interface {
	Link() string
	// Submit sends at most one answer and reports transport errors in the result.
	Submit(ctx context.Context, answer Answer) AnswerResult
	Load(ctx context.Context) (Snapshot, error)
}
