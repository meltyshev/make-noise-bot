package bot

import (
	"fmt"
	"html"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/go-telegram/bot/models"
	"golang.org/x/text/width"

	"github.com/meltyshev/make-noise-bot/internal/game"
	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

// showBoard answers "?" with the sector board and progress.
func (a *App) showBoard(c *Ctx) {
	if !c.IsAllowedSilent() {
		return
	}

	g, active := a.store.Game()
	if !active {
		return
	}
	engine := game.New(g, a.env)
	if engine == nil {
		return
	}

	snap, err := engine.Load(c.ctx)
	if err != nil {
		a.log.Warn("engine load failed", "error", err)
		c.Reply(texts.EngineLoadFailed)
		return
	}

	var messages []string
	if sectors := snap.Sectors(); sectors != nil {
		var sectorBlocks []string
		for _, sector := range sectors {
			sectorBlocks = append(sectorBlocks, formatSector(sector))
		}
		messages = append(messages, strings.Join(sectorBlocks, "\n\n"))
	}
	if progress := snap.Progress(); progress != "" {
		messages = append(messages, progress)
	}

	menu := levelBonuses(g.Engine, snap, nil)
	if len(messages) == 0 && len(menu.items) == 0 {
		c.Reply(texts.BoardEmpty)
		return
	}
	var markup models.ReplyMarkup
	var buttons []models.InlineKeyboardButton
	if len(menu.items) > 0 {
		buttons = append(buttons, bonusButton(g.RunID, menu.level, "open", 0, menu.title))
	}
	if len(messages) == 0 {
		messages = append(messages, menu.title)
	} else if g.Engine == store.Encounter {
		if lines := strings.SplitN(messages[0], "\n", boardRows+1); len(lines) > boardRows {
			messages[0] = strings.Join(lines[:boardRows], "\n") + "\n..."
			buttons = append(buttons, models.InlineKeyboardButton{Text: texts.ButtonAllSectors, URL: engine.Link()})
		}
	}
	if len(buttons) > 0 {
		markup = &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{buttons}}
	}
	c.replyHTML("<pre>"+html.EscapeString(strings.Join(messages, "\n\n"))+"</pre>", c.replyParams(), markup)
}

const boardRows = 24

// formatSector keeps short labels in two columns; long sector names get a row each.
func formatSector(sector game.Sector) string {
	if sector.NamedCodes && slices.ContainsFunc(sector.Codes, func(c game.SectorCode) bool { return utf8.RuneCountInString(c.Label) > 2 }) {
		lines := []string{sector.Name + ":"}
		for _, code := range sector.Codes {
			mark := ""
			if code.Entered {
				mark = texts.SectorCodeEntered
			}
			prefix := fmt.Sprintf("%3d) %-2s ", code.Number, mark)
			lines = append(lines, prefix+boardLabel(code.Label, 28-len(prefix)))
		}
		return strings.Join(lines, "\n")
	}

	const cellFormat = "%3s %-2s %-2s"

	cell := func(code game.SectorCode) []any {
		entered := ""
		if code.Entered {
			entered = texts.SectorCodeEntered
		}
		return []any{fmt.Sprintf("%d)", code.Number), code.Label, entered}
	}

	codes := sector.Codes
	balance := len(codes) % 2
	perColumn := len(codes) / 2

	column1 := codes[:perColumn]
	column2 := codes[perColumn+balance:]

	lines := []string{sector.Name + ":"}
	for i := range column1 {
		args := append(cell(column1[i]), cell(column2[i])...)
		lines = append(lines, fmt.Sprintf(cellFormat+"   "+cellFormat, args...))
	}
	if balance == 1 {
		lines = append(lines, fmt.Sprintf(cellFormat, cell(codes[perColumn])...))
	}

	return strings.Join(lines, "\n")
}

// boardLabel budgets monospace cells, including full-width sector names.
func boardLabel(label string, budget int) string {
	cells := 0
	cut := 0
	for i, r := range label {
		cells++
		switch width.LookupRune(r).Kind() {
		case width.EastAsianWide, width.EastAsianFullwidth:
			cells++
		}
		if cells <= budget-3 {
			cut = i + utf8.RuneLen(r)
		}
		if cells > budget {
			return label[:cut] + "..."
		}
	}
	return label
}
