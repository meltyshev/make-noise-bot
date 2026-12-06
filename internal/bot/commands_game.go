package bot

import (
	"errors"
	"fmt"
	"html"
	"strconv"
	"strings"

	"github.com/go-telegram/bot/models"

	"github.com/meltyshev/make-noise-bot/internal/game"
	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

func cmdGame() *Command {
	return &Command{
		Name: "game",
		Init: func(c *Ctx, _ string) {
			if !c.IsManager() {
				return
			}

			if engine := c.app.engine(); engine != nil {
				if err := c.app.store.Update(func(d *store.Data) { d.Game = nil }); err != nil {
					c.app.reportError(err)
					return
				}
				c.Reply(texts.GameOver)
				return
			}

			cfg := c.app.store.GameConfig()
			newGame, waiting, err := game.Start(c.ctx, cfg, c.app.env)
			if err != nil {
				c.app.log.Warn("game start failed", "error", err)
				if errors.Is(err, game.ErrEncounterStorm) {
					c.Reply(texts.EncounterStormUnsupported)
				} else {
					c.Reply(texts.GameCannotStart)
				}
				return
			}
			reply := game.New(*newGame, c.app.env).Link()
			if err := c.app.store.Update(func(d *store.Data) { d.Game = newGame }); err != nil {
				c.app.reportError(err)
				return
			}
			if waiting != "" {
				reply += "\n\n" + waiting
			}
			c.Reply(reply)
		},
	}
}

func cmdSubscribe() *Command {
	return &Command{
		Name: "subscribe",
		Init: func(c *Ctx, _ string) {
			if !c.IsManager() {
				return
			}
			if _, ok := c.app.store.Game(); !ok {
				c.Reply(texts.GameNotRunning)
				return
			}

			c.ReplyMenu(func(d *store.Data) (string, [][]models.InlineKeyboardButton) {
				return renderSubscriptionDetail(d, true, c.ChatID(), true)
			})
		},
	}
}

func cmdQuestion() *Command {
	return &Command{
		Name:        "question",
		Description: texts.DescQuestion,
		Init: func(c *Ctx, _ string) {
			if !c.EnsureAllowed() {
				return
			}

			engine := c.app.engine()
			if engine == nil {
				c.Reply(texts.GameNotRunning)
				return
			}

			snap, err := engine.Load(c.ctx)
			if err != nil {
				c.app.log.Warn("engine load failed", "error", err)
				c.Reply(texts.EngineLoadFailed)
				return
			}
			if question := snap.Question(); question != "" {
				c.ReplyHTML(question)
			} else {
				c.Reply(texts.QuestionEmpty)
			}
		},
	}
}

func cmdLink() *Command {
	return &Command{
		Name:        "link",
		Description: texts.DescLink,
		Init: func(c *Ctx, _ string) {
			if !c.EnsureAllowed() {
				return
			}
			if engine := c.app.engine(); engine != nil {
				c.Reply(engine.Link())
			} else {
				c.Reply(texts.GameNotRunning)
			}
		},
	}
}

func cmdRestrict() *Command {
	return &Command{
		Name: "restrict",
		Init: func(c *Ctx, _ string) {
			if !c.IsManager() {
				return
			}
			if _, ok := c.app.store.Game(); !ok {
				c.Reply(texts.GameNotRunning)
				return
			}

			restricted := false
			err := c.app.store.UpdateGame(func(g *store.Game) {
				g.Restricted = !g.Restricted
				restricted = g.Restricted
			})
			if err != nil {
				c.app.reportError(err)
				return
			}

			if restricted {
				c.Reply(texts.RestrictOn)
			} else {
				c.Reply(texts.RestrictOff)
			}
		},
	}
}

func cmdBruteForce() *Command {
	return &Command{
		Name: "bruteforce",
		Init: func(c *Ctx, _ string) {
			if !c.EnsureAllowed() {
				return
			}
			if c.ChatType() != string(models.ChatTypePrivate) && !c.IsManager() {
				return
			}

			var enabled, restricted bool
			err := c.app.store.Update(func(d *store.Data) {
				if chat, ok := d.Chats[c.ChatID()]; ok {
					chat.BruteForce = !chat.BruteForce
					enabled = chat.BruteForce
				}
				restricted = d.Game != nil && d.Game.Restricted
			})
			if err != nil {
				c.app.reportError(err)
				return
			}

			if !enabled {
				c.Reply(texts.BruteForceOff)
				return
			}
			reply := texts.BruteForceOn
			if restricted {
				reply += "\n" + texts.RestrictOn
			}
			c.Reply(reply)
		},
	}
}

func cmdPinLevel() *Command {
	apply := func(c *Ctx, input string) {
		level, err := strconv.Atoi(input)
		if err != nil || level < 0 {
			c.Reply(texts.PinLevelRequired)
			return
		}
		if !c.app.canPinLevel() {
			c.Reply(texts.GameNotRunning)
			return
		}

		if err := c.app.store.UpdateGame(func(g *store.Game) { g.PinnedLevel = &level }); err != nil {
			c.app.reportError(err)
			return
		}
		c.Reply(texts.Done)
	}

	return &Command{
		Name: "pinlevel",
		Init: func(c *Ctx, args string) {
			if !c.IsManager() {
				return
			}
			if !c.app.canPinLevel() {
				c.Reply(texts.GameNotRunning)
				return
			}
			if args != "" {
				c.DelConv()
				apply(c, args)
				return
			}
			c.SetConv("pinlevel")
			c.Reply(texts.PinLevelAsk)
		},
		Handle: func(c *Ctx, _ any) {
			c.DelConv()
			apply(c, c.Text())
		},
	}
}

func cmdUnpinLevel() *Command {
	return &Command{
		Name: "unpinlevel",
		Init: func(c *Ctx, _ string) {
			if !c.IsManager() {
				return
			}
			if !c.app.canPinLevel() {
				c.Reply(texts.GameNotRunning)
				return
			}
			if err := c.app.store.UpdateGame(func(g *store.Game) { g.PinnedLevel = nil }); err != nil {
				c.app.reportError(err)
				return
			}
			c.Reply(texts.Done)
		},
	}
}

func cmdRating() *Command {
	return &Command{
		Name:        "rating",
		Description: texts.DescRating,
		Init: func(c *Ctx, _ string) {
			players := c.app.store.Rating()
			if len(players) == 0 {
				c.Reply(texts.RatingEmpty)
				return
			}

			var lines []string
			for i, player := range players {
				lines = append(lines, fmt.Sprintf("%3s %-2d %s", fmt.Sprintf("%d)", i+1), player.Total, player.Name))
			}
			c.ReplyHTML("<pre>" + html.EscapeString(strings.Join(lines, "\n")) + "</pre>")
		},
	}
}

func cmdClearRating() *Command {
	return &Command{
		Name: "clearrating",
		Init: func(c *Ctx, _ string) {
			if !c.IsManager() {
				return
			}
			err := c.app.store.Update(func(d *store.Data) { d.Players = map[int64]*store.Player{} })
			if err != nil {
				c.app.reportError(err)
				return
			}
			c.Reply(texts.RatingCleared)
		},
	}
}
