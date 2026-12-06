package game

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/meltyshev/make-noise-bot/internal/store"
)

var prequelSectorsRe = regexp.MustCompile(`<strong id=orang>Код сложности:(.*?)</strong>`)

// prequelStatuses is shared by both prequel engines, which differ only in
// their page URL.
var prequelStatuses = map[int]dozorStatus{
	52: {"⚠️ Код к приквелу не принят. Ваша команда уже отправила этот код к приквелу.", false},
	53: {"❌ Код к приквелу не принят. Вы ввели неверный код.", false},
	54: {"✅ Код к приквелу принят.", true},
	55: {"⚠️ Код к приквелу не принят. Закончилось отведенное время на прием кода.", false},
	56: {"⚠️ Код к приквелу не принят. Вы исчерпали попытки для ввода кода приквела.", false},
}

type prequel struct{ dozorSession }

func newPrequel(g store.Game, env *Env) *prequel {
	var link string
	if g.Engine == store.DozorLitePrequel {
		link = fmt.Sprintf("%s/%s/?league=%s", env.LiteBaseURL, g.City, g.League)
	} else {
		link = fmt.Sprintf("%s/%s/?section=anons&league=%s", env.ClassicBaseURL, g.City, g.League)
	}
	return &prequel{dozorSession{game: g, env: env, link: link}}
}

func (p *prequel) Submit(ctx context.Context, answer Answer) AnswerResult {
	form := url.Values{
		"action": {"prequel_code_new"},
		"league": {p.game.League},
		"game":   {p.game.GameID},
		"cod":    {encodeCP1251(answer.Code)},
	}

	return p.submitForm(ctx, form, "prequel-entcod", prequelStatuses)
}

func (p *prequel) Load(ctx context.Context) (Snapshot, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.link, nil)
	if err != nil {
		return nil, err
	}
	p.setHeaders(req)

	resp, err := p.env.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	raw, err := readBody(resp)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("prequel load: HTTP %d", resp.StatusCode)
	}

	return &prequelSnapshot{data: decodeBody(resp, raw)}, nil
}

type prequelSnapshot struct {
	data string
}

// LevelNumber is always 0: a prequel has one code board and no levels.
func (s *prequelSnapshot) LevelNumber() *int        { return new(0) }
func (s *prequelSnapshot) TimeOnLevel() (int, bool) { return 0, false }
func (s *prequelSnapshot) Progress() string         { return "" }
func (s *prequelSnapshot) Question() string         { return "" }
func (s *prequelSnapshot) Notices() []LevelNotice   { return nil }

func (s *prequelSnapshot) Bonuses(*int) (string, []Bonus) {
	return "", nil
}

func (s *prequelSnapshot) Sectors() []Sector {
	blockMatch := prequelSectorsRe.FindStringSubmatch(s.data)
	if blockMatch == nil {
		return nil
	}

	count := 0
	var sectors []Sector

	for _, row := range betweenRows(blockMatch[1], "<br>") {
		idx := strings.LastIndex(row, ": ")
		if idx < 0 {
			continue
		}

		codes := dozorCodes(row[idx+2:])
		numberCodes(codes, count)
		count += len(codes)
		sectors = append(sectors, Sector{Name: row[:idx], Codes: codes})
	}

	return sectors
}
