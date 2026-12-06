package game

import (
	"context"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/htmlindex"

	"github.com/meltyshev/make-noise-bot/internal/secret"
	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

type dozorStatus struct {
	message  string
	accepted bool
}

// dozorSession holds the shared login and form protocol of Classic and both prequels.
type dozorSession struct {
	game store.Game
	env  *Env
	link string
}

func (s *dozorSession) Link() string { return s.link }

func (s *dozorSession) relogin(ctx context.Context) bool {
	session, err := obtainClassicSession(ctx, s.env, s.game.City, s.game.Login, s.game.Password)
	if err != nil {
		return false
	}
	s.game.Session = session
	s.env.sessionUpdated(s.game.RunID, session)
	return true
}

func (s *dozorSession) setHeaders(req *http.Request) {
	req.Header.Set("Cookie", "dozorSiteSession="+s.game.Session)
	req.Header.Set("Referer", s.link)
	req.Header.Set("User-Agent", userAgent)
}

func (s *dozorSession) submitForm(ctx context.Context, form url.Values, kind string, statuses map[int]dozorStatus) AnswerResult {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.link, strings.NewReader(form.Encode()))
	if err != nil {
		return AnswerResult{Message: texts.EngineTimeout}
	}
	s.setHeaders(req)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	result, status := s.env.postDozor(req, kind, statuses)
	// A login page can replace the redirect even if the answer was counted.
	// Renew the session for the player's next input.
	if status == http.StatusOK || status == http.StatusUnauthorized {
		s.relogin(ctx)
	}
	return result
}

func (e *Env) postDozor(req *http.Request, kind string, statuses map[int]dozorStatus) (AnswerResult, int) {
	resp, err := e.HTTP.Do(req)
	if err != nil {
		return AnswerResult{Message: texts.EngineTimeout}, 0
	}
	raw, _ := readBody(resp)
	if resp.StatusCode != http.StatusFound {
		e.debug(kind, raw)
		return AnswerResult{Message: texts.EngineUnknownResponse}, resp.StatusCode
	}
	result := AnswerResult{Message: texts.EngineUnknownResponse}
	if location, err := url.Parse(resp.Header.Get("Location")); err == nil {
		if code, err := strconv.Atoi(location.Query().Get("err")); err == nil {
			result.StatusCode = code
			if status, ok := statuses[code]; ok {
				result.Message, result.Accepted = status.message, status.accepted
			}
		}
	}
	return result, resp.StatusCode
}

// obtainClassicSession is also used by the prequel engines. The API wants an
// empty basic auth header.
func obtainClassicSession(ctx context.Context, env *Env, city, login, password string) (string, error) {
	// The password travels in the query string, so it has to be registered
	// before the first request that can fail with the URL in the error.
	secret.Register(password)

	loginURL := fmt.Sprintf("%s/%s/API/login.php?%s", env.ClassicBaseURL, city, url.Values{
		"login":    {login},
		"password": {password},
	}.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, loginURL, nil)
	if err != nil {
		return "", secret.StripURL(err)
	}
	req.SetBasicAuth("", "")
	req.Header.Set("User-Agent", userAgent)

	resp, err := env.HTTPFollow.Do(req)
	if err != nil {
		return "", secret.StripURL(err)
	}
	raw, err := readBody(resp)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("login: HTTP %d", resp.StatusCode)
	}

	var payload struct {
		Code      json.Number `json:"code"`
		UserToken string      `json:"userToken"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		env.debug("classic-login", raw)
		return "", fmt.Errorf("login: %w", err)
	}
	if code, ok := asInt(payload.Code); !ok || code != 2 {
		return "", fmt.Errorf("login: engine code %s", payload.Code)
	}
	return payload.UserToken, nil
}

// encodeCP1251 returns windows-1251 bytes in a string; unmappable runes are
// dropped.
func encodeCP1251(s string) string {
	out, err := charmap.Windows1251.NewEncoder().String(s)
	if err != nil {
		var b strings.Builder
		for _, r := range s {
			if enc, encErr := charmap.Windows1251.NewEncoder().String(string(r)); encErr == nil {
				b.WriteString(enc)
			}
		}
		return b.String()
	}
	return out
}

// decodeBody honors the Content-Type charset and defaults to windows-1251.
func decodeBody(resp *http.Response, raw []byte) string {
	if _, params, err := mime.ParseMediaType(resp.Header.Get("Content-Type")); err == nil {
		if name := params["charset"]; name != "" {
			if enc, err := htmlindex.Get(name); err == nil {
				if decoded, err := enc.NewDecoder().Bytes(raw); err == nil {
					return string(decoded)
				}
			}
		}
	}
	decoded, err := charmap.Windows1251.NewDecoder().Bytes(raw)
	if err != nil {
		return string(raw)
	}
	return string(decoded)
}
