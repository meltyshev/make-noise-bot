package bot

import (
	"github.com/meltyshev/make-noise-bot/internal/game"
	"github.com/meltyshev/make-noise-bot/internal/store"
	"github.com/meltyshev/make-noise-bot/internal/texts"
)

// cmdGameConfig is the inline editor for the next game's settings. Buttons
// are handled in gameConfigCallback; typed field values arrive here.
func cmdGameConfig() *Command {
	return &Command{
		Name: "gameconfig",
		Init: func(c *Ctx, _ string) {
			if !c.IsManager() || !c.EnsurePrivate() {
				return
			}
			c.ReplyMenu(renderGameConfigMenu)
		},
		Handle: func(c *Ctx, state any) {
			field, ok := state.(gcField)
			if !ok {
				c.DelConv()
				return
			}

			value := c.Text()
			if value == "" {
				c.Reply(texts.TextRequired)
				return
			}

			if field.Field == "domain" {
				if _, _, valid := game.EncounterAddress(value); !valid {
					c.Reply(texts.GameConfigDomainAsk)
					return
				}
			}
			if field.Field == "code_formats" {
				formats, valid := parseCodeFormats(value)
				if !valid {
					c.Reply(texts.FormatsInvalid)
					return
				}
				if err := c.app.applyFormats(formats); err != nil {
					c.app.reportError(err)
					return
				}
			} else {
				err := c.app.store.Update(func(d *store.Data) {
					applyGameConfigField(&d.GameConfig, field.Field, value)
				})
				if err != nil {
					c.app.reportError(err)
					return
				}
			}

			c.DelConv()
			c.app.editMenu(c.ctx, field.ChatID, field.MsgID, renderGameConfigMenu)
		},
	}
}

func applyGameConfigField(cfg *store.GameConfig, field, value string) {
	switch field {
	case "domain":
		domain, id, _ := game.EncounterAddress(value)
		cfg.Encounter.Domain = domain
		if id != "" {
			cfg.Encounter.GameID = id
		}
	case "en_login":
		cfg.Encounter.Login = value
	case "en_password":
		cfg.Encounter.Password = value
	case "en_game_id":
		cfg.Encounter.GameID = value
	case "city":
		cfg.Dozor.City = value
	case "login":
		cfg.Dozor.Login = value
	case "password":
		cfg.Dozor.Password = value
	case "pincode":
		cfg.Dozor.PIN = value
	case "game_id":
		cfg.Dozor.GameID = value
	case "league":
		cfg.Dozor.League = value
	}
}
