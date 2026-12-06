package game

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// litePayload mimics the lite.dzzzr.ru page: marker comments, a progress
// line, a single-line sector block with a "nonstandard" sector, hints, and
// bonus levels that must be cut off.
const litePayload = `<html>
<!--levelNumberBegin-->7<!--levelNumberEnd-->
<!--levelTextBegin-->Вопрос <b>тут</b><!--levelTextEnd-->
(Всего - 10, для прохождения достаточно любых 8, принято - 3)
<!--timeOnLevelBegin 3725 timeOnLevelEnd-->
<strong>Коды сложности</strong><br> основные коды: 1, <font>2</font>, null<br>бонусные коды: <br />(1.1) первый<br />(2) второй<br></div>
<!--LevelClue1Text-->Подсказка один<!--LevelClue1TextEnd-->
<!--LevelClue2Text-->Подсказка <b>два</b><!--LevelClue2TextEnd-->
<!--BonusLevels-->
<!--levelNumberBegin-->999<!--levelNumberEnd-->
</html>`

func TestLiteLoadAndSnapshot(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/e-burg/go/" || r.URL.Query().Get("pin") != "pin-1" {
			t.Errorf("request = %s, want /e-burg/go/ with the pin", r.URL)
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(litePayload))
	}))
	defer srv.Close()

	engine := newLite(liteGame(), testEnv(srv))
	snap, err := engine.Load(t.Context())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	// The second levelNumber sits below the BonusLevels cut and must be
	// invisible.
	if level := snap.LevelNumber(); level == nil || *level != 7 {
		t.Errorf("LevelNumber = %v, want 7", level)
	}
	if got, want := snap.Question(), "Вопрос <b>тут</b>"; got != want {
		t.Errorf("Question = %q, want %q", got, want)
	}
	// 3725 seconds = 01:02:05; 8 codes are enough out of 10.
	if got, want := snap.Progress(), "3/8 01:02:05"; got != want {
		t.Errorf("Progress = %q, want %q", got, want)
	}

	if hints := snap.Notices(); len(hints) != 2 || hints[0] != hintNotice(1, "Подсказка один") || hints[1] != hintNotice(2, "Подсказка <b>два</b>") {
		t.Errorf("Notices() = %+v, want both hints in page order", hints)
	}

	sectors := snap.Sectors()
	if len(sectors) != 2 {
		t.Fatalf("Sectors = %d, want 2", len(sectors))
	}

	main := sectors[0]
	if main.Name != "Основные коды" || len(main.Codes) != 3 {
		t.Fatalf("main sector = %+v, want \"Основные коды\" with 3 codes", main)
	}
	// Lite hazards keep the colon part; only null becomes N.
	if main.Codes[0].Label != "1" || main.Codes[1].Label != "2" || !main.Codes[1].Entered || main.Codes[2].Label != "N" {
		t.Errorf("main codes = %+v, want hazards 1, 2 (entered) and N", main.Codes)
	}

	bonus := sectors[1]
	if bonus.Name != "Бонусные коды" || len(bonus.Codes) != 2 {
		t.Fatalf("bonus sector = %+v, want \"Бонусные коды\" with 2 codes", bonus)
	}
	// The nonstandard sector lists hazards in parentheses.
	if bonus.Codes[0].Label != "1.1" || bonus.Codes[1].Label != "2" {
		t.Errorf("bonus codes = %+v, want hazards 1.1 and 2", bonus.Codes)
	}
	if bonus.Codes[0].Number != 1 || bonus.Codes[1].Number != 2 {
		t.Errorf("bonus numbering = %+v, want the codes numbered 1 and 2", bonus.Codes)
	}
}

