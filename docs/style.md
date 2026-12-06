# Code style

The [contributor guide] defines the project rules. This guide explains how
they apply to package boundaries, errors and code review.

## Comments

A comment should answer a question a reader cannot resolve from the
signature and the next few lines. Callers of `game.Engine` need to know that
one input can submit at most one answer. A reader of `Ctx.Text()` can see
how it works from the method itself.

Give each package a package comment. For a declaration, start with the
identifier name, write in full sentences and end with a period. Document
cross-package contracts and explain details such as an unexpected engine
response, a threshold or a required order of operations. The linter checks
package comments and leaves the choice of declaration comments to the author.

## Errors and logging

Wrap an error where the caller needs context. For example, `open state`
identifies the startup operation, and `%w` preserves the underlying error
for `errors.Is` and `errors.As`. A wrapper that only repeats the error
adds little to the log.

Handle an error at the point that can act on it. Return it to the caller
when that caller will report it. In Telegram handlers, `App.reportError`
logs failures that need the maintainer's attention. The updater receives
the same function during setup. Error messages to the admin are redacted,
truncated and limited to one every 30 seconds.

Log routine failures, such as a timeout while loading a level, at warning
level. Keep the message static and log values in structured fields so the
same class of failure can be found across packages.

## Package boundaries

- **Engine interfaces.** `game.Engine` and `game.Snapshot` belong in `game`.
  They define the common operations that the bot and updater need from
  Encounter and the four Dozor clients. Returning a client as `game.Engine`
  already checks at compile time that it implements the interface.
- **Engine parsers.** Keep separate parsers for Encounter Play JSON, Dozor
  Lite HTML, Dozor Classic JSON and the shared prequel board. Share helpers
  where the wire formats agree. Keep the per-engine status messages with
  their numeric codes so a reader can check both halves of a mapping.
- **Store and Telegram clients.** Use the concrete `*store.Store` and
  `*tgbot.Bot` types. Tests can use a temporary state file and a local
  Telegram server. Callers of the store receive copies because its data is
  protected by a mutex. Elsewhere, copy a slice or map when its owner or
  lifetime requires it.
- **Callback data.** Treat a callback string as a wire format. Telegram can
  deliver a button click long after the message was sent. Keep the action
  stable when changing its label or its position in a menu.

## Tests

Use the standard library for assertions and keep tests in the package under
test so they can exercise parsers and render functions directly. This keeps
test-only dependencies and exported helpers out of the module.

Run tests sequentially. Some cases intentionally share a local server or
advance the same game across polls. The [testing guide] shows fixtures,
table tests and HTTP assertions.

## Linting and formatting

[.golangci.yml] defines the CI checks. `gofmt` handles Go formatting and
`goimports` handles import groups. Use ordinary Go names for package
variables without a leading underscore. Break long expressions at logical
boundaries. Code review covers line length, function size and complexity.

`revive` covers naming and package comments. `gocritic` checks for
correctness and performance issues. The configuration disables its
`hugeParam` and `rangeValCopy` checks because engine clients deliberately
receive `store.Game` and `store.GameConfig` by value.

Review `modernize` suggestions in context. A standard operation such as
`slices.Contains` or `strings.Cut` can express the intent of a manual
loop more clearly. Check names and readability after using
`golangci-lint run --fix`.

A `//nolint` directive must name the linter and explain the exception.
`nolintlint` enforces both parts. If a check conflicts with a project
convention throughout the codebase, document the reason in the linter
configuration.

## Go style references

- [Go Code Review Comments]
- [Effective Go]
- [Go Doc Comments]
- [Google Go Style Guide]
- [Uber Go Style Guide]

[contributor guide]: ../AGENTS.md
[testing guide]: testing.md
[.golangci.yml]: ../.golangci.yml
[Go Code Review Comments]: https://go.dev/wiki/CodeReviewComments
[Effective Go]: https://go.dev/doc/effective_go
[Go Doc Comments]: https://go.dev/doc/comment
[Google Go Style Guide]: https://google.github.io/styleguide/go/
[Uber Go Style Guide]: https://github.com/uber-go/guide/blob/master/style.md
