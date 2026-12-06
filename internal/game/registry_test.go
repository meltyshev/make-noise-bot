package game

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

func TestStartUnknownEngine(t *testing.T) {
	cfg := store.DefaultGameConfig()
	cfg.Engine = "Nonsense"
	if _, _, err := Start(t.Context(), cfg, DefaultEnv()); err == nil {
		t.Fatal("Start should reject unknown engines")
	}
	if engine := New(store.Game{Engine: "Nonsense"}, DefaultEnv()); engine != nil {
		t.Fatal("New should return nil for unknown engines")
	}
}

func TestStartDozorLite(t *testing.T) {
	// Bonus levels can have their own number even when the main board is empty.
	const bonusOnly = "<!--BonusLevels--><!--levelNumberBegin-->4<!--levelNumberEnd-->"
	for _, tt := range []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{name: "no current level", status: http.StatusOK, body: bonusOnly, want: texts.WaitingForLevel},
		{name: "current level", status: http.StatusOK, body: litePayload},
		{name: "board unavailable", status: http.StatusServiceUnavailable},
	} {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/e-burg/go/" || r.URL.Query().Get("pin") != "pin" {
					t.Errorf("board request = %s %s, want GET /e-burg/go/?pin=pin", r.Method, r.URL)
				}
				w.WriteHeader(tt.status)
				io.WriteString(w, tt.body)
			}))
			defer srv.Close()

			cfg := store.DefaultGameConfig()
			cfg.Engine, cfg.Dozor.PIN = store.DozorLite, "pin"
			g, waiting, err := Start(t.Context(), cfg, testEnv(srv))
			if err != nil {
				t.Fatal(err)
			}
			if waiting != tt.want {
				t.Errorf("Start waiting = %q, want %q", waiting, tt.want)
			}
			if g.Engine != cfg.Engine || g.RunID == "" || g.City != cfg.Dozor.City || g.PIN != cfg.Dozor.PIN || g.Session != "" {
				t.Errorf("Start(%s) = %+v, want the configured Lite run", cfg.Engine, g)
			}
		})
	}
}

func TestStartDozorWithSession(t *testing.T) {
	for _, tt := range []struct {
		name                   store.EngineName
		wantGameID, wantLeague string
	}{
		{store.DozorClassic, "", ""},
		{store.DozorLitePrequel, "42", "3"},
		{store.DozorClassicPrequel, "42", "3"},
	} {
		t.Run(string(tt.name), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/e-burg/API/login.php" {
					t.Errorf("unexpected login request %s %s", r.Method, r.URL.Path)
				}
				if user, pass, ok := r.BasicAuth(); !ok || user != "" || pass != "" {
					t.Errorf("basic auth = (%q, %q, %v), want empty credentials", user, pass, ok)
				}
				if r.URL.Query().Get("login") != "team" || r.URL.Query().Get("password") != "secret" {
					t.Error("login query did not carry the configured Dozor credentials")
				}
				io.WriteString(w, `{"code":2,"userToken":"fresh"}`)
			}))
			defer srv.Close()
			cfg := store.DefaultGameConfig()
			cfg.Engine = tt.name
			cfg.Dozor.Login, cfg.Dozor.Password = "team", "secret"
			cfg.Dozor.PIN, cfg.Dozor.GameID, cfg.Dozor.League = "pin", "42", "3"
			cfg.Subscriptions = store.Subscriptions{store.AllUpdates(10)}
			g, waiting, err := Start(t.Context(), cfg, testEnv(srv))
			if err != nil {
				t.Fatal(err)
			}
			if waiting != "" || g.Engine != tt.name || g.RunID == "" || g.City != "e-burg" ||
				g.PIN != "" || g.Session != "fresh" || g.GameID != tt.wantGameID || g.League != tt.wantLeague {
				t.Errorf("Start(%s) = (%+v, %q), want the configured Dozor run", tt.name, g, waiting)
			}
			cfg.Dozor.CodeFormats[0][0] = "changed"
			cfg.Subscriptions[0].ChatID = 20
			if len(g.CodeFormats) != 1 || g.CodeFormats[0][0] != "dr" || !slices.Equal(g.Subscriptions, store.Subscriptions{store.AllUpdates(10)}) {
				t.Errorf("Start(%s) formats = %v, subscriptions = %v, want the starting settings", tt.name, g.CodeFormats, g.Subscriptions)
			}
		})
	}
}
