package game

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/meltyshev/make-noise-bot/internal/store"
)

// prequelPayload is the prequel code board as served: an unquoted id
// attribute, a hazard wrapped in <span>, and a literal null where a hazard
// should be.
const prequelPayload = `<html><strong id=orang>Код сложности:<br>Игра: 1.1, <span>2</span>, null<br>Бонус: 3.3<br></strong></html>`

func TestPrequelSectors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(prequelPayload))
	}))
	defer srv.Close()

	engine := newPrequel(prequelGame(store.DozorClassicPrequel), testEnv(srv))
	snap, err := engine.Load(t.Context())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	// Prequels report a constant level 0.
	if level := snap.LevelNumber(); level == nil || *level != 0 {
		t.Errorf("LevelNumber = %v, want 0", level)
	}

	sectors := snap.Sectors()
	if len(sectors) != 2 {
		t.Fatalf("Sectors = %d, want 2", len(sectors))
	}
	// Prequel sector names stay raw: no trimming, no capitalization.
	if sectors[0].Name != "Игра" || sectors[1].Name != "Бонус" {
		t.Errorf("sector names = (%q, %q), want the game and bonus sectors", sectors[0].Name, sectors[1].Name)
	}
	// One shared counter across all prequel sectors.
	if sectors[0].Codes[2].Number != 3 || sectors[1].Codes[0].Number != 4 {
		t.Errorf("numbering = %+v %+v, want one counter shared across the sectors", sectors[0].Codes, sectors[1].Codes)
	}
	if sectors[0].Codes[1].Label != "2" || !sectors[0].Codes[1].Entered {
		t.Errorf("entered code = %+v, want the <span> hazard marked entered", sectors[0].Codes[1])
	}
	if sectors[0].Codes[2].Label != "N" {
		t.Errorf("null hazard = %+v, want it rendered as N", sectors[0].Codes[2])
	}
}

func TestPrequelSubmit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.PostForm.Get("action") != "prequel_code_new" || r.PostForm.Get("league") != "1" || r.PostForm.Get("game") != "42" {
			t.Errorf("form = %v, want the prequel game id and league", r.PostForm)
		}
		w.Header().Set("Location", "?err=54")
		w.WriteHeader(http.StatusFound)
	}))
	defer srv.Close()

	engine := newPrequel(prequelGame(store.DozorLitePrequel), testEnv(srv))
	result := engine.Submit(t.Context(), Answer{Code: "code", Explicit: true})
	if !result.Accepted || result.StatusCode != 54 {
		t.Fatalf("result = %+v, want accepted status 54", result)
	}
}

func TestPrequelLinks(t *testing.T) {
	env := DefaultEnv()

	lite := newPrequel(prequelGame(store.DozorLitePrequel), env)
	if lite.Link() != "https://lite.dzzzr.ru/e-burg/?league=1" {
		t.Errorf("lite prequel link = %q, want the league page on the lite host", lite.Link())
	}

	classic := newPrequel(prequelGame(store.DozorClassicPrequel), env)
	if classic.Link() != "https://classic.dzzzr.ru/e-burg/?section=anons&league=1" {
		t.Errorf("classic prequel link = %q, want the anons section on the classic host", classic.Link())
	}
}