// Lite spoiler blocks can have unquoted attributes and raw line breaks.
const (
	liteOpenSpoiler = `<!--levelTextBegin--><p>Задание</p><div class=spoiler><strong>Примечания к заданию</strong>: ` +
		`<!--taskNotes--><p>ФО: слово</p><!--taskNotesEnd--></div><br/><!--levelTextEnd-->` +
		`<div style='font-size:120%;'><div class=spoiler><div class=title style='padding-left:0'>Спойлер</div>` +
		`<p>12.345678, 23.456789</p>` + "\n" + `<p><img src="http://images.example.com/x.png" alt="" /></p></div></div>` +
		`<!--bonusCodeCount 1--><!--mainCodeCount 6-->`

	liteClosedSpoiler = `<!--levelTextEnd--><p>В этом задании есть спойлер № 1. Чтобы увидеть его введите специальный код.` +
		`<form  method=post data-ajax='false'><input type=hidden name=action value=spoilerCode>` +
		`<input type=text size=30 placeholder='код спойлера' id=spoilerCode name=spoilerCode>` +
		`<input id=spoilerCodeBtn type=submit value='показать спойлер'></form></p><!--bonusCodeCount 1-->`
	// One spoiler already open and one still closed on the same page: the open
	// block carries no number, so numbering comes from the order on the page.
	liteMixedSpoilers = `<!--levelTextEnd-->` +
		`<div style='font-size:120%;'><div class=spoiler><div class=title>Спойлер</div><p>первый</p></div></div>` +
		`<p>В этом задании есть спойлер № 2. Чтобы увидеть его введите специальный код.<form></form></p>` +
		`<!--bonusCodeCount 1-->`

	// A level with no spoiler at all: the area between the markers is empty.
	liteNoSpoilers = `<!--levelTextEnd--><!--bonusCodeCount 1--><!--mainCodeCount 6-->`

	// Closed and open blocks share the same class and title; the unlock
	// field is present only while the spoiler is closed.
	liteClosedSpoilerBlock = `<div class="spoiler"><div class="title">Спойлер №1</div>` +
		`<p>Чтобы открыть спойлер, введите специальный код.</p><form method="post" data-ajax="false">` +
		`<input type="hidden" name="action" value="spoilerCode"><input type="hidden" name="pin" value="pin-1">` +
		`<input type="hidden" name="nomessage" value=""><input type="text" name="spoilerCode">` +
		`<input type="submit" value="Открыть спойлер"></form></div>`
	liteOpenSpoilerBlock = `<div class="spoiler"><div class="title">Спойлер №1</div>` +
		`<p>12.345678, 23.456789</p>` + "\n" +
		`<p><img src="../../uploaded/x.png" alt="" /></p>` + "\n" +
		`<p><img src="../../uploaded/y.jpg" alt="" /></p></div>`
)

func TestLiteSpoilerOpen(t *testing.T) {
	snap := &liteSnapshot{link: "https://example.com/city/go/", data: liteOpenSpoiler}

	spoilers := snap.spoilers()
	if len(spoilers) != 1 {
		t.Fatalf("spoilers = %d, want 1", len(spoilers))
	}
	if !spoilers[0].Open || spoilers[0].Number != 1 {
		t.Errorf("spoiler = %+v, want open number 1", spoilers[0])
	}
	if !strings.Contains(spoilers[0].Text, "12.345678, 23.456789") {
		t.Errorf("spoiler text = %q, want the coordinates kept", spoilers[0].Text)
	}
	if !strings.Contains(spoilers[0].Text, "x.png") {
		t.Errorf("spoiler text = %q, want the image link kept", spoilers[0].Text)
	}
	// The notes carry their own spoiler class inside the level text.
	if strings.Contains(spoilers[0].Text, "Примечания") {
		t.Errorf("spoiler text = %q, want the task notes left out", spoilers[0].Text)
	}
	if strings.Contains(spoilers[0].Text, "Спойлер") {
		t.Errorf("spoiler text = %q, want the title left out", spoilers[0].Text)
	}
}

func TestLiteSpoilerClosed(t *testing.T) {
	snap := &liteSnapshot{link: "https://example.com/city/go/", data: liteClosedSpoiler}

	spoilers := snap.spoilers()
	if len(spoilers) != 1 {
		t.Fatalf("spoilers = %d, want 1", len(spoilers))
	}
	if spoilers[0].Open || spoilers[0].Number != 1 || spoilers[0].Text != "" {
		t.Errorf("spoiler = %+v, want closed number 1 without text", spoilers[0])
	}
}

func TestLiteSpoilersMixed(t *testing.T) {
	spoilers := (&liteSnapshot{link: "https://example.com/city/go/", data: liteMixedSpoilers}).spoilers()
	if len(spoilers) != 2 {
		t.Fatalf("spoilers = %+v, want 2", spoilers)
	}
	if !spoilers[0].Open || spoilers[0].Number != 1 || spoilers[0].Text != "первый" {
		t.Errorf("first spoiler = %+v, want open number 1 reading \"первый\"", spoilers[0])
	}
	if spoilers[1].Open || spoilers[1].Number != 2 {
		t.Errorf("second spoiler = %+v, want closed number 2", spoilers[1])
	}
}

