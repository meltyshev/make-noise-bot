package game

import (
	"context"
	"crypto/rand"
	"fmt"

	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

// Start prepares a run for persistence and returns a waiting message when the team has no level yet.
func Start(ctx context.Context, cfg store.GameConfig, env *Env) (*store.Game, string, error) {
	g := &store.Game{
		Engine:        cfg.Engine,
		RunID:         rand.Text(),
		CodeFormats:   store.CloneFormats(cfg.Formats()),
		Subscriptions: cfg.Subscriptions.Clone(),
	}
	var waiting string
	var err error
	switch cfg.Engine {
	case store.Encounter:
		waiting, err = startEncounter(ctx, g, cfg.Encounter, env)
	case store.DozorLite:
		g.City, g.PIN = cfg.Dozor.City, cfg.Dozor.PIN
		// Lite needs no login. A failed board read only omits the waiting notice.
		if snap, loadErr := newLite(*g, env).Load(ctx); loadErr == nil && snap.LevelNumber() == nil {
			waiting = texts.WaitingForLevel
		}
	case store.DozorClassic, store.DozorLitePrequel, store.DozorClassicPrequel:
		g.City, g.Login, g.Password = cfg.Dozor.City, cfg.Dozor.Login, cfg.Dozor.Password
		if cfg.Engine != store.DozorClassic {
			g.GameID, g.League = cfg.Dozor.GameID, cfg.Dozor.League
		}
		g.Session, err = obtainClassicSession(ctx, env, g.City, g.Login, g.Password)
	default:
		err = fmt.Errorf("unknown engine %q", cfg.Engine)
	}
	if err != nil {
		return nil, "", err
	}
	return g, waiting, nil
}

// New returns nil for unknown engine names.
func New(g store.Game, env *Env) Engine {
	switch g.Engine {
	case store.Encounter:
		return env.encounterClient(g)
	case store.DozorLite:
		return newLite(g, env)
	case store.DozorClassic:
		return newClassic(g, env)
	case store.DozorLitePrequel, store.DozorClassicPrequel:
		return newPrequel(g, env)
	default:
		return nil
	}
}
