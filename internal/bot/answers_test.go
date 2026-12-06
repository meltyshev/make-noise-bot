package bot

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/meltyshev/make-noise-bot/internal/game"
	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
	"github.com/meltyshev/make-noise-bot/internal/updater"
)

func TestBruteForceAndRestrict(t *testing.T) {
	submissions := make(chan string, 8)
	replies := make(chan string, 8)
	events := make(chan string, 8)
	var attemptLimit, bonusOpen atomic.Bool
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/login/signin":
			io.WriteString(w, `{"Error":0}`)
		case "/GameEngines/Encounter/Play/42":
			action := "LevelAction"
			code := r.FormValue("LevelAction.answer")
			if bonus := r.FormValue("BonusAction.answer"); bonus != "" {
				code, action = "&"+bonus, "BonusAction"
			}
			if r.Method == http.MethodPost {
				submissions <- code
			}
			if code == "&Bonus" {
				bonusOpen.Store(true)
			}
			// Play includes the opened bonus and its answer on subsequent reads.
			fmt.Fprintf(w, `{"Event":0,"Level":{"LevelId":1,"Number":1,"HasAnswerBlockRule":%t,
				"Bonuses":[{"BonusId":1,"Number":1,"IsAnswered":%t,"Answer":"Bonus","Help":"Details"}]},
				"EngineAction":{"%s":{"IsCorrectAnswer":%t}}}`, attemptLimit.Load(), bonusOpen.Load(), action, !strings.HasSuffix(code, "miss"))
		case "/test/go/":
			code := r.FormValue("cod")
			status := 16
			if spoiler := r.FormValue("spoilerCode"); spoiler != "" {
				code, status = "&"+spoiler, 55
			} else if r.FormValue("level") == "2" {
				code, status = "$"+code, 32
			}
			if strings.HasSuffix(code, "miss") {
				status = 11
			}
			submissions <- code
			w.Header().Set("Location", fmt.Sprintf("?err=%d", status))
			w.WriteHeader(http.StatusFound)
		case "/bottest/sendMessage":
			if r.FormValue("chat_id") == "20" {
				events <- r.FormValue("text")
			} else {
				replies <- r.FormValue("text")
			}
			io.WriteString(w, `{"ok":true,"result":{"message_id":1}}`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	tg, err := tgbot.New("test", tgbot.WithSkipGetMe(), tgbot.WithHTTPClient(time.Second, srv.Client()), tgbot.WithServerURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	take := func(ch <-chan string) string {
		select {
		case s := <-ch:
			return s
		default:
			return ""
		}
	}
	for _, name := range []store.EngineName{store.Encounter, store.DozorClassic} {
		t.Run(string(name), func(t *testing.T) {
			st, err := store.Open(filepath.Join(t.TempDir(), "state.json"))
			if err != nil {
				t.Fatal(err)
			}
			if err := st.Update(func(d *store.Data) {
				d.Chats = testData().Chats
				d.GameConfig.Engine = name
				d.GameConfig.Encounter.CodeFormats = [][]string{{"dr", "др"}}
				d.Game = &store.Game{Engine: name, RunID: "run", City: "test", PinnedLevel: new(2), Domain: srv.Listener.Addr().String(), GameID: "42", CodeFormats: d.GameConfig.Formats()}
			}); err != nil {
				t.Fatal(err)
			}
			a := &App{store: st, tg: tg, env: game.DefaultEnv(), conv: newConvStore(), log: slog.New(slog.DiscardHandler)}
			a.env.ClassicBaseURL = srv.URL
			a.env.HTTP.Transport = srv.Client().Transport
			a.updater = updater.New(st, a.env, tg, a.log, time.Second, func(err error) { t.Error(err) })
			a.admin.Store(10)
			a.commands = map[string]*Command{"restrict": cmdRestrict(), "bruteforce": cmdBruteForce()}
			check := func(message, wantCode, wantReply string) {
				t.Helper()
				msg := &models.Message{Text: message, Chat: models.Chat{ID: 10, Type: models.ChatTypePrivate}, From: &models.User{ID: 10}}
				a.onUpdate(t.Context(), tg, &models.Update{Message: msg})
				if got := take(submissions); got != wantCode {
					t.Fatalf("message %q submitted %q, want %q", message, got, wantCode)
				}
				if got := take(replies); got != wantReply {
					t.Fatalf("reply to %q = %q, want %q", message, got, wantReply)
				}
			}

			check("chat", "", "")
			check("dr12", "dr12", texts.EncounterCodeAccepted)
			check("др12", "dr12", texts.EncounterCodeAccepted)
			check("/bruteforce", "", texts.BruteForceOn)
			check("Any guess", "Any guess", texts.EncounterCodeAccepted)
			check("/restrict", "", texts.RestrictOn)
			for _, msg := range []string{"dr12", "chat", "!one", ".two", "&bonus", "$pinned"} {
				check(msg, "", texts.RestrictOn)
			}
			check("/bruteforce", "", texts.BruteForceOff)
			check("!one", "", "")
			if err := a.applyFormats(nil); err != nil {
				t.Fatal(err)
			}
			check("/bruteforce", "", texts.BruteForceOn+"\n"+texts.RestrictOn)
			check("chat", "", texts.RestrictOn)
			check("/restrict", "", texts.RestrictOff)
			check("Any guess", "Any guess", texts.EncounterCodeAccepted)
			for _, msg := range []string{"miss", "!miss", ".miss"} {
				check(msg, "miss", "")
			}
			check("&miss", "&miss", "")
			if name == store.DozorClassic {
				check("$miss", "$miss", "")
				check("$pinned", "$pinned", "✅ Код к сквозному бонусному заданию принят.")
			} else {
				if err := st.UpdateGame(func(g *store.Game) {
					g.Subscriptions = store.Subscriptions{store.AllUpdates(10), store.OnlyEvents(20)}
				}); err != nil {
					t.Fatal(err)
				}
				const heading = "Бонус 1 - АП!"
				check("&Bonus", "&Bonus", texts.EncounterCodeAccepted+"\n\n"+heading+"\n\nDetails")
				if got := take(events); got != heading {
					t.Errorf("bonus broadcast = %q, want %q", got, heading)
				}
				check("&Bonus", "&Bonus", "")
				if got := take(events); got != "" {
					t.Errorf("repeated bonus broadcast = %q, want none", got)
				}
				attemptLimit.Store(true)
				check("guess", "", "")
				check("!Mixed Case", "Mixed Case", texts.EncounterCodeAccepted)
				attemptLimit.Store(false)
			}
			check("/bruteforce", "", texts.BruteForceOff)
			check("chat", "", "")
			check("dr12", "", "")
			check(".miss", "miss", texts.EncounterCodeRejected)
		})
	}
}
