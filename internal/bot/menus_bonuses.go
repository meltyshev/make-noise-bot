package bot

import (
	"cmp"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strconv"

	"github.com/go-telegram/bot/models"

	"github.com/meltyshev/make-noise-bot/internal/game"
	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
	"github.com/meltyshev/make-noise-bot/internal/tgsend"
)

const bonusPageSize = 8

// bonusRunKey leaves room for two 19-digit IDs within Telegram's 64-byte limit.
func bonusRunKey(runID string) string {
	if len(runID) <= 12 {
		return runID
	}
	sum := sha256.Sum256([]byte(runID))
	return base64.RawURLEncoding.EncodeToString(sum[:9])
}

func bonusButton(runID, level, action string, n int, label string) models.InlineKeyboardButton {
	return btn(label, fmt.Sprintf("bonus:%s:%s:%s:%d", bonusRunKey(runID), level, action, n))
}

type bonusMenu struct {
	level, title, back, empty string
	items                     []game.Bonus
}

func levelBonuses(name store.EngineName, snap game.Snapshot, selected *int) bonusMenu {
	key, items := snap.Bonuses(selected)
	menu := bonusMenu{level: key, items: items}
	if name == store.Encounter {
		menu.title, menu.back, menu.empty = texts.BonusesTitle, texts.ButtonBackToBonuses, texts.BonusesEmpty
	} else {
		menu.title, menu.back, menu.empty = texts.SpoilersTitle, texts.ButtonBackToSpoilers, texts.SpoilersEmpty
	}
	return menu
}

func (a *App) bonusCallback(c *cb, args []string) {
	chat, allowed := a.store.Chat(c.chatID)
	if !allowed || chat.Permission != store.PermissionAllowed {
		c.answer(texts.NoAccess)
		return
	}
	g, ok := a.store.Game()
	if len(args) != 4 || !ok || (args[0] != g.RunID && args[0] != bonusRunKey(g.RunID)) {
		c.answer(texts.AlreadyProcessed)
		return
	}
	n, err := strconv.Atoi(args[3])
	if err != nil || n < 0 {
		c.answer(texts.AlreadyProcessed)
		return
	}
	e := game.New(g, a.env)
	if e == nil {
		c.answer(texts.GameNotRunning)
		return
	}
	s, err := e.Load(c.ctx)
	if err != nil {
		a.log.Warn("engine load failed", "error", err)
		c.answer(texts.EngineLoadFailed)
		return
	}
	// The task follows the team through a level change. Bonus IDs belong to one level.
	if args[2] == "level" {
		c.answer("")
		a.sendHTML(c.ctx, tgsend.Message{ChatID: c.chatID, Text: cmp.Or(s.Question(), texts.QuestionEmpty)})
		return
	}
	var selected *int
	if args[2] == "show" {
		selected = &n
	}
	menu := levelBonuses(g.Engine, s, selected)
	if s.LevelNumber() == nil || menu.level != args[1] {
		c.answer(texts.BoardExpired)
		return
	}
	bonuses := menu.items
	level := bonusButton(g.RunID, menu.level, "level", 0, texts.ButtonShowLevel)
	switch args[2] {
	case "page", "open":
		if n >= len(bonuses) {
			c.answer(menu.empty)
			return
		}
		end := n + min(bonusPageSize, len(bonuses)-n)
		var rows [][]models.InlineKeyboardButton
		for _, b := range bonuses[n:end] {
			rows = append(rows, btnRow(bonusButton(g.RunID, menu.level, "show", b.ID, mark(b.Open, b.Label))))
		}
		var nav []models.InlineKeyboardButton
		if n > 0 {
			nav = append(nav, bonusButton(g.RunID, menu.level, "page", max(0, n-bonusPageSize), texts.ButtonPrevious))
		}
		if end < len(bonuses) {
			nav = append(nav, bonusButton(g.RunID, menu.level, "page", end, texts.ButtonNext))
		}
		if len(nav) > 0 {
			rows = append(rows, nav)
		}
		rows = append(rows, btnRow(level))
		c.answer("")
		if args[2] == "open" {
			if err := a.sendInline(c.ctx, c.chatID, menu.title, rows); err != nil {
				a.log.Warn("bonus menu failed", "error", err)
			}
		} else {
			c.edit(menu.title, rows)
		}
	case "show":
		for i, b := range bonuses {
			if b.ID != n {
				continue
			}
			c.answer("")
			page := i - i%bonusPageSize
			back := bonusButton(g.RunID, menu.level, "open", page, menu.back)
			rows := [][]models.InlineKeyboardButton{btnRow(back), btnRow(level)}
			a.sendHTML(c.ctx, tgsend.Message{
				ChatID: c.chatID,
				Text:   b.Details,
				Markup: &models.InlineKeyboardMarkup{InlineKeyboard: rows},
			})
			return
		}
		c.answer(texts.AlreadyProcessed)
	default:
		c.answer("")
	}
}
