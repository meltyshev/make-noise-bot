package game

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

// encounterBoard has the Play response shape: sector answers are
// objects, unopened bonus names can be null, and help text contains HTML.
const encounterBoard = `{"Event":0,"LevelSequence":0,"Level":{"LevelId":41,"Number":3,"Timeout":3600,"TimeoutSecondsRemain":3520,
"RequiredSectorsCount":2,"Tasks":[{"TaskText":"<b>Task</b><img src='/photo.jpg'>"}],
"Sectors":[{"SectorId":1,"Order":1,"Name":"A","IsAnswered":true,"Answer":{"Answer":"old"}},{"SectorId":2,"Order":2,"Name":"B"},{"SectorId":3,"Order":3,"Name":"C"}],
"Bonuses":[{"BonusId":15,"Number":1,"Name":null,"Task":"Bonus task","IsAnswered":false,"Help":"<b>Map</b>"}],
"Helps":[{"HelpId":33,"Number":1,"RemainSeconds":8,"HelpText":"Future"}]}}`

type encounterTestTransport struct{ server *httptest.Server }

func (tr encounterTestTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	u, _ := url.Parse(tr.server.URL)
	req := r.Clone(r.Context())
	req.URL.Scheme = u.Scheme
	req.URL.Host = u.Host
	return tr.server.Client().Transport.RoundTrip(req)
}

func TestEncounterGame(t *testing.T) {
	var logins, posts atomic.Int32
	var expired atomic.Bool
	var admitted atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("json") != "1" {
			t.Errorf("query = %q, want json=1", r.URL.RawQuery)
		}
		switch r.URL.Path {
		case "/login/signin":
			if r.Method != http.MethodPost || r.FormValue("Login") != "team" || r.FormValue("Password") != "secret" {
				t.Error("wrong login form")
			}
			logins.Add(1)
			http.SetCookie(w, &http.Cookie{Name: "stoken", Value: "session", Path: "/"})
			io.WriteString(w, `{"Error":0}`)
		case "/GameEngines/Encounter/Play/42":
			cookie, err := r.Cookie("stoken")
			if err != nil || cookie.Value != "session" {
				t.Error("missing session cookie")
			}
			if expired.Swap(false) {
				io.WriteString(w, `{"Event":4}`)
				return
			}
			if r.Method == http.MethodGet {
				if !admitted.Load() {
					io.WriteString(w, `{"Event":9,"Level":null}`)
					return
				}
				io.WriteString(w, encounterBoard)
				return
			}
			posts.Add(1)
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			if len(r.PostForm) != 3 || r.PostForm.Get("BonusAction.answer") != "Тестовый Ответ" || r.PostForm.Get("LevelId") != "41" || r.PostForm.Get("LevelNumber") != "3" {
				t.Errorf("POST = %v, want one bonus attempt on level 41", r.PostForm)
			}
			page := strings.Replace(encounterBoard, `"Event":0`, `"EngineAction":{"BonusAction":{"IsCorrectAnswer":true}},"Event":0`, 1)
			io.WriteString(w, strings.Replace(page, `"IsAnswered":false`, `"IsAnswered":true,"Answer":{"Answer":"Тестовый Ответ"}`, 1))
		default:
			t.Errorf("unknown request %s", r.URL.Path)
		}
	}))
	defer srv.Close()
	env := DefaultEnv()
	env.HTTP.Transport = encounterTestTransport{srv}
	cfg := store.DefaultGameConfig()
	cfg.Encounter = store.EncounterConfig{Domain: "demo.en.cx", GameID: "42", Login: "team", Password: "secret"}
	g, waiting, err := Start(t.Context(), cfg, env)
	if err != nil {
		t.Fatal(err)
	}
	if want := texts.EncounterAdmissionPending + " " + texts.WaitingForLevel; waiting != want {
		t.Fatalf("Start waiting = %q, want %q", waiting, want)
	}
	e := New(*g, env)
	if got := e.Submit(t.Context(), Answer{Code: "Code", Explicit: true}); got.Message != texts.EncounterAdmissionPending || posts.Load() != 0 || logins.Load() != 1 {
		t.Fatalf("waiting submission = %+v, posts = %d, logins = %d", got, posts.Load(), logins.Load())
	}
	admitted.Store(true)
	if !g.Engine.Valid() || e.Link() != "https://demo.en.cx/GameEngines/Encounter/Play/42" || len(g.CodeFormats) != 0 || g.City != "" {
		t.Fatalf("unexpected settings for %q", e.Link())
	}
	expired.Store(true)
	snap, err := e.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := snap.Progress(); got != "1/2 0/1 00:01:20" {
		t.Errorf("Progress() = %q", got)
	}
	if got := snap.Question(); !strings.Contains(got, "https://demo.en.cx/photo.jpg") {
		t.Errorf("Question() = %q, want absolute image URL", got)
	}
	if got := snap.Notices(); len(got) > 0 {
		t.Errorf("Notices() returned future hints: %+v", got)
	}
	if result := e.Submit(t.Context(), Answer{Code: "Тестовый Ответ", Bonus: true}); !result.Accepted {
		t.Errorf("Submit(bonus) = %+v, want accepted", result)
	}
	if logins.Load() != 2 || posts.Load() != 1 {
		t.Errorf("logins = %d, attempts = %d, want 2 and 1", logins.Load(), posts.Load())
	}
}

