package game

import (
	"net/http/httptest"

	"github.com/meltyshev/make-noise-bot/internal/store"
)

func testEnv(srv *httptest.Server) *Env {
	env := DefaultEnv()
	env.LiteBaseURL = srv.URL
	env.ClassicBaseURL = srv.URL
	return env
}

func classicGame() store.Game {
	return store.Game{
		Engine:   store.DozorClassic,
		City:     "e-burg",
		Login:    "team",
		Password: "secret",
		Session:  "sess-1",
	}
}

func liteGame() store.Game {
	return store.Game{Engine: store.DozorLite, City: "e-burg", PIN: "pin-1"}
}

func prequelGame(name store.EngineName) store.Game {
	return store.Game{
		Engine:  name,
		City:    "e-burg",
		Login:   "team",
		Session: "sess-1",
		GameID:  "42",
		League:  "1",
	}
}
