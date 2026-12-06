# Contributor guide

Make Noise Bot is a Telegram bot for Encounter and Dozor city quest games.
It runs as a single binary, polls Telegram and stores its configuration and
state in JSON files.

## Development commands

Use Go 1.26 or later. Format the code with `gofmt` and run the test suite
with the race detector. The bot uses background goroutines.

```sh
gofmt -w .
go build .
go test -race ./...
golangci-lint run
```

Install the linter version used by CI. Its checks are in [.golangci.yml].

```sh
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2
```

## Repository layout

| Path                  | Role                                             |
| --------------------- | ------------------------------------------------ |
| `main.go`             | Flags, startup and signal handling               |
| `internal/bot`        | Telegram dispatch, commands, menus and callbacks |
| `internal/game`       | Encounter and Dozor clients and protocol parsers |
| `internal/updater`    | Game polling, level detection and broadcasts     |
| `internal/store`      | In-memory state and persistence                  |
| `internal/migrations` | Numbered conversions of raw state JSON           |
| `internal/jsonfile`   | JSON reads and atomic writes                     |
| `internal/htmltext`   | HTML conversion, splitting and coordinate links  |
| `internal/tgsend`     | Telegram HTML delivery and fallbacks             |
| `internal/texts`      | User-facing strings                              |
| `internal/geo`        | Coordinate parsing and map services              |
| `internal/config`     | Configuration and the first-run wizard           |
| `internal/secret`     | Secret redaction in errors and logs              |
| `internal/words`      | Embedded dictionaries                            |
| `internal/avatar`     | PNG avatar generation                            |

Keep package dependencies acyclic. `main` wires the bot together. `bot` and
`updater` use the engine clients, the store and the Telegram sender. Keep
Telegram dispatch and game polling out of the packages they depend on.

## Project rules

- Use ASCII punctuation in code, comments and documentation. Russian content
  in `internal/texts` is the exception.
- Keep user-facing strings in `internal/texts`. Engine status tables belong
  in `internal/game` beside the codes they describe.
- Base design decisions on the Go implementation. Keep the README link to
  the Python implementation on the `v1` branch for users.
- The module has four direct dependencies. Add one only for a clear need.
- Only the maintainer commits and pushes changes.

## Comments

Give every package a package comment. Document contracts that callers in
other packages rely on, such as `game.Engine`, `game.Snapshot`,
`Store.View`, `Store.Update`, `Store.UpdateGame`, `secret.Redact` and
message splitting in `tgsend`.

Explain protocol quirks, thresholds and ordering when their purpose is hard
to infer from the code. Omit comments on obvious constructors and accessors.
Start a declaration comment with the identifier name and use full sentences
ending in periods. One or two lines usually suffice. End-of-line comments
may be fragments.

```go
// levelTask fingerprints the task text and code layout. Entered codes,
// timers and hints can change while the team is on the same level.
func levelTask(snap game.Snapshot) string
```

## Naming

Use `MixedCaps` and preserve initialisms such as `chatID` and `URL`. Omit
`Get` on getters and avoid repeating the package name in an identifier.
Use short receivers of one or two letters and the same receiver name for
every method of a type.

Give regular expression variables a `Re` suffix and group them in one `var`
block at the top of the file. Keep built-in names such as `new`, `max`,
`close` and `len` available.

## Errors and logging

Use `errors.New` for static errors. When wrapping an error, name the
operation and put `%w` last, as in `fmt.Errorf("open state: %w", err)`.
Use lowercase messages without trailing punctuation or a "failed" suffix.
Return `error` last. Handle each error once by returning it or logging it.

Use the comma-ok form for type assertions. When a lookup can miss, return
an `ok bool` so callers can distinguish a miss from a valid zero value.

Use `log/slog` and inject a `*slog.Logger` in a field named `log`. Write
static lowercase log messages such as `"engine load failed"` and
`"bot started"`. Use snake_case keys and put errors under `"error"`.

