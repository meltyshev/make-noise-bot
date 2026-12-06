package bot

import (
	"html"

	"github.com/go-telegram/bot/models"

	"github.com/meltyshev/make-noise-bot/internal/game"
	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

// submitAnswer treats every unclaimed text message in an allowed chat as a
// potential game code.
func (a *App) submitAnswer(c *Ctx) {
	chat, allowed := a.store.Chat(c.ChatID())
	if !allowed || chat.Permission != store.PermissionAllowed {
		return
	}

	g, ok := a.store.Game()
	if !ok {
		return
	}
	if g.Restricted {
		if chat.BruteForce {
			c.Reply(texts.RestrictOn)
		}
		return
	}

	engine := game.New(g, a.env)
	if engine == nil {
		return
	}

	answer, ok := game.ParseAnswer(c.Text(), g, chat.BruteForce)
	if !ok {
		return
	}
	result, details := a.updater.Submit(c.ctx, g, engine, answer, c.ChatID())
	if chat.BruteForce && !result.Accepted {
		return
	}
	if result.Accepted && answer.PinnedLevel == nil {
		if err := a.store.IncrementPlayer(c.UserID(), c.UserName()); err != nil {
			a.reportError(err)
		}
	}
	if details == "" {
		c.ReplyAlways(result.Message)
		return
	}
	c.replyHTML(html.EscapeString(result.Message)+"\n\n"+details, &models.ReplyParameters{MessageID: c.msg.ID}, nil)
}
