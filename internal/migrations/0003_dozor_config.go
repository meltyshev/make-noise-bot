package migrations

import (
	"errors"
	"fmt"
	"reflect"
)

// init registers migration 3. Dozor settings for the next game move from
// game_config into its dozor block. The active game keeps its own settings.
func init() {
	register(3, "dozor config", func(state map[string]any) error {
		cfg, ok := object(state, "game_config")
		if !ok {
			return nil
		}
		dozor, _ := object(cfg, "dozor")
		for _, field := range []string{"city", "login", "password", "pincode", "game_id", "league", "code_formats"} {
			value, found := cfg[field]
			if !found {
				continue
			}
			if dozor == nil {
				if cfg["dozor"] != nil {
					return errors.New("invalid dozor config")
				}
				dozor = map[string]any{}
				cfg["dozor"] = dozor
			}
			if nested, exists := dozor[field]; exists && !reflect.DeepEqual(nested, value) {
				return fmt.Errorf("conflicting dozor config field %q", field)
			}
			dozor[field] = value
			delete(cfg, field)
		}
		return nil
	})
}
