package bot

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/go-telegram/bot/models"

	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

var gameConfigFields = map[string]string{
	"domain":       texts.GameConfigDomainAsk,
	"en_login":     texts.GameConfigLoginAsk,
	"en_password":  texts.GameConfigPasswordAsk,
	"en_game_id":   texts.GameConfigGameIDAsk,
	"city":         texts.GameConfigCityAsk,
	"login":        texts.GameConfigLoginAsk,
	"password":     texts.GameConfigPasswordAsk,
	"pincode":      texts.GameConfigPINAsk,
	"game_id":      texts.GameConfigGameIDAsk,
	"league":       texts.GameConfigLeagueAsk,
	"code_formats": texts.FormatsCustomAsk,
}

// gcField is the conversation state while the admin types a value for one
// game config field.
type gcField struct {
	Field  string
	ChatID int64
	MsgID  int
}

func renderGameConfigMenu(d *store.Data) (string, [][]models.InlineKeyboardButton) {
	cfg := d.GameConfig
	row := func(label, value, callback string) []models.InlineKeyboardButton {
		return btnRow(btn(fmt.Sprintf(label, cmp.Or(value, "-")), callback))
	}
	passwordLabel := func(password string) string {
		if password == "" || (cfg.Engine != store.Encounter && password == "-") {
			return "-"
		}
		return "***"
	}

	keyboard := [][]models.InlineKeyboardButton{
		row(texts.GameConfigEngineFmt, cfg.Engine.Label(), "gc:engine"),
	}
	if cfg.Engine == store.Encounter {
		en := cfg.Encounter
		keyboard = append(keyboard,
			row(texts.GameConfigDomainFmt, en.Domain, "gc:field:domain"),
			row(texts.GameConfigGameIDFmt, en.GameID, "gc:field:en_game_id"),
			row(texts.GameConfigLoginFmt, en.Login, "gc:field:en_login"),
			row(texts.GameConfigPasswordFmt, passwordLabel(en.Password), "gc:field:en_password"),
		)
	} else {
		keyboard = append(keyboard,
			row(texts.GameConfigCityFmt, cfg.Dozor.City, "gc:field:city"),
			row(texts.GameConfigLoginFmt, cfg.Dozor.Login, "gc:field:login"),
			row(texts.GameConfigPasswordFmt, passwordLabel(cfg.Dozor.Password), "gc:field:password"),
			row(texts.GameConfigPINFmt, cfg.Dozor.PIN, "gc:field:pincode"),
			row(texts.GameConfigGameIDFmt, cfg.Dozor.GameID, "gc:field:game_id"),
			row(texts.GameConfigLeagueFmt, cfg.Dozor.League, "gc:field:league"),
		)
	}
	keyboard = append(keyboard,
		row(texts.GameConfigFormatsFmt, formatsLabel(cfg.Formats()), "gc:fmt"),
		btnRow(btn(fmt.Sprintf(texts.GameConfigSubscribersCountFmt, len(cfg.Subscriptions)), "cs:list")),
	)
	if d.Game != nil {
		keyboard = append(keyboard, btnRow(
			btn(fmt.Sprintf(texts.GameSubscribersCountFmt, len(d.Game.Subscriptions)), "gs:list"),
		))
	}
	keyboard = append(keyboard, btnRow(btn(texts.ButtonReset, "gc:reset"), btn(texts.ButtonClose, "gc:close")))
	return texts.SettingsTitle, keyboard
}

func renderFormatsMenu(d *store.Data) (string, [][]models.InlineKeyboardButton) {
	var keyboard [][]models.InlineKeyboardButton
	formats := d.GameConfig.Formats()
	keyboard = append(keyboard, btnRow(btn(mark(len(formats) == 0, texts.PresetManualOnly), "gc:fmtoff")))
	for _, preset := range formatPresets {
		active := formatsEqual(formats, preset.Formats)
		keyboard = append(keyboard, btnRow(
			btn(mark(active, preset.Label), "gc:fmtp:"+preset.ID),
		))
	}
	keyboard = append(keyboard,
		btnRow(btn(texts.ButtonCustomFormats, "gc:fmtm")),
		btnRow(btn(texts.ButtonBack, "gc:menu")),
	)
	return texts.FormatsTitle, keyboard
}

func renderEngineChoice(d *store.Data) (string, [][]models.InlineKeyboardButton) {
	var keyboard [][]models.InlineKeyboardButton
	for _, name := range store.EngineNames {
		keyboard = append(keyboard, btnRow(
			btn(mark(d.GameConfig.Engine == name, name.Label()), "gc:seteng:"+string(name)),
		))
	}
	keyboard = append(keyboard, btnRow(btn(texts.ButtonBack, "gc:menu")))
	return texts.GameConfigEngineTitle, keyboard
}

func (a *App) gameConfigCallback(c *cb, args []string) {
	if len(args) == 0 {
		c.answer("")
		return
	}

	showMenu := func() { c.show(renderGameConfigMenu) }

	switch args[0] {
	case "menu":
		c.answer("")
		showMenu()
	case "engine":
		c.answer("")
		c.show(renderEngineChoice)
	case "seteng":
		if len(args) < 2 || !store.EngineName(args[1]).Valid() {
			c.answer("")
			return
		}
		err := a.store.Update(func(d *store.Data) { d.GameConfig.Engine = store.EngineName(args[1]) })
		if err != nil {
			a.reportError(err)
			c.answer("")
			return
		}
		c.answer("")
		showMenu()
	case "field":
		if len(args) < 2 {
			c.answer("")
			return
		}
		ask, known := gameConfigFields[args[1]]
		if !known {
			c.answer("")
			return
		}
		a.conv.Set(c.query.From.ID, c.chatID, "gameconfig", gcField{Field: args[1], ChatID: c.chatID, MsgID: c.msgID})
		c.answer("")
		if err := a.send(c.ctx, c.chatID, ask); err != nil {
			a.log.Warn("send message failed", "chat_id", c.chatID, "error", err)
		}
	case "fmt":
		c.answer("")
		c.show(renderFormatsMenu)
	case "fmtp":
		if len(args) < 2 {
			c.answer("")
			return
		}
		idx := slices.IndexFunc(formatPresets, func(p formatPreset) bool { return p.ID == args[1] })
		if idx < 0 {
			c.answer("")
			return
		}
		if err := a.applyFormats(formatPresets[idx].Formats); err != nil {
			a.reportError(err)
			c.answer("")
			return
		}
		c.answer("")
		showMenu()
	case "fmtoff":
		if err := a.applyFormats(nil); err != nil {
			a.reportError(err)
			c.answer("")
			return
		}
		c.answer("")
		showMenu()
	case "fmtm":
		a.conv.Set(c.query.From.ID, c.chatID, "gameconfig", gcField{Field: "code_formats", ChatID: c.chatID, MsgID: c.msgID})
		c.answer("")
		if err := a.send(c.ctx, c.chatID, texts.FormatsCustomAsk); err != nil {
			a.log.Warn("send message failed", "chat_id", c.chatID, "error", err)
		}
	case "reset":
		err := a.store.Update(func(d *store.Data) { d.GameConfig = store.DefaultGameConfig() })
		if err != nil {
			a.reportError(err)
			c.answer("")
			return
		}
		c.answer(texts.Done)
		showMenu()
	case "close":
		c.answer("")
		c.edit(texts.Done, nil)
	default:
		c.answer("")
	}
}
