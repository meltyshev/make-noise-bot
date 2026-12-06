package bot

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/meltyshev/make-noise-bot/internal/game"
	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

func TestBonusButtonSize(t *testing.T) {
	runID := strings.Repeat("X", 26)
	data := bonusButton(runID, strconv.Itoa(math.MaxInt), "show", math.MaxInt, "bonus").CallbackData
	if len(data) > 64 {
		t.Errorf("bonusButton() callback = %d bytes, want at most 64", len(data))
	}
}

func TestBonusNavigation(t *testing.T) {
	var bonuses []string
	for i := 1; i <= 9; i++ {
		bonuses = append(bonuses, fmt.Sprintf(`{"BonusId":%d,"Number":%d,"Task":"First\nSecond"}`, 100+i, i))
	}
	replies := make(chan url.Values, 4)
	var changed atomic.Bool
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/login/signin":
			io.WriteString(w, `{"Error":0}`)
		case "/GameEngines/Encounter/Play/42":
			fmt.Fprintf(w, `{"Event":0,"Level":{"LevelId":41,"Number":3,"Tasks":[{"TaskText":"One\nTwo"}],"Bonuses":[%s]}}`, strings.Join(bonuses, ","))
		case "/test/go/":
			task := "First task"
			if changed.Load() {
				task = "Next task"
			}
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			if r.URL.Query().Get("api") == "true" {
				fmt.Fprintf(w, `{"level":{"levelNumber":3,"question":%q,"spoilers":[
					{"spoilerNumber":1,"spoilerSolved":1,"spoilerText":"Revealed"},
					{"spoilerNumber":2,"spoilerSolved":0,"spoilerText":"Hidden"}]}}`, task)
			} else {
				fmt.Fprintf(w, `<!--levelNumberBegin-->3<!--levelNumberEnd--><!--levelTextBegin-->%s<!--levelTextEnd-->
					<div class="spoiler"><div class="title">Спойлер №1</div><p>Revealed</p></div>
					<div class="spoiler"><div class="title">Спойлер №2</div>Hidden<input name="spoilerCode"></div><!--bonusCodeCount 0-->`, task)
			}
		case "/bottest/answerCallbackQuery":
			if r.FormValue("text") != "" {
				replies <- r.PostForm
			}
			io.WriteString(w, `{"ok":true,"result":true}`)
		case "/bottest/sendMessage", "/bottest/editMessageText":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Error(err)
			}
			if r.FormValue("parse_mode") == "HTML" && strings.Contains(r.FormValue("text"), "Бонус 1\n\nFirst") {
				w.WriteHeader(http.StatusBadRequest)
				io.WriteString(w, `{"ok":false,"error_code":400,"description":"Bad Request"}`)
				return
			}
			replies <- r.PostForm
			io.WriteString(w, `{"ok":true,"result":{"message_id":1}}`)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
		}
	}))
	defer srv.Close()
	st, err := store.Open(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	const runID = "abcdefghijklmnopqrstuvwxyz"
	if err := st.Update(func(d *store.Data) {
		d.Chats = testData().Chats
		d.Game = &store.Game{Engine: store.Encounter, RunID: runID, Domain: srv.Listener.Addr().String(), GameID: "42"}
	}); err != nil {
		t.Fatal(err)
	}
	tg, err := tgbot.New("test", tgbot.WithSkipGetMe(), tgbot.WithHTTPClient(time.Second, srv.Client()), tgbot.WithServerURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	a := &App{store: st, tg: tg, env: game.DefaultEnv(), log: slog.New(slog.DiscardHandler)}
	a.env.HTTP = srv.Client()
	c := &cb{ctx: t.Context(), app: a, query: &models.CallbackQuery{ID: "1"}, chatID: 10, msgID: 1}
	reply := func(t *testing.T) (string, [][]models.InlineKeyboardButton) {
		t.Helper()
		select {
		case form := <-replies:
			var markup models.InlineKeyboardMarkup
			if raw := form.Get("reply_markup"); raw != "" {
				if err := json.Unmarshal([]byte(raw), &markup); err != nil {
					t.Fatal(err)
				}
			}
			return form.Get("text"), markup.InlineKeyboard
		default:
			t.Fatal("no reply")
			return "", nil
		}
	}
	click := func(t *testing.T, data string) (string, [][]models.InlineKeyboardButton) {
		t.Helper()
		a.bonusCallback(c, strings.Split(data, ":")[1:])
		return reply(t)
	}

	_, first := click(t, "bonus:"+runID+":41:open:0")
	level := findButton(t, first, texts.ButtonShowLevel)
	_, fallback := click(t, findButton(t, first, "Бонус 1").CallbackData)
	findButton(t, fallback, texts.ButtonBackToBonuses)
	findButton(t, fallback, texts.ButtonShowLevel)
	_, last := click(t, findButton(t, first, texts.ButtonNext).CallbackData)
	findButton(t, last, texts.ButtonShowLevel)
	details, buttons := click(t, findButton(t, last, "Бонус 9").CallbackData)
	if details != "Бонус 9\n\nFirst\nSecond" {
		t.Errorf("bonus details = %q", details)
	}
	_, back := click(t, findButton(t, buttons, texts.ButtonBackToBonuses).CallbackData)
	findButton(t, back, "Бонус 9")
	for _, data := range []string{level.CallbackData, findButton(t, buttons, texts.ButtonShowLevel).CallbackData, "bonus:" + runID + ":40:level:0"} {
		const want = "Уровень 3\n\nOne\nTwo"
		if got, _ := click(t, data); got != want {
			t.Errorf("click(%q) = %q, want %q", data, got, want)
		}
	}
	for data, want := range map[string]string{"bonus:" + runID + ":40:show:109": texts.BoardExpired, "bonus:old:41:level:0": texts.AlreadyProcessed} {
		if got, _ := click(t, data); got != want {
			t.Errorf("click(%q) = %q, want %q", data, got, want)
		}
	}

	a.env.HTTPFollow = srv.Client()
	a.env.LiteBaseURL, a.env.ClassicBaseURL = srv.URL, srv.URL
	for _, name := range []store.EngineName{store.DozorLite, store.DozorClassic} {
		t.Run(string(name), func(t *testing.T) {
			changed.Store(false)
			if err := st.Update(func(d *store.Data) {
				d.Game = &store.Game{Engine: name, RunID: "dozor", City: "test"}
			}); err != nil {
				t.Fatal(err)
			}
			a.showBoard(&Ctx{ctx: t.Context(), app: a, msg: &models.Message{Chat: models.Chat{ID: 10}, Text: "?"}})
			_, board := reply(t)
			// The callback identifies both level 3 and its question text.
			const spoilersButton = "bonus:dozor:o3zaoAcUQcU:open:0"
			if got := findButton(t, board, texts.SpoilersTitle).CallbackData; got != spoilersButton {
				t.Fatalf("spoiler button = %q, want %q", got, spoilersButton)
			}
			_, list := click(t, spoilersButton)
			open := findButton(t, list, "Спойлер 1")
			closed := findButton(t, list, "Спойлер 2")
			if open.Text != mark(true, "Спойлер 1") || closed.Text != mark(false, "Спойлер 2") {
				t.Errorf("spoiler labels = %q and %q", open.Text, closed.Text)
			}
			detail, nav := click(t, open.CallbackData)
			if detail != "Спойлер 1 - АП!\n\nRevealed" {
				t.Errorf("open spoiler = %q", detail)
			}
			_, back := click(t, findButton(t, nav, texts.ButtonBackToSpoilers).CallbackData)
			detail, nav = click(t, findButton(t, back, "Спойлер 2").CallbackData)
			if detail != "Спойлер 2\n\nЧтобы открыть спойлер, введи &amp;код." {
				t.Errorf("closed spoiler = %q", detail)
			}
			changed.Store(true)
			if got, _ := click(t, open.CallbackData); got != texts.BoardExpired {
				t.Errorf("click(%q) after question change = %q, want %q", open.CallbackData, got, texts.BoardExpired)
			}
			if got, _ := click(t, findButton(t, nav, texts.ButtonShowLevel).CallbackData); got != "Next task" {
				t.Errorf("return to level = %q", got)
			}
		})
	}
}