func TestLiteSpoilerBlocks(t *testing.T) {
	open := spoiler{
		Number: 1,
		Open:   true,
		Text: "12.345678, 23.456789\n\n" +
			"https://example.com/uploaded/x.png\n\n" +
			"https://example.com/uploaded/y.jpg",
	}
	tests := []struct {
		name string
		body string
		want []spoiler
	}{
		{name: "closed block", body: liteClosedSpoilerBlock, want: []spoiler{{Number: 1}}},
		{name: "closed block with unquoted attributes", body: strings.ReplaceAll(liteClosedSpoilerBlock, `"`, ""), want: []spoiler{{Number: 1}}},
		{name: "closed block with single quoted attributes", body: strings.ReplaceAll(liteClosedSpoilerBlock, `"`, "'"), want: []spoiler{{Number: 1}}},
		{name: "open block", body: liteOpenSpoilerBlock, want: []spoiler{open}},
		{
			name: "open block and closed second block",
			body: liteOpenSpoilerBlock + strings.ReplaceAll(liteClosedSpoilerBlock, "№1", "№2"),
			want: []spoiler{open, {Number: 2}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			snap := &liteSnapshot{
				link: "https://example.com/city/go/",
				data: "<!--levelTextEnd-->" + tt.body + "<!--bonusCodeCount 0-->",
			}
			got := snap.spoilers()
			if !slices.Equal(got, tt.want) {
				t.Errorf("spoilers() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLiteWithoutSpoilers(t *testing.T) {
	if spoilers := (&liteSnapshot{data: liteNoSpoilers}).spoilers(); len(spoilers) != 0 {
		t.Errorf("spoilers = %+v, want none", spoilers)
	}
}

func TestLiteSubmitMultipart(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "multipart/form-data") {
			t.Errorf("content type = %q, want multipart", ct)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("ParseMultipartForm = %v, want no error", err)
			return
		}
		if got := r.FormValue("cod"); got != "\xe4\xf01" {
			t.Errorf("cod = %q, want windows-1251 bytes", got)
		}
		w.Header().Set("Location", "?err=17")
		w.WriteHeader(http.StatusFound)
	}))
	defer srv.Close()

	engine := newLite(liteGame(), testEnv(srv))
	result := engine.Submit(t.Context(), Answer{Code: "др1", Explicit: true})
	if !result.Accepted || result.StatusCode != 17 {
		t.Fatalf("result = %+v, want accepted status 17", result)
	}
}

func TestLiteSubmitSpoiler(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("ParseMultipartForm = %v, want no error", err)
			return
		}

		// The spoiler form differs from the level one by these two fields.
		if got := r.FormValue("action"); got != "spoilerCode" {
			t.Errorf("action = %q, want spoilerCode", got)
		}
		if got := r.FormValue("spoilerCode"); got != "\xee\xf2\xe2\xe5\xf2" {
			t.Errorf("spoilerCode = %q, want windows-1251 bytes", got)
		}
		if got := r.FormValue("cod"); got != "" {
			t.Errorf("level field = %q, want it absent from a spoiler submission", got)
		}

		w.Header().Set("Location", "?err=41")
		w.WriteHeader(http.StatusFound)
	}))
	defer srv.Close()

	engine := newLite(liteGame(), testEnv(srv))
	result := engine.Submit(t.Context(), Answer{Code: "ответ", Bonus: true})
	if result.Accepted || result.StatusCode != 41 {
		t.Fatalf("result = %+v, want the rejection status 41", result)
	}
}

func TestLiteLoadDecodesWindows1251(t *testing.T) {
	// The real site serves windows-1251; the body must be transcoded.
	raw := []byte("<!--levelTextBegin-->\xcf\xf0\xe8\xe2\xe5\xf2<!--levelTextEnd-->")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=windows-1251")
		w.Write(raw)
	}))
	defer srv.Close()

	engine := newLite(liteGame(), testEnv(srv))
	snap, err := engine.Load(t.Context())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got := snap.Question(); got != "Привет" {
		t.Errorf("Question = %q, want Привет", got)
	}
}

func TestLiteLoadRejectsRedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", "/somewhere")
		w.WriteHeader(http.StatusFound)
		io.WriteString(w, "redirecting")
	}))
	defer srv.Close()

	engine := newLite(liteGame(), testEnv(srv))
	if _, err := engine.Load(t.Context()); err == nil {
		t.Fatal("Load should fail on a redirect answer")
	}
}