func TestEncounterSubmissionBoundaries(t *testing.T) {
	for _, tt := range []struct {
		name, page, response string
		explicit             bool
		want                 string
		posts                int
	}{
		{"storm", `{"Event":0,"LevelSequence":3}`, "", true, texts.EncounterStormUnsupported, 0},
		{"waiting", `{"Event":5}`, "", true, texts.EncounterNotStarted, 0},
		{"admission lost during submit", encounterBoard, `{"Event":9}`, true, texts.EncounterAdmissionPending, 1},
		{"unknown game", `{"Event":2}`, "", true, texts.EncounterResultUnknown, 0},
		{"malformed", `{}`, "", true, texts.EncounterResultUnknown, 0},
		{"server block", strings.Replace(encounterBoard, `"LevelId":41`, `"LevelId":41,"HasAnswerBlockRule":true,"BlockDuration":2`, 1), "", true, texts.EncounterTimeout, 0},
		{"implicit attempt under limit", strings.Replace(encounterBoard, `"LevelId":41`, `"LevelId":41,"HasAnswerBlockRule":true`, 1), "", false, texts.EncounterExplicitCodeRequired, 0},
		{"repeat", encounterBoard, `{"Event":0,"Level":{"LevelId":41,"Number":3,"Sectors":[{"SectorId":1,"IsAnswered":true,"Answer":"old"}]},"EngineAction":{"LevelAction":{"IsCorrectAnswer":true}}}`, true, texts.EncounterCodeAlreadyAccepted, 1},
		{"changed level", strings.Replace(encounterBoard, `"LevelId":41`, `"LevelId":42`, 1), "", true, texts.EncounterLevelChanged, 0},
		{"wrong", encounterBoard, `{"Event":0,"Level":{"LevelId":41,"Number":3},"EngineAction":{"LevelAction":{"IsCorrectAnswer":false}}}`, true, texts.EncounterCodeRejected, 1},
		{"unjudged", encounterBoard, `{"Event":0,"Level":{"LevelId":41,"Number":3},"EngineAction":{"LevelAction":{"IsCorrectAnswer":null}}}`, true, texts.EncounterResultUnknown, 1},
		{"last answer", encounterBoard, `{"Event":20,"EngineAction":{"LevelAction":{"IsCorrectAnswer":true}}}`, true, texts.EncounterCodeAccepted, 1},
		{"expired level", encounterBoard, `{"Event":22}`, true, texts.EncounterTimeout, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var posts atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPost {
					posts.Add(1)
					if r.FormValue("LevelAction.answer") != "old" {
						t.Error("missing main answer")
					}
					io.WriteString(w, tt.response)
					return
				}
				io.WriteString(w, tt.page)
			}))
			defer srv.Close()
			e := encounter{link: srv.URL, client: srv.Client(), authorized: true}
			got := e.Submit(t.Context(), Answer{Code: "old", Explicit: tt.explicit, LevelID: 41})
			if got.Message != tt.want || got.Accepted != (tt.want == texts.EncounterCodeAccepted) || int(posts.Load()) != tt.posts {
				t.Errorf("Submit = %+v, posts = %d, want %q, %d", got, posts.Load(), tt.want, tt.posts)
			}
		})
	}
}

func TestEncounterPostTimeout(t *testing.T) {
	var posts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			io.WriteString(w, encounterBoard)
			return
		}
		posts.Add(1)
		io.WriteString(w, encounterBoard)
	}))
	defer srv.Close()
	// Lose the response after the test server receives the POST.
	client := srv.Client()
	client.Transport = timeoutPost{client.Transport}
	e := encounter{link: srv.URL, client: client, authorized: true}
	result := e.Submit(t.Context(), Answer{Code: "old", Explicit: true})
	if result.Accepted || result.Message != texts.EncounterTimeout || posts.Load() != 1 {
		t.Errorf("Submit = %+v, posts = %d", result, posts.Load())
	}
}

type timeoutPost struct{ http.RoundTripper }

func (tr timeoutPost) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := tr.RoundTripper.RoundTrip(r)
	if err == nil && r.Method == http.MethodPost {
		resp.Body.Close()
		return nil, fmt.Errorf("response: %w", context.DeadlineExceeded)
	}
	return resp, err
}

func TestEncounterSingleAnswer(t *testing.T) {
	var s EncounterSnapshot
	if err := json.Unmarshal([]byte(`{"Event":0,"Level":{"LevelId":1,"Number":1}}`), &s); err != nil {
		t.Fatal(err)
	}
	if s.Progress() != "0/1" || len(s.Sectors()) != 0 {
		t.Errorf("board = %v %q, want 0/1", s.Sectors(), s.Progress())
	}
}

