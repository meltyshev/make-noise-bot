package migrations

import (
	"encoding/json"
	"fmt"
)

// init registers migration 1. Each chat ID becomes a subscription. Only the
// first chat in the list receives the level text and notes.
func init() {
	register(1, "subscription kinds", func(state map[string]any) error {
		for _, key := range []string{"game_config", "game"} {
			owner, ok := object(state, key)
			if !ok {
				continue
			}

			ids, ok := owner["subscribers"].([]any)
			if !ok {
				continue
			}
			if _, exists := owner["subscriptions"]; exists {
				return fmt.Errorf("%s contains both subscribers and subscriptions", key)
			}

			subscriptions := make([]any, 0, len(ids))
			for i, rawID := range ids {
				id, ok := rawID.(json.Number)
				if !ok {
					return fmt.Errorf("invalid %s.subscribers[%d]", key, i)
				}
				if _, err := id.Int64(); err != nil {
					return fmt.Errorf("invalid chat ID in %s.subscribers[%d]", key, i)
				}
				subscriptions = append(subscriptions, map[string]any{
					"chat_id":  id,
					"level_up": true,
					"hints":    true,
					"spoilers": true,
					"question": i == 0,
					"notes":    i == 0,
				})
			}
			owner["subscriptions"] = subscriptions
			delete(owner, "subscribers")
		}
		return nil
	})
}
