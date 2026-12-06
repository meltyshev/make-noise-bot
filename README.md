# Make Noise Bot

Make Noise Bot is a Telegram bot for [Encounter] and [Dozor] city quest games.
It announces new levels with "АП!", sends tasks, hints, bonuses and spoilers
to team chats, and submits players' codes to the selected engine. It runs as a
single binary, polls Telegram and stores its configuration and state in two
JSON files.

> The Python/Heroku implementation is available on the [`v1` branch][v1].

## Quick start

1. Download the binary for your operating system from [Releases], or
   [build it from source](#building).
2. Create a Telegram bot with [@BotFather][botfather] and copy its token.
3. Run `./make-noise-bot` in the directory where you want to keep its data.
   On first launch the bot asks for the token, validates it and writes
   `config.json`.

   ```text
   Файл конфигурации не найден - настроим бота.
   Создайте бота у @BotFather в Telegram и получите токен.

   Вставьте токен бота: <paste>
   Готово, это @your_bot. Конфигурация сохранена в config.json.
   Теперь отправьте боту /start - первый написавший станет админом.
   ```

4. Send `/start` in a private chat with the bot to claim the admin role.

### Non-interactive setup

To skip the wizard and assign the admin role at startup, pass the bot token
and the admin's Telegram user ID.

```sh
./make-noise-bot --token 123456:ABC-DEF --admin-id 111111
```

`--token` creates a missing configuration. With an existing configuration,
the bot uses the saved token. `--admin-id` also lets you change the saved
admin ID. Use `--config PATH` to select a configuration file or `--version`
to print the binary version and exit.

### Docker

Docker Compose stores the bot's files in `./data`. Start the interactive
setup in the foreground.

```sh
docker compose run --rm make-noise-bot
```

After the wizard saves the configuration, stop the foreground bot with
`Ctrl+C` and start the service in the background.

```sh
docker compose up -d
```

## Playing a game

Send `/permission` in each playing chat and have the admin grant access.
As a manager, open `/gameconfig` in a private chat and select the engine.
Encounter is the default on first use and after **Сбросить**. Encounter and
Dozor each keep their own credentials and code formats.

| Engine                | Game settings                                     |
| --------------------- | ------------------------------------------------- |
| Encounter             | Login, password, link (or domain and game number) |
| Dozor Lite            | City and PIN                                      |
| Dozor Classic         | City, login and password                          |
| Dozor Lite Prequel    | City, login, password, game number and league     |
| Dozor Classic Prequel | City, login, password, game number and league     |

Use `/game` to start the game and get its link. Use it again to stop the
game. In Dozor Lite, if the game page has no current level, the bot adds
"Жду появления уровня." below the link.

Encounter supports games with one current level, which the server selects.
Assault mode is unsupported. While the team is waiting for admission
or for the game to start, `?` and `/question` show the reason. Subscribed
chats receive the first level when it opens.

### Entering codes

Use `!код` or `.код` to submit an answer regardless of its format. Encounter
preserves the case of explicit answers. Use `&код` for an Encounter bonus or
a Dozor spoiler. Both Dozor prequels send `&код` through their ordinary code
field. On Dozor Classic, `$код` targets the level selected with `/pinlevel`.

The code format determines which ordinary chat messages become attempts.
Encounter defaults to **Только ручной ввод**. Dozor defaults to **DR**, which
accepts `др12`, `dr12` and `--12`. **Слово + число** accepts a word followed
immediately by digits, such as `солнце123`. Changing the format also updates
a running game in the same engine family.

Enable `/bruteforce` to submit ordinary messages from that chat regardless
of their format. In this mode the bot replies only to accepted codes.
Encounter levels with an attempt limit still require `!` or `.` for main
answers. If the level changes before submission, enter the answer for the new
level. Each input sends at most one answer to the engine.

A manager can pause all submissions with `/restrict` and resume them with
the same command or the **Разрешить ввод кодов** button on a new level.
During a pause, enabling brute force or trying a code in that mode shows
**Приём кодов приостановлен.**

### Board and subscriptions

Send `?` to open the board. On Encounter the footer shows sectors taken out
of those required, bonuses taken out of the total and elapsed level time when
available. A single-answer level starts at `0/1`. On a large board,
**Все сектора** opens the engine page.

Use **Бонусы** on Encounter or **Спойлеры** on Dozor Lite and Dozor Classic
to read individual entries and return to the level task. Coordinates in
tasks, notes and hints link to the map service selected in `/config`. The
choices are Яндекс.Карты, Google Maps, 2ГИС and OpenStreetMap.

As a manager, use `/subscribe` in a chat to choose its updates for the
running game. Use `/gameconfig` to set subscriptions for future games. Full
subscriptions include the texts. **Только события** shows the headings.
Hints and openings from the same update arrive together. Four or more newly
opened bonuses or spoilers appear as a count. Their texts remain on the board.

## Commands

- **Players.** Use `/question` for the level task, `/link` for the game URL
  and `/rating` for player scores. Players can toggle `/bruteforce` in an
  allowed private chat. A manager can also toggle it in an allowed group.
- **Managers.** Use `/game`, `/gameconfig`, `/subscribe` and `/restrict` to
  manage play. Use `/pinlevel` and `/unpinlevel` on Dozor Classic.
  `/clearrating` resets player scores and `/avatar` generates team avatars.
- **Admin.** Manage access with `/allow`, `/forbid`, `/chats` and `/drop`.
  Use `/write` to send a message. Open `/config` to choose managers, set the
  map service and toggle leave mode.
- **Utilities.** Word and code tools include `/morse`, `/anagram`, `/mask`,
  `/intersection`, `/letterstonumbers`, `/numberstoletters` and
  `/coordinates`. The anagram and mask dictionaries are embedded. Use
  `/chatid` and `/userid` to see Telegram IDs, `/help` to list commands and
  `/cancel` to cancel a pending command.
- **Other commands.** `/start` greets the player after setup. `/top`,
  `/maxwell` and `/romka` are Easter eggs. The last two pick a random phrase.

## Configuration

The wizard writes `config.json` with file permissions `0600`. This example
includes the optional `debug` setting.

```json
{
  "token": "123456:ABC-DEF",
  "admin_id": 111111,
  "update_interval_seconds": 5,
  "state_path": "state.json",
  "debug": false
}
```

- `update_interval_seconds` sets the polling interval during a game. The
  default is 5 seconds.
- `state_path` selects the file for chats, permissions, ratings and games.
  When omitted, it defaults to `state.json` next to the configuration file.
  A configured relative path is relative to the working directory.
- `debug` saves raw engine responses for diagnostics in `debug/` next to the
  state file. The `--debug` flag also enables these dumps.

## Building

Use Go 1.26 or later. Run the tests with the race detector because the bot
handles Telegram updates and polls the game in separate goroutines.

```sh
go build .
go test -race ./...
golangci-lint run
```

The [contributor guide] gives the linter installation command. Releases use
GoReleaser on `v*` tags and build with `CGO_ENABLED=0`. Set `GOOS` and
`GOARCH` to cross-compile locally. The [architecture guide] describes the
engine protocols, session handling and notifications.

## License

The project uses the [MIT license][license]. The [asset notice][notice]
lists the embedded font and dictionaries and their licenses.

[encounter]: https://en.cx
[dozor]: https://dzzzr.ru
[v1]: https://github.com/meltyshev/make-noise-bot/tree/v1
[releases]: https://github.com/meltyshev/make-noise-bot/releases
[botfather]: https://t.me/BotFather
[contributor guide]:
  https://github.com/meltyshev/make-noise-bot/blob/main/AGENTS.md
[architecture guide]:
  https://github.com/meltyshev/make-noise-bot/blob/main/docs/architecture.md
[license]: LICENSE
[notice]: NOTICE