func TestEncounterLevelDetails(t *testing.T) {
	// Play uses its own spelling for attempt limits and can omit sector totals.
	const page = `{"Event":0,"Level":{"LevelId":1,"Number":2,"HasAnswerBlockRule":true,
		"AttemtsNumber":1,"AttemtsPeriod":30,"BlockTargetId":2,
		"Sectors":[{"IsAnswered":true},{},{}]}}`
	var s EncounterSnapshot
	if err := json.Unmarshal([]byte(page), &s); err != nil {
		t.Fatal(err)
	}
	if got := s.Question(); got != "Уровень 2\n\nЛимит попыток: 1 за 30 сек. (команда)." {
		t.Errorf("Question() = %q, want the team attempt limit", got)
	}
	if got := s.Progress(); got != "1/3" {
		t.Errorf("Progress() = %q, want 1/3", got)
	}
}

func TestEncounterTaskLayout(t *testing.T) {
	// The second image has an unmatched closing p, and br tags start new source lines.
	const task = `<p><img src="/photo.jpg" /></p>
<br/><img src="/рисунок(2).jpg" /></p>
<br/>
<br/><b>Раздел</b>
<br/>📌 Первый пункт
<br/>📌 Второй пункт
<br/>
<br/><b>Детали</b>
<br/>Текст.</p>`
	const base = "https://example.com"
	const first = base + "/photo.jpg"
	second := base + "/" + url.PathEscape("рисунок(2).jpg")
	const notes = `<b>Раздел</b>
📌 Первый пункт
📌 Второй пункт

<b>Детали</b>
Текст.`

	for _, tt := range []struct{ name, input, imageGap string }{
		{"play page markup", task, "\n\n"},
		{"source line breaks", strings.ReplaceAll(task, "<br/>", ""), "\n"},
		{"mixed line breaks", strings.ReplaceAll(task, "<br/>📌", "📌"), "\n\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			level := &encounterLevel{LevelID: 1, Number: 1, Name: "Пример"}
			level.Tasks = append(level.Tasks, struct{ TaskText string }{tt.input})
			s := EncounterSnapshot{link: base, Event: new(0), Level: level}
			want := "Уровень 1. Пример\n\n" + first + tt.imageGap + second + "\n\n" + notes
			if got := s.Question(); got != want {
				t.Errorf("Question() = %q, want %q", got, want)
			}
		})
	}
}

func TestEncounterAddress(t *testing.T) {
	for _, tt := range []struct {
		name, input, domain, id string
		ok                      bool
	}{
		{"domain", "Demo.en.cx", "demo.en.cx", "", true},
		{"game link", "https://demo.en.cx/GameEngines/Encounter/Play/42?json=1", "demo.en.cx", "42", true},
		{"announcement", "https://demo.encounter.ru/GameDetails.aspx?gid=42", "demo.encounter.ru", "42", true},
		{"other host", "https://en.cx.example.org", "", "", false},
		{"not a game number", "https://demo.en.cx/GameEngines/Encounter/Play/x", "", "", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			domain, id, ok := EncounterAddress(tt.input)
			if domain != tt.domain || id != tt.id || ok != tt.ok {
				t.Errorf("EncounterAddress(%q) = %q, %q, %v", tt.input, domain, id, ok)
			}
		})
	}
}

// encounterSignIn is the form returned by the Play endpoint in place
// of JSON after the session expires, including when the HTTP status is 200.
const encounterSignIn = `<html><form action="Login.aspx"><input name="txtLogin"><input name="txtPassword"></form></html>`

func TestEncounterHTMLSession(t *testing.T) {
	for _, tt := range []struct {
		name         string
		expireOnPost bool
	}{
		{"read renews once", false}, {"submission never replays", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var reads, posts, logins atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.URL.Path == "/login/signin":
					logins.Add(1)
					io.WriteString(w, `{"Error":0}`)
				case r.Method == http.MethodGet:
					n := reads.Add(1)
					if n == 1 && !tt.expireOnPost {
						io.WriteString(w, encounterSignIn)
					} else {
						io.WriteString(w, encounterBoard)
					}
				default:
					posts.Add(1)
					io.WriteString(w, encounterSignIn)
				}
			}))
			defer srv.Close()
			e := encounter{client: srv.Client(), base: srv.URL, link: srv.URL + "/play", authorized: true}
			if tt.expireOnPost {
				result := e.Submit(t.Context(), Answer{Code: "Code", Explicit: true})
				if result.Accepted || posts.Load() != 1 || logins.Load() != 0 {
					t.Fatalf("submission = %+v, attempts = %d, logins = %d", result, posts.Load(), logins.Load())
				}
			}
			if _, err := e.loadLevel(t.Context()); err != nil {
				t.Fatal(err)
			}
			if reads.Load() != 2 || logins.Load() != 1 {
				t.Errorf("reads = %d, logins = %d, want 2 and 1", reads.Load(), logins.Load())
			}
		})
	}
}
