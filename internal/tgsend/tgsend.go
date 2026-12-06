// Package tgsend delivers HTML messages: long texts are split into balanced
// parts, and markup Telegram rejects is resent as a code block.
package tgsend

import (
	"context"
	"errors"
	"html"
	"strings"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/meltyshev/make-noise-bot/internal/htmltext"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

// Limit is how much text goes into one message. Telegram allows 4096 UTF-16
// units; the margin covers the tags a split part has to reopen.
const Limit = 4000

type Message struct {
	ChatID  int64
	Text    string
	MapLink func(lat, lon float64) string
	Reply   *models.ReplyParameters
	Markup  models.ReplyMarkup
}

// HTML sends a converted fragment, linking coordinates and splitting
// anything over the length limit. The reply lands on the first part and the
// buttons on the last one.
func HTML(ctx context.Context, b *tgbot.Bot, msg Message) error {
	// The engine's own links are collected first, so the coordinate links
	// added below never become the preview.
	own := htmltext.Links(msg.Text)
	text := htmltext.LinkCoordinates(msg.Text, msg.MapLink)

	parts := htmltext.Split(text, Limit)
	for i, part := range parts {
		params := &tgbot.SendMessageParams{
			ChatID:             msg.ChatID,
			Text:               part,
			ParseMode:          models.ParseModeHTML,
			LinkPreviewOptions: preview(part, own),
		}
		if i == 0 {
			params.ReplyParameters = msg.Reply
		}
		if i == len(parts)-1 {
			params.ReplyMarkup = msg.Markup
		}

		if _, err := b.SendMessage(ctx, params); err != nil {
			if !errors.Is(err, tgbot.ErrorBadRequest) {
				return err
			}
			if err := sendUnparsed(ctx, b, msg.ChatID, part, params.ReplyMarkup); err != nil {
				return err
			}
		}
	}
	return nil
}

// preview points the link preview at the first of the engine's own links in
// the part, and turns it off when the part has none.
func preview(part string, own []string) *models.LinkPreviewOptions {
	plain := html.UnescapeString(part)
	for _, link := range own {
		if strings.Contains(plain, link) {
			target := link
			return &models.LinkPreviewOptions{URL: &target}
		}
	}

	disabled := true
	return &models.LinkPreviewOptions{IsDisabled: &disabled}
}

func sendUnparsed(ctx context.Context, b *tgbot.Bot, chatID int64, part string, markup models.ReplyMarkup) error {
	fallback := texts.HTMLFallback + "\n<pre>" + html.EscapeString(part) + "</pre>"
	pieces := htmltext.Split(fallback, Limit)
	for i, piece := range pieces {
		params := &tgbot.SendMessageParams{
			ChatID:    chatID,
			Text:      piece,
			ParseMode: models.ParseModeHTML,
		}
		if i == len(pieces)-1 {
			params.ReplyMarkup = markup
		}
		if _, err := b.SendMessage(ctx, params); err == nil {
			continue
		}
		params.ParseMode = ""
		params.Text = htmltext.StripTags(piece)
		if _, err := b.SendMessage(ctx, params); err != nil {
			if params.ReplyMarkup == nil || !errors.Is(err, tgbot.ErrorBadRequest) {
				return err
			}
			// Telegram can reject the keyboard itself. Still deliver the text.
			params.ReplyMarkup = nil
			if _, err := b.SendMessage(ctx, params); err != nil {
				return err
			}
		}
	}
	return nil
}
