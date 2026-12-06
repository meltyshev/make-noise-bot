package game

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/meltyshev/make-noise-bot/internal/secret"
	"github.com/meltyshev/make-noise-bot/internal/store"
)

// classicPayload is shaped like the real classic API answer: junk before the
// JSON, an unquoted null key, numbers arriving as strings, and hints whose
// quotes are escaped twice.
const classicPayload = `jQuery163({"level": {` +
	`"levelNumber": "3",` +
	`"neededCodes": "0",` +
	`"totalCodes": "5",` +
	`"codesFounded": "2",` +
	`"bonusCodesTotal": 2,` +
	`"bonusCodesFounded": 1,` +
	`"timeOnLevel": "0:15:00",` +
	`"question": "<b>Вопрос</b><br>тут",` +
	`"locationComment": "<p>Комментарий</p>",` +
	`"koline": " основные коды: 1.2, <span>1.3:вз</span>, null<br> бонусные коды: 2.1<br>",` +
	`"hint1": "Пример \\\"текста\\\" в кавычках",` +
	`"hint2": "",` +
	`"spoilers": [` +
	`{"spoilerText": "<p>Верно!</p>", "spoilerSolved": "1", "spoilerPenalty": "0", "spoilerNumber": "2"},` +
	`{"spoilerText": "", "spoilerSolved": "", "spoilerPenalty": "0", "spoilerNumber": "3"}` +
	`]` +
	`}, null:{"x": 1}})`

func TestClassicLoadAndSnapshot(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/e-burg/go/" || r.URL.Query().Get("api") != "true" {
			t.Errorf("request = %s %s, want a GET on the classic API", r.Method, r.URL)
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("s") != "sess-1" {
			t.Errorf("query = %q, want it to carry the session", r.URL.RawQuery)
		}
		w.Write([]byte(classicPayload))
	}))
	defer srv.Close()

	engine := newClassic(classicGame(), testEnv(srv))
	snap, err := engine.Load(t.Context())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if level := snap.LevelNumber(); level == nil || *level != 3 {
		t.Errorf("LevelNumber = %v, want 3", level)
	}
	// neededCodes 0 means "all codes": totalCodes is shown instead.
	if got, want := snap.Progress(), "2/5 1/2 0:15:00"; got != want {
		t.Errorf("Progress = %q, want %q", got, want)
	}
	// The location comment rides along with the task, labelled.
	if got, want := snap.Question(), "<b>Вопрос</b>\nтут\n\n<b>Примечания к заданию:</b>\nКомментарий"; got != want {
		t.Errorf("Question = %q, want %q", got, want)
	}

	// The doubled backslashes are gone, so the quotes reach Telegram as
	// quotes rather than as \" .
	if hints := snap.Notices(); len(hints) != 2 || hints[0].Number != 1 || hints[0].Text != "Пример &#34;текста&#34; в кавычках" {
		t.Errorf("Notices() = %+v, want the first hint with quotes", hints)
	}

	_, spoilers := snap.Bonuses(new(2))
	if len(spoilers) != 2 {
		t.Fatalf("Spoilers = %+v, want 2", spoilers)
	}
	if spoilers[0].ID != 2 || !spoilers[0].Open || spoilers[0].Details != "Спойлер 2 - АП!\n\nВерно!" {
		t.Errorf("first spoiler = %+v, want open number 2 with its text", spoilers[0])
	}
	if spoilers[1].ID != 3 || spoilers[1].Open || spoilers[1].Details != "" {
		t.Errorf("second spoiler = %+v, want closed number 3 with no text", spoilers[1])
	}

	sectors := snap.Sectors()
	if len(sectors) != 2 {
		t.Fatalf("Sectors = %d, want 2", len(sectors))
	}
	main := sectors[0]
	if main.Name != "Основные коды" {
		t.Errorf("main sector name = %q, want \"Основные коды\"", main.Name)
	}
	if len(main.Codes) != 3 {
		t.Fatalf("main codes = %d, want 3", len(main.Codes))
	}
	if main.Codes[0].Label != "1.2" || main.Codes[0].Entered {
		t.Errorf("code 1 = %+v, want hazard 1.2 not entered", main.Codes[0])
	}
	if main.Codes[1].Label != "1.3" || !main.Codes[1].Entered {
		t.Errorf("code 2 = %+v, want hazard 1.3 entered", main.Codes[1])
	}
	if main.Codes[2].Label != "N" || main.Codes[2].Entered {
		t.Errorf("code 3 = %+v, want the null hazard as N", main.Codes[2])
	}
	if bonus := sectors[1]; bonus.Name != "Бонусные коды" || len(bonus.Codes) != 1 || bonus.Codes[0].Number != 1 {
		t.Errorf("bonus sector = %+v, want the bonus codes numbered from 1", bonus)
	}
}

