// Package updater tracks the running game and broadcasts level changes and notices.
package updater

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/meltyshev/make-noise-bot/internal/game"
	"github.com/meltyshev/make-noise-bot/internal/geo"
	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
	"github.com/meltyshev/make-noise-bot/internal/tgsend"
)

type Updater struct {
	encounterMu sync.Mutex
	store       *store.Store
	env         *game.Env
	tg          *tgbot.Bot
	log         *slog.Logger
	interval    time.Duration
	report      func(error)
}

func New(st *store.Store, env *game.Env, tg *tgbot.Bot, logger *slog.Logger, interval time.Duration, report func(error)) *Updater {
	return &Updater{
		store:    st,
		env:      env,
		tg:       tg,
		log:      logger,
		interval: interval,
		report:   report,
	}
}

// Run polls until ctx is cancelled; ticks never overlap.
func (u *Updater) Run(ctx context.Context) {
	ticker := time.NewTicker(u.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			u.tick(ctx)
		}
	}
}

func (u *Updater) tick(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			u.report(fmt.Errorf("panic: %v\n%s", r, debug.Stack()))
		}
	}()

	g, ok := u.store.Game()
	if !ok || len(g.Subscriptions) == 0 {
		return
	}

	engine := game.New(g, u.env)
	if engine == nil {
		return
	}

	if g.Engine == store.Encounter {
		u.encounterMu.Lock()
		defer u.encounterMu.Unlock()
	}
	snap, err := engine.Load(ctx)
	if err != nil {
		u.log.Warn("engine load failed", "error", err)
		return
	}

	u.observe(ctx, g.RunID, snap, 0, nil)
}

// Submit keeps boards returned by an answer in order with polls. Dozor
// returns only a status, so its players can submit while a poll is running.
func (u *Updater) Submit(ctx context.Context, g store.Game, engine game.Engine, answer game.Answer, chatID int64) (game.AnswerResult, string) {
	if g.Engine == store.Encounter {
		u.encounterMu.Lock()
		defer u.encounterMu.Unlock()
	}
	result := engine.Submit(ctx, answer)
	if result.Before != nil {
		u.observe(ctx, g.RunID, result.Before, 0, nil)
	}
	if result.After == nil {
		return result, ""
	}
	return result, u.observe(ctx, g.RunID, result.After, chatID, result.OpenedBonuses)
}

func (u *Updater) announceLevel(ctx context.Context, g store.Game, question string) {
	var markup models.ReplyMarkup
	if g.Restricted {
		markup = buttonRow(texts.ButtonAllowCodes, texts.CallbackAllowCodes+":"+g.RunID)
	}
	u.announce(ctx, g.RunID, levelMessage(question), texts.LevelUp, markup)
}

// announce sends each chat the version it subscribed to: the full message,
// or the short notice for events-only chats.
func (u *Updater) announce(ctx context.Context, runID string, full, notice string, markup models.ReplyMarkup) {
	g, ok := u.store.Game()
	if !ok || g.RunID != runID {
		return
	}
	for _, sub := range g.Subscriptions {
		text := full
		if sub.EventsOnly {
			text = notice
		}
		if text == "" {
			continue
		}
		u.sendTo(ctx, g.RunID, sub.ChatID, text, markup)
	}
}

func levelMessage(question string) string {
	if question == "" {
		return texts.LevelUp
	}
	return texts.LevelUp + "\n\n" + question
}

func buttonRow(label, data string) models.ReplyMarkup {
	return &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{{
		{Text: label, CallbackData: data},
	}}}
}

func (u *Updater) sendTo(ctx context.Context, runID string, chatID int64, text string, markup models.ReplyMarkup) {
	err := tgsend.HTML(ctx, u.tg, tgsend.Message{
		ChatID:  chatID,
		Text:    text,
		MapLink: geo.Linker(u.store.MapService()),
		Markup:  markup,
	})

	// A chat that blocked the bot is unsubscribed automatically.
	if err != nil {
		if errors.Is(err, tgbot.ErrorForbidden) {
			u.unsubscribe(runID, chatID)
			return
		}
		u.log.Warn("broadcast failed", "chat_id", chatID, "error", err)
	}
}

func (u *Updater) unsubscribe(runID string, chatID int64) {
	err := u.store.UpdateRun(runID, func(g *store.Game) {
		g.Subscriptions = g.Subscriptions.Remove(chatID)
	})
	if err != nil {
		u.report(err)
		return
	}
	u.log.Info("unsubscribed blocked chat", "chat_id", chatID)
}
