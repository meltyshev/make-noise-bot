package migrations

import (
	"errors"
	"fmt"
)

// init registers migration 2. Per-kind subscriptions become a single mode.
// Chats subscribed to questions or notes keep full texts, the rest keep notices.
func init() {
	register(2, "subscription modes", func(state map[string]any) error {
		for _, key := range []string{"game_config", "game"} {
			owner, ok := object(state, key)
			if !ok {
				continue
			}

			subscriptions, ok := owner["subscriptions"].([]any)
			if !ok {
				continue
			}

			for i, item := range subscriptions {
				sub, ok := item.(map[string]any)
				if !ok {
					continue
				}

				if err := collapseSubscriptionKinds(sub); err != nil {
					return fmt.Errorf("%s.subscriptions[%d]: %w", key, i, err)
				}
			}
		}
		return nil
	})
}

func collapseSubscriptionKinds(sub map[string]any) error {
	kinds := []string{"level_up", "hints", "spoilers", "question", "notes"}
	var hasKinds bool
	for _, kind := range kinds {
		value, exists := sub[kind]
		if !exists {
			continue
		}
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("invalid subscription flag %q", kind)
		}
		hasKinds = true
	}
	if !hasKinds {
		return nil
	}

	eventsOnly := sub["question"] != true && sub["notes"] != true
	if mode, exists := sub["events_only"]; exists && mode != eventsOnly {
		return errors.New("conflicting subscription mode")
	}
	if eventsOnly {
		sub["events_only"] = true
	}
	for _, kind := range kinds {
		delete(sub, kind)
	}
	return nil
}
