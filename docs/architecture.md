# Architecture

The bot has two long-running loops. One receives Telegram updates and handles
player input. The other polls the active game and broadcasts changes. They
share engine clients, the state store and the Telegram sender.

## Startup

1. `main` loads `config.json`. If the file is missing, it creates one using
   `--token` or the interactive wizard.
2. `migrations.Apply` brings `state.json` to the current schema. `store.Open`
   then loads it into memory.
3. `bot.New` wires the store, engine clients, updater and command handlers.
4. `App.Run` identifies the bot and publishes its command menu. It starts
   the updater and the conversation janitor, then polls Telegram. `SIGINT`
   and `SIGTERM` cancel the shared context.

## Telegram updates

`App.onUpdate` in the [dispatcher] receives updates one at a time.
`WithNotAsyncHandlers` keeps Telegram handlers from submitting two players'
codes concurrently. Dispatch follows this order.

1. Route callback queries by the namespace in `callback_data`.
2. If the admin role is vacant, the first `/start` in a private chat claims
   it. The bot ignores other messages until the role is filled.
3. Look up slash commands in `App.commands`. Discard unknown commands so a
   typo cannot become a game answer.
4. If the user has an open conversation in this chat, give the message to
   the command's `Handle` function. Conversations expire after an hour.
5. In leave mode, leave a group when an unhandled text message arrives.
6. Show the board for `?`. For other text in an allowed chat, use
   `game.ParseAnswer` to apply the chat's input mode and the engine's code
   rules. Pass a matching answer to `Updater.Submit`.

`Ctx` carries the context, message and reply helpers for a Telegram message.
Its counterpart for a callback query is `cb`, which acknowledges the click
and edits the menu. Both can read the application state.

A command's `Init` function receives its arguments. A command that needs
more input can open a conversation. For example, `/mask ко_ка` runs
immediately, while `/mask` asks for the pattern and `Handle` receives it.
Commands with a description appear in `/help` and the Telegram command menu.

## Game updates

`Updater.Run` polls every 5 seconds by default. Ticks run sequentially and
skip the engine request when there is no active game or no subscribed chat.
Each poll compares the snapshot with the last saved observation for that run.
The updater saves changes before sending notifications, so a failed Telegram
delivery does not repeat the broadcast on the next poll.

### Encounter

Encounter identifies a level by its ID. The updater serializes polls and
submissions so the snapshots from before and after an answer are processed
in order. It tracks hints, organizer messages and opened bonuses within the
level.

When a player's answer opens a bonus, the player gets the details in the
direct reply. Other subscribed chats get the bonus through their normal
subscription. Bonuses already open when the team enters a level remain
available on the board.

### Dozor

Dozor clients return a status on submission. The next poll supplies the
board. The updater checks whether the level number changed, the task
fingerprint changed or the timer dropped back into the first 120 seconds.
At least two of these signals must agree before it announces a new level.
The fingerprint covers the task text and code layout.

A change to the level number alone is silent. A task edit alone sends the
revised task to full subscriptions and a change notice to events-only
subscriptions. The updater also tracks the latest published hint number and
the opened spoiler numbers for the level.

### Notifications

Both engine families group new hints and openings from one observation.
Full subscriptions receive the texts and events-only subscriptions receive
the headings. Four or more newly opened bonuses or spoilers appear as a
count. Players can read individual entries from the `?` board.

## Engine protocols

`game.New` selects an `Engine` for the stored game. `Engine.Load` returns a
`Snapshot` with the task, level number, sectors, progress, bonuses, notices
and timer when available. `Engine.Submit` sends at most one answer per input.

| Engine                | Level data        | Answer submission              |
| --------------------- | ----------------- | ------------------------------ |
| Encounter             | Play JSON         | Main or bonus form             |
| Dozor Lite            | HTML markers      | Multipart code or spoiler form |
| Dozor Classic         | Level API JSON    | Main, pinned or spoiler form   |
| Dozor Lite Prequel    | Lite HTML board   | Shared prequel form            |
| Dozor Classic Prequel | Announcement HTML | Shared prequel form            |

Encounter signs in on the first read after a restart. A sign-in form can
arrive with HTTP 200 when a session expires. The client can renew the
session and retry the read once. Before posting an answer it reads the level
and binds the form to that level's ID and number.

Dozor reads pages as Windows-1251 when the server omits the charset. The
answer status comes from `err` in a 302 redirect. Dozor Classic can renew
its session and retry a level read once. After a code POST, Dozor Classic
and both prequels can renew the session for the next input if the server
returns HTTP 200 or 401.

## Message delivery

Organizer content can contain incomplete HTML. `internal/htmltext` converts
it to the tags Telegram accepts and preserves source line breaks in Encounter
tasks and bonus text. `internal/tgsend` adds coordinate links and splits long
HTML messages into parts of at most 4000 UTF-16 units, balancing tags across
parts. The reply reference goes on the first part and the buttons on the last.
If Telegram rejects the markup, the sender tries an escaped code block and
then plain text.

## State

`store.Data` holds chats, permissions, managers, saved user names, map and
leave-mode settings, player scores and game state. Settings for the next
game live in `game_config.encounter` and `game_config.dozor`. The active
game has its own credentials, formats, subscriptions and observation history.

`Store.View` and `Store.Update` run callbacks under the store mutex. Getters
return copies. An update becomes visible after the write succeeds.
`Store.UpdateRun` applies an observation or renewed session only if the
run ID still matches.

`internal/jsonfile` writes a temporary file and renames it over the
destination. Both configuration and state files use mode `0600`.

`internal/migrations` reads `schema_version` before the store opens. Each
numbered file registers a raw JSON conversion in `init()`. The runner
applies pending conversions in version order and replaces the file after
all of them succeed. A fresh file starts at the current version.

## Credentials and logs

Encounter signs in with a form and keeps its session cookies in memory.
Dozor Lite sends its PIN in the play URL. The Dozor Classic API takes a
password in the login URL and a session token in the level URL. The Telegram
bot token is part of the Bot API path.

`secret.StripURL` removes the request address from transport errors during
Telegram token validation, Encounter requests and Dozor requests with
credentials in the URL. The log handler redacts registered secrets, including
the bot token and Dozor Classic password when they meet the registration
threshold.

[dispatcher]: ../internal/bot/dispatch.go
