package game

import (
	"io"
	"net/http"
	"sync"
	"time"
)

const (
	// requestTimeout bounds how long one updater tick can block: ticks never
	// overlap, so a request without a deadline would stall the broadcast loop
	// for as long as the engine stays silent.
	requestTimeout = 22 * time.Second
	userAgent      = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_13_3) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/63.0.3239.132 Safari/537.36"
)

// Env carries the HTTP setup shared by the engines.
type Env struct {
	encounterMu    sync.Mutex
	encounter      *encounter
	LiteBaseURL    string
	ClassicBaseURL string

	// HTTP preserves redirects so Dozor submissions can read the status from
	// the Location header. HTTPFollow is used for Classic login and API reads.
	HTTP       *http.Client
	HTTPFollow *http.Client

	// Debug receives raw engine payloads that failed to parse.
	Debug func(kind string, body []byte)

	// OnSessionUpdate is called after an automatic re-login.
	OnSessionUpdate func(runID, session string)
}

func DefaultEnv() *Env {
	return &Env{
		LiteBaseURL:    "https://lite.dzzzr.ru",
		ClassicBaseURL: "https://classic.dzzzr.ru",
		HTTP: &http.Client{
			Timeout: requestTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		HTTPFollow: &http.Client{Timeout: requestTimeout},
	}
}

func (e *Env) debug(kind string, body []byte) {
	if e.Debug != nil {
		e.Debug(kind, body)
	}
}

func (e *Env) sessionUpdated(runID, session string) {
	if e.OnSessionUpdate != nil {
		e.OnSessionUpdate(runID, session)
	}
}

func readBody(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}
