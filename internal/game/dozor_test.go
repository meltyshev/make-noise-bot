package game

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/meltyshev/make-noise-bot/internal/store"
)

func TestDozorCodeAttemptIsPostedOnce(t *testing.T) {
	for _, tt := range []struct {
		name     string
		game     store.Game
		spoiler  bool
		accepted int
	}{
		{"lite", liteGame(), false, 17},
		{"classic", classicGame(), false, 16},
		{"classic spoiler", classicGame(), true, 55},
		{"lite prequel", prequelGame(store.DozorLitePrequel), false, 54},
		{"classic prequel", prequelGame(store.DozorClassicPrequel), false, 54},
	} {
		for _, status := range []int{http.StatusOK, http.StatusUnauthorized, http.StatusServiceUnavailable} {
			t.Run(fmt.Sprintf("%s/%d", tt.name, status), func(t *testing.T) {
				var posts atomic.Int32
				var refreshed string
				wantRefresh := tt.game.Engine != store.DozorLite && status != http.StatusServiceUnavailable
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/API/login.php") {
						fmt.Fprint(w, `{"code":2,"userToken":"fresh"}`)
						return
					}
					if r.Method != http.MethodPost {
						t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					}
					if posts.Add(1) == 1 {
						w.WriteHeader(status)
						fmt.Fprint(w, "<html>Unknown response</html>")
						return
					}
					if wantRefresh && r.Header.Get("Cookie") != "dozorSiteSession=fresh" {
						t.Errorf("next attempt used cookie %q", r.Header.Get("Cookie"))
					}
					w.Header().Set("Location", fmt.Sprintf("?err=%d", tt.accepted))
					w.WriteHeader(http.StatusFound)
				}))
				defer srv.Close()
				env := testEnv(srv)
				env.OnSessionUpdate = func(_ string, session string) { refreshed = session }
				engine := New(tt.game, env)
				submit := func() AnswerResult {
					return engine.Submit(t.Context(), Answer{Code: "example", Bonus: tt.spoiler})
				}
				if got := submit(); got.Accepted || posts.Load() != 1 || (refreshed == "fresh") != wantRefresh {
					t.Fatalf("first attempt = %+v, POST count = %d, refreshed session = %q", got, posts.Load(), refreshed)
				}
				if got := submit(); !got.Accepted || posts.Load() != 2 {
					t.Errorf("manual retry = %+v, POST count = %d", got, posts.Load())
				}
			})
		}
	}
}

func TestNoPublishedHints(t *testing.T) {
	tests := []struct {
		name string
		snap Snapshot
	}{
		{name: "lite page without hint markers", snap: &liteSnapshot{data: liteNoSpoilers}},
		{name: "classic between levels", snap: &classicSnapshot{}},
		{name: "classic level with empty hints", snap: &classicSnapshot{level: map[string]any{"hint1": "", "hint2": ""}}},
		{name: "prequel, which has no hints at all", snap: &prequelSnapshot{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if hints := tt.snap.Notices(); len(hints) != 0 {
				t.Errorf("Notices() = %+v, want none", hints)
			}
		})
	}
}
