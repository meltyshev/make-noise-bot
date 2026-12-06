package updater

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	tgbot "github.com/go-telegram/bot"

	"github.com/meltyshev/make-noise-bot/internal/game"
	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

func TestEncounterNotifications(t *testing.T) {
	var mu sync.Mutex
	var messages []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
			return
		}
		defer r.MultipartForm.RemoveAll()
		mu.Lock()
		messages = append(messages, r.FormValue("chat_id")+" "+r.FormValue("text"))
		mu.Unlock()
		io.WriteString(w, `{"ok":true,"result":{"message_id":1}}`)
	}))
	defer srv.Close()
	path := filepath.Join(t.TempDir(), "state.json")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Update(func(d *store.Data) {
		d.Game = &store.Game{RunID: "run", Engine: store.Encounter, Subscriptions: store.Subscriptions{store.AllUpdates(10), store.OnlyEvents(20)}}
	}); err != nil {
		t.Fatal(err)
	}
	tg, err := tgbot.New("test", tgbot.WithSkipGetMe(), tgbot.WithServerURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	u := New(st, game.DefaultEnv(), tg, slog.New(slog.DiscardHandler), time.Second, func(err error) { t.Error(err) })
	const initial = `{"Event":0,"Level":{"LevelId":11,"Number":1,"Bonuses":[{"BonusId":3,"Number":1,"IsAnswered":true}]}}`
	const opened = `{"Event":0,"Level":{"LevelId":11,"Number":1,"Bonuses":[{"BonusId":3,"Number":1,"IsAnswered":true},{"BonusId":4,"Number":2,"IsAnswered":true,"Help":"Next"}]}}`
	for _, tt := range []struct {
		name, page, run string
		origin          int64
		answered        []string
		want            []string
		reply           string
	}{
		{"waiting", `{"Event":5}`, "run", 0, nil, nil, ""},
		{"finish before first level", `{"Event":6}`, "run", 0, nil, []string{"10 Игра закончена.", "20 Игра закончена."}, ""},
		{"finish remains quiet", `{"Event":17}`, "run", 0, nil, nil, ""},
		{"pending admission", `{"Event":9}`, "run", 0, nil, nil, ""},
		{"waiting for start", `{"Event":5}`, "run", 0, nil, nil, ""},
		{"baseline drops previous bonuses", initial, "run", 0, nil, []string{"10 АП!\n\nУровень 1", "20 АП!"}, ""},
		{"direct bonus", opened, "run", 10, []string{"b4"}, []string{"20 Бонус 2 - АП!"}, "Бонус 2 - АП!\n\nNext"},
		{"restart", opened, "run", 0, nil, nil, ""},
		{"bonus temporarily missing", initial, "run", 0, nil, nil, ""},
		{"bonus visible again", opened, "run", 0, nil, nil, ""},
		{"access temporarily lost", `{"Event":9}`, "run", 0, nil, nil, ""},
		{"same level accessible again", opened, "run", 0, nil, nil, ""},
		{"task and message together", strings.Replace(opened, `"Number":1,"Bonuses"`, `"Number":1,"Tasks":[{"TaskText":"New task"}],"Messages":[{"MessageId":1,"MessageText":"Note"}],"Bonuses"`, 1), "run", 0, nil, []string{"10 Уровень 1\n\nNew task\n\nNote", "20 Задание изменилось."}, ""},
		{"old game ignores finish", `{"Event":17}`, "other", 0, nil, nil, ""},
		{"finish", `{"Event":17}`, "run", 0, nil, []string{"10 Игра закончена.", "20 Игра закончена."}, ""},
		{"repeated finish", `{"Event":17}`, "run", 0, nil, nil, ""},
	} {
		if !t.Run(tt.name, func(t *testing.T) {
			var s game.EncounterSnapshot
			if err := json.Unmarshal([]byte(tt.page), &s); err != nil {
				t.Fatal(err)
			}
			// Reopen the file on each step so the comparison has only durable state.
			st, err := store.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			u.store = st
			got := u.observe(t.Context(), tt.run, &s, tt.origin, tt.answered)
			mu.Lock()
			defer mu.Unlock()
			if got != tt.reply || !slices.Equal(messages, tt.want) {
				t.Errorf("reply = %q, sent = %q, want %q, %q", got, messages, tt.reply, tt.want)
			}
			messages = nil
		}) {
			return
		}
	}
}

func TestEncounterBonusBatch(t *testing.T) {
	items := make([]game.LevelNotice, 50)
	for i := range items {
		items[i] = game.LevelNotice{Kind: game.BonusNotice, Heading: "bonus", Text: "details"}
	}
	if got := noticeBatch(items, false); got != "Бонусы - АП! (50)" {
		t.Errorf("noticeBatch = %q", got)
	}
	items = items[:1]
	items[0].Heading = texts.LevelUp
	if got := noticeBatch(items, false); got != "АП!\n\ndetails" {
		t.Errorf("single notice = %q", got)
	}
}