// TestClassicLoginErrorHidesThePassword pins that a transport failure on the
// login API never carries the credential: the password travels in the query
// string, and the error reaches a log line and the admin DM.
func TestClassicLoginErrorHidesThePassword(t *testing.T) {
	const password = "correct-horse-battery"

	// A server that is already gone, so Do fails with a *url.Error naming the
	// whole request URL.
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	env := testEnv(srv)
	srv.Close()

	_, err := obtainClassicSession(t.Context(), env, "e-burg", "team", password)
	if err == nil {
		t.Fatal("obtainClassicSession = nil error, want a transport failure")
	}
	if strings.Contains(err.Error(), password) {
		t.Errorf("obtainClassicSession err = %q, want the password gone", err)
	}
	// StripURL cleaned that error, so redaction is pinned separately: the
	// password must have been registered on the way out, or a leak by any
	// other route would survive.
	leaked := "login failed for " + password
	if got := secret.Redact(leaked); strings.Contains(got, password) {
		t.Errorf("Redact(%q) = %q, want the password registered and masked", leaked, got)
	}
}

func TestDozorLevelReadErrorHidesCredentials(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	env := testEnv(srv)
	srv.Close()
	for _, tt := range []struct {
		game   store.Game
		secret string
	}{
		{liteGame(), liteGame().PIN},
		{classicGame(), classicGame().Session},
	} {
		t.Run(string(tt.game.Engine), func(t *testing.T) {
			_, err := New(tt.game, env).Load(t.Context())
			if err == nil || strings.Contains(err.Error(), tt.secret) {
				t.Errorf("Load() error = %v, want a transport error without credentials", err)
			}
		})
	}
}

func TestClassicSubmit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if cookie := r.Header.Get("Cookie"); cookie != "dozorSiteSession=sess-1" {
			t.Errorf("cookie = %q, want the stored session", cookie)
		}
		r.ParseForm()
		// "др12" must reach the engine as windows-1251 bytes.
		if got := r.PostForm.Get("cod"); got != "\xe4\xf012" {
			t.Errorf("cod = %q, want windows-1251 bytes", got)
		}
		if got := r.PostForm.Get("action"); got != "entcod" {
			t.Errorf("action = %q, want entcod", got)
		}
		w.Header().Set("Location", "/e-burg/go/?err=8")
		w.WriteHeader(http.StatusFound)
	}))
	defer srv.Close()

	engine := newClassic(classicGame(), testEnv(srv))
	result := engine.Submit(t.Context(), Answer{Code: "др12", Explicit: true})
	if !result.Accepted || result.StatusCode != 8 {
		t.Fatalf("result = %+v, want accepted status 8", result)
	}
}

// TestClassicSpoilerCodeUsesTheSpoilerForm pins that the code goes to the
// page's own spoiler form, the only one that answers with the err=55/56
// spoiler statuses.
func TestClassicSpoilerCodeUsesTheSpoilerForm(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if got := r.PostForm.Get("action"); got != "spoilerCode" {
			t.Errorf("action = %q, want spoilerCode", got)
		}
		if got := r.PostForm.Get("spoilerCode"); got != "\xee\xf2\xe2\xe5\xf2" {
			t.Errorf("spoilerCode = %q, want windows-1251 bytes", got)
		}
		if got := r.PostForm.Get("cod"); got != "" {
			t.Errorf("cod = %q, want the spoiler code not to reach the code form", got)
		}
		w.Header().Set("Location", "?err=55")
		w.WriteHeader(http.StatusFound)
	}))
	defer srv.Close()

	engine := newClassic(classicGame(), testEnv(srv))
	result := engine.Submit(t.Context(), Answer{Code: "ответ", Bonus: true})
	if !result.Accepted || result.StatusCode != 55 {
		t.Fatalf("result = %+v, want accepted status 55", result)
	}
}

func TestClassicSubmitPinnedLevel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.PostForm.Get("level") != "7" || r.PostForm.Get("skvoz") != "1" {
			t.Errorf("form = %v, want level and skvoz set for a pinned code", r.PostForm)
		}
		w.Header().Set("Location", "?err=11")
		w.WriteHeader(http.StatusFound)
	}))
	defer srv.Close()

	engine := newClassic(classicGame(), testEnv(srv))
	pinned := 7
	result := engine.Submit(t.Context(), Answer{Code: "dr1", PinnedLevel: &pinned})
	if result.Accepted || result.StatusCode != 11 {
		t.Fatalf("result = %+v, want rejected status 11", result)
	}
}

// TestClassicReloginOnDeadSession checks that a first load hitting an HTML
// login page makes the engine re-log in, persist the new session and retry.
func TestClassicReloginOnDeadSession(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/e-burg/API/login.php":
			if r.URL.Query().Get("login") != "team" || r.URL.Query().Get("password") != "secret" {
				t.Errorf("login query = %q, want the login and password of the game", r.URL.RawQuery)
			}
			w.Write([]byte(`{"code": "2", "userToken": "sess-2"}`))
		case "/e-burg/go/":
			if r.URL.Query().Get("s") == "sess-2" {
				w.Write([]byte(classicPayload))
			} else {
				w.Write([]byte("<html>login page</html>"))
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	env := testEnv(srv)
	var updatedSession string
	env.OnSessionUpdate = func(_ string, session string) { updatedSession = session }

	engine := newClassic(classicGame(), env)
	snap, err := engine.Load(t.Context())
	if err != nil {
		t.Fatalf("Load after relogin: %v", err)
	}
	if level := snap.LevelNumber(); level == nil || *level != 3 {
		t.Errorf("LevelNumber = %v, want 3", level)
	}
	if updatedSession != "sess-2" {
		t.Errorf("OnSessionUpdate got %q, want sess-2", updatedSession)
	}
}
