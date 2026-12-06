package store

import (
	"slices"

	"github.com/meltyshev/make-noise-bot/internal/texts"
)

// EngineName is the identifier used in state files and Telegram callbacks.
type EngineName string

const (
	Encounter           EngineName = "Encounter"
	DozorLite           EngineName = "DozorLite"
	DozorClassic        EngineName = "DozorClassic"
	DozorLitePrequel    EngineName = "DozorLitePrequel"
	DozorClassicPrequel EngineName = "DozorClassicPrequel"
)

// EngineNames is in game config menu order.
var EngineNames = []EngineName{Encounter, DozorLite, DozorClassic, DozorLitePrequel, DozorClassicPrequel}

func (e EngineName) Valid() bool {
	return slices.Contains(EngineNames, e)
}

func (e EngineName) Label() string {
	switch e {
	case Encounter:
		return texts.EngineEncounter
	case DozorLite:
		return texts.EngineLite
	case DozorClassic:
		return texts.EngineClassic
	case DozorLitePrequel:
		return texts.EngineLitePrequel
	case DozorClassicPrequel:
		return texts.EngineClassicPrequel
	default:
		return string(e)
	}
}

type EncounterConfig struct {
	Domain      string     `json:"domain"`
	GameID      string     `json:"game_id"`
	Login       string     `json:"login"`
	Password    string     `json:"password"`
	CodeFormats [][]string `json:"code_formats,omitempty"`
}

type DozorConfig struct {
	City        string     `json:"city"`
	Login       string     `json:"login"`
	Password    string     `json:"password"`
	PIN         string     `json:"pincode"`
	GameID      string     `json:"game_id"`
	League      string     `json:"league"`
	CodeFormats [][]string `json:"code_formats"`
}

// GameConfig holds each family's settings so switching engines preserves both.
type GameConfig struct {
	Engine        EngineName      `json:"engine"`
	Encounter     EncounterConfig `json:"encounter,omitzero"`
	Dozor         DozorConfig     `json:"dozor"`
	Subscriptions Subscriptions   `json:"subscriptions"`
}

func DefaultGameConfig() GameConfig {
	return GameConfig{
		Engine: Encounter,
		Dozor: DozorConfig{
			City:        "e-burg",
			Login:       "-",
			Password:    "-",
			PIN:         "-",
			GameID:      "-",
			League:      "-",
			CodeFormats: [][]string{{"dr", "др", "--"}},
		},
		Subscriptions: Subscriptions{},
	}
}

// Game is the currently running game. nil in Data means no active game.
type Game struct {
	Engine        EngineName    `json:"engine"`
	RunID         string        `json:"run_id,omitempty"`
	CodeFormats   [][]string    `json:"code_formats"`
	Subscriptions Subscriptions `json:"subscriptions"`
	Restricted    bool          `json:"restricted,omitempty"`

	Domain   string `json:"domain,omitempty"`
	City     string `json:"city"`
	GameID   string `json:"game_id,omitempty"`
	Login    string `json:"login,omitempty"`
	Password string `json:"password,omitempty"`
	PIN      string `json:"pincode,omitempty"`
	League   string `json:"league,omitempty"`
	Session  string `json:"session,omitempty"`

	PinnedLevel *int `json:"pinned_level,omitempty"`
	Observation
}

// Observation is the last board state saved by the updater for this run.
type Observation struct {
	LevelID        int      `json:"level_id,omitempty"`
	LevelNumber    *int     `json:"level_number,omitempty"`
	LevelTask      string   `json:"level_task,omitempty"`
	LevelTime      *int     `json:"level_time,omitempty"`
	SeenUpdates    []string `json:"seen_updates,omitempty"`
	HintNumber     *int     `json:"hint_number,omitempty"`
	SolvedSpoilers []int    `json:"solved_spoilers,omitempty"`
	Finished       bool     `json:"finished,omitempty"`
}

func (c GameConfig) Formats() [][]string {
	if c.Engine == Encounter {
		return c.Encounter.CodeFormats
	}
	return c.Dozor.CodeFormats
}

// SetCodeFormats updates the next game's settings and any running game in the same family.
func (d *Data) SetCodeFormats(formats [][]string) {
	encounter := d.GameConfig.Engine == Encounter
	if encounter {
		d.GameConfig.Encounter.CodeFormats = CloneFormats(formats)
	} else {
		d.GameConfig.Dozor.CodeFormats = CloneFormats(formats)
	}
	if d.Game != nil && (d.Game.Engine == Encounter) == encounter {
		d.Game.CodeFormats = CloneFormats(formats)
	}
}
