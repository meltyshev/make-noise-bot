package game

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/net/html"

	"github.com/meltyshev/make-noise-bot/internal/secret"
	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

var encounterDomainRe = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.)*(?:en\.cx|encounter\.cx|encounter\.ru|en-world\.org)$`)

type encounter struct {
	mu         sync.Mutex
	runID      string
	base       string
	link       string
	login      string
	password   string
	client     *http.Client
	authorized bool
}

// EncounterAddress accepts either an Encounter hostname or the link a manager copied
// from the play page or game announcement.
func EncounterAddress(input string) (domain, id string, ok bool) {
	input = strings.TrimSpace(input)
	if !strings.Contains(input, "://") {
		input = "https://" + input
	}
	u, err := url.Parse(input)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return "", "", false
	}
	domain = strings.ToLower(u.Host)
	if !encounterDomainRe.MatchString(domain) {
		return "", "", false
	}
	path := strings.Trim(strings.ToLower(u.Path), "/")
	switch {
	case path == "":
		return domain, "", true
	case path == "gamedetails.aspx":
		id = u.Query().Get("gid")
	case strings.HasPrefix(path, "gameengines/encounter/play/"):
		id = strings.TrimPrefix(path, "gameengines/encounter/play/")
	default:
		return "", "", false
	}
	n, err := strconv.Atoi(id)
	if err != nil || n <= 0 {
		return "", "", false
	}
	return domain, strconv.Itoa(n), true
}

func startEncounter(ctx context.Context, g *store.Game, en store.EncounterConfig, env *Env) (string, error) {
	domain := strings.ToLower(strings.TrimSpace(en.Domain))
	id, err := strconv.Atoi(en.GameID)
	if !encounterDomainRe.MatchString(domain) || err != nil || id < 1 || en.Login == "" || en.Password == "" {
		return "", errors.New("invalid encounter settings")
	}
	g.Domain, g.GameID, g.Login, g.Password = domain, strconv.Itoa(id), en.Login, en.Password
	client := env.encounterClient(*g)
	s, err := client.loadLevel(ctx)
	if err != nil {
		return "", err
	}
	g.LevelID = s.ID()
	for _, item := range s.Notices() {
		g.SeenUpdates = append(g.SeenUpdates, item.Key)
	}
	if reason := s.WaitingReason(); reason != "" {
		return reason + " " + texts.WaitingForLevel, nil
	}
	return "", nil
}

// encounterClient keeps the cookie jar for one game across polls and code entries.
// A restored game signs in on its first request.
func (e *Env) encounterClient(g store.Game) *encounter {
	e.encounterMu.Lock()
	defer e.encounterMu.Unlock()
	if e.encounter != nil && e.encounter.runID == g.RunID {
		return e.encounter
	}
	jar, _ := cookiejar.New(nil)
	client := *e.HTTP
	client.Jar = jar
	base := "https://" + g.Domain
	e.encounter = &encounter{
		runID:    g.RunID,
		base:     base,
		link:     base + "/GameEngines/Encounter/Play/" + g.GameID,
		login:    g.Login,
		password: g.Password,
		client:   &client,
	}
	return e.encounter
}

func (e *encounter) Link() string { return e.link }

func (e *encounter) request(ctx context.Context, address string, form url.Values, dst any) error {
	method := http.MethodGet
	if form != nil {
		method = http.MethodPost
	}
	req, err := http.NewRequestWithContext(ctx, method, address+"?json=1", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return secret.StripURL(err)
	}
	raw, err := readBody(resp)
	if err != nil {
		return err
	}
	if resp.StatusCode == http.StatusUnauthorized || (resp.StatusCode == http.StatusFound && strings.Contains(strings.ToLower(resp.Header.Get("Location")), "login")) {
		return errEncounterAuth
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("encounter: HTTP %d", resp.StatusCode)
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		if encounterLoginForm(raw) {
			return errEncounterAuth
		}
		return err
	}
	return nil
}

// encounterLoginForm distinguishes the Encounter sign-in form served with HTTP 200
// from maintenance pages, which should not trigger another login.
func encounterLoginForm(raw []byte) bool {
	page := bytes.TrimSpace(raw)
	if len(page) == 0 || page[0] != '<' {
		return false
	}
	z := html.NewTokenizer(bytes.NewReader(page))
	for {
		switch z.Next() {
		case html.ErrorToken:
			return false
		case html.StartTagToken:
			tag, attrs := z.TagName()
			if !bytes.EqualFold(tag, []byte("form")) {
				continue
			}
			for attrs {
				var key, value []byte
				key, value, attrs = z.TagAttr()
				if string(key) != "action" {
					continue
				}
				target, err := url.Parse(string(value))
				if err == nil && (strings.EqualFold(target.Path, "login.aspx") || strings.EqualFold(target.Path, "/login.aspx") || strings.EqualFold(target.Path, "/login/signin")) {
					return true
				}
			}
		}
	}
}

var errEncounterAuth = errors.New("encounter session expired")
var ErrEncounterStorm = errors.New("unsupported encounter assault sequence")

func (e *encounter) signin(ctx context.Context) error {
	var result struct{ Error *int }
	if err := e.request(ctx, e.base+"/login/signin", url.Values{"Login": {e.login}, "Password": {e.password}}, &result); err != nil {
		return err
	}
	if result.Error == nil {
		return errors.New("missing encounter login status")
	}
	if *result.Error != 0 {
		return fmt.Errorf("encounter login: status %d", *result.Error)
	}
	e.authorized = true
	return nil
}

func (e *encounter) play(ctx context.Context, form url.Values) (*EncounterSnapshot, error) {
	s := &EncounterSnapshot{link: e.link}
	if err := e.request(ctx, e.link, form, s); err != nil {
		return nil, err
	}
	if s.Event == nil {
		return nil, errors.New("missing encounter event")
	}
	if *s.Event == 4 {
		return nil, errEncounterAuth
	}
	if s.LevelSequence == 3 {
		return nil, ErrEncounterStorm
	}
	switch *s.Event {
	case 0:
		if s.Level == nil || s.Level.LevelID <= 0 || s.Level.Number <= 0 {
			return nil, errors.New("missing encounter level")
		}
	case 6, 17, 16, 18, 19, 20, 21, 22:
	default:
		if s.WaitingReason() == "" {
			return nil, fmt.Errorf("encounter event %d", *s.Event)
		}
	}
	return s, nil
}

func (e *encounter) read(ctx context.Context) (*EncounterSnapshot, error) {
	if !e.authorized {
		if err := e.signin(ctx); err != nil {
			return nil, err
		}
	}
	s, err := e.play(ctx, nil)
	if errors.Is(err, errEncounterAuth) {
		e.authorized = false
		if err := e.signin(ctx); err != nil {
			return nil, err
		}
		s, err = e.play(ctx, nil)
	}
	if err == nil && s.transition() {
		return nil, errors.New("encounter level changing")
	}
	return s, err
}

func (e *encounter) loadLevel(ctx context.Context) (*EncounterSnapshot, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.read(ctx)
}

func (e *encounter) Load(ctx context.Context) (Snapshot, error) { return e.loadLevel(ctx) }

// Submit binds the answer to the level just read. Both snapshots belong to
// this single attempt. A failed POST is never retried.
func (e *encounter) Submit(ctx context.Context, answer Answer) AnswerResult {
	e.mu.Lock()
	defer e.mu.Unlock()
	before, err := e.read(ctx)
	if err != nil {
		return encounterError(err)
	}
	if before.ID() == 0 {
		return AnswerResult{Message: before.Progress(), Before: before}
	}
	l := before.Level
	action := "LevelAction"
	switch {
	case l.IsPassed || l.Dismissed || (answer.LevelID != 0 && answer.LevelID != before.ID()):
		return AnswerResult{Message: texts.EncounterLevelChanged, Before: before}
	case answer.Bonus && len(l.Bonuses) == 0:
		return AnswerResult{Message: texts.BonusesEmpty, Before: before}
	case answer.Bonus:
		action = "BonusAction"
	case l.HasAnswerBlockRule && l.BlockDuration > 0:
		return AnswerResult{Message: texts.EncounterTimeout, Before: before}
	case l.HasAnswerBlockRule && !answer.Explicit:
		return AnswerResult{Message: texts.EncounterExplicitCodeRequired, Before: before}
	}
	after, err := e.play(ctx, url.Values{"LevelId": {strconv.Itoa(l.LevelID)}, "LevelNumber": {strconv.Itoa(l.Number)}, action + ".answer": {answer.Code}})
	if err != nil {
		if errors.Is(err, errEncounterAuth) {
			e.authorized = false
		}
		result := encounterError(err)
		result.Before = before
		return result
	}
	result := after.result(before, answer.Code, action)
	result.Before = before
	if !after.transition() {
		result.After = after
		if result.Accepted && before.ID() == after.ID() {
			result.OpenedBonuses = after.matches(answer.Code, false)
		}
	}
	return result
}

func encounterError(err error) AnswerResult {
	message := texts.EncounterResultUnknown
	var n net.Error
	if errors.As(err, &n) && n.Timeout() {
		message = texts.EncounterTimeout
	}
	if errors.Is(err, ErrEncounterStorm) {
		message = texts.EncounterStormUnsupported
	}
	return AnswerResult{Message: message}
}