Route failures that need the maintainer's attention through `App.reportError`.
It logs the error and messages the admin at most once every 30 seconds. Use
`log.Warn` for routine failures such as an engine timeout or a send to one
chat. Use the same log level for the same class of failure.

## Context and concurrency

Pass `ctx` first to functions that perform request-scoped I/O. Both `Ctx`
and `cb` carry the Telegram handler's context. The updater and conversation
janitor must stop when the context is cancelled.

Access state through `Store.View` and `Store.Update`. Use `Store.UpdateRun`
for asynchronous results tied to a game run. Callbacks run under the store
mutex. Keep references local to the callback and return copies from getters.

## Telegram

- Begin callback data with a namespace and keep it within 64 bytes. The
  namespaces are `perm`, `cfg`, `ch`, `gc`, `gs`, `cs`, `res`, `gm` and
  `bonus`. The updater and bot share the allow-codes and stop-game actions
  from `internal/texts`.
- Show a selected menu option with `mark()`, which prefixes a checkmark.
  Use it in the engine and code-format pickers. Open configuration menus
  only in private chats.
- Send HTML through `tgsend`. It splits at 4000 UTF-16 units, balances tags
  across parts and handles rejected markup by trying an escaped code block,
  then plain text. Never send HTML directly with `SendMessage`.
- Use `?` for the board and `!` or `.` to bypass format matching. Encounter
  preserves the case of explicit answers. Use `&` for an Encounter bonus or
  a Dozor spoiler, and `$` for a pinned Dozor Classic level.

## Engines

Encounter is the default on first use and after resetting the game
configuration. Its client reads Play JSON and binds each submission to the
current level. The remaining picker entries, in order, are Dozor Lite,
Dozor Classic, Dozor Lite Prequel and Dozor Classic Prequel.

Keep the protocol parsers separate. Dozor Lite uses HTML markers, Dozor
Classic reads JSON that can have malformed wrappers, and the two prequels
share an HTML board and form. Every client sends at most one answer per
player input.

Cover parser changes with an inline fixture that reproduces the engine's
response structure using synthetic game data. Add one line explaining the
protocol detail the fixture exercises.

## State and migrations

Write `state.json` and `config.json` through `internal/jsonfile`. It creates
a temporary file with mode `0600` and renames it over the destination.

When renaming, removing or reinterpreting a persisted field of `store.Data`,
add a numbered `000N_name.go` file in `internal/migrations`. Register the
next schema version in `init()` and operate on raw `map[string]any`.
Registration sets the current version. An additive `omitempty` field needs
no migration when its zero value already handles a missing key.

Each migration must be idempotent on its own and preserve fields it does
not understand. Test replay independently of the version check in `Apply`.

## Tests

Write white-box tests in the package under test. Use the standard library
for assertions, temporary files and local HTTP servers. Avoid `testify`,
`go-cmp`, mocking frameworks and `t.Parallel()`.

Use `t.Run` for table tests. Name fields `name`, the inputs, `want` and
`wantOK` as applicable. Report failures as `Func(input) = got, want want`.
Call `t.Helper()` in helpers that can fail on the caller's behalf. Use
`t.Context()` and `t.TempDir()`.

Exercise HTTP clients with `httptest.NewServer` or its TLS variant. Check
requests in the handler. Serve Play JSON for Encounter and a 302 redirect
with `?err=NN` for Dozor submission statuses.

## Commits

Keep each commit to one concern. Use `feat:`, `fix:`, `ref:`, `docs:`,
`test:` or `ci:` followed by a capitalized imperative subject, as in
`feat: Send spoiler codes with the & prefix`.

## Further reading

- Read the [architecture guide] for dispatch, engine protocols and storage.
- Read the [style guide] for the reasoning behind the code conventions.
- Read the [testing guide] for fixtures and test patterns.

[.golangci.yml]: .golangci.yml
[architecture guide]: docs/architecture.md
[style guide]: docs/style.md
[testing guide]: docs/testing.md
