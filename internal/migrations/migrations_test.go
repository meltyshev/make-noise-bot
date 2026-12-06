package migrations

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/meltyshev/make-noise-bot/internal/store"
)

func writeState(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func readState(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func decodeState(t *testing.T, content string) map[string]any {
	t.Helper()
	decoder := json.NewDecoder(strings.NewReader(content))
	decoder.UseNumber()
	var state map[string]any
	if err := decoder.Decode(&state); err != nil {
		t.Fatal(err)
	}
	return state
}

func TestApplyMissingFileStampsCurrent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	applied, err := Apply(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(applied) != 0 {
		t.Errorf("Apply(missing file) = %v, want no migrations", applied)
	}
	got := decodeState(t, string(readState(t, path)))
	want := map[string]any{"schema_version": json.Number(strconv.Itoa(Current()))}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("state after Apply(missing file) = %v, want %v", got, want)
	}
}

func TestApplyState(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "subscriber lists in game config and running game",
			input: `{
				"game_config": {"city": "e-burg", "subscribers": [-100, -200, 7]},
				"game": {"engine": "DozorClassic", "subscribers": [-100, -200]}
			}`,
			want: `{
				"game_config": {"dozor": {"city": "e-burg"}, "subscriptions": [
					{"chat_id": -100}, {"chat_id": -200, "events_only": true}, {"chat_id": 7, "events_only": true}
				]},
				"game": {"engine": "DozorClassic", "subscriptions": [
					{"chat_id": -100}, {"chat_id": -200, "events_only": true}
				]}
			}`,
		},
		{
			name: "per-kind subscriptions",
			input: `{"schema_version": 1, "game_config": {"subscriptions": [
				{"chat_id": -100, "question": true, "notes": false},
				{"chat_id": -200, "level_up": true, "hints": true, "spoilers": true},
				{"chat_id": 7, "notes": true, "custom": {"score": 2}}
			]}}`,
			want: `{"game_config": {"subscriptions": [
				{"chat_id": -100}, {"chat_id": -200, "events_only": true}, {"chat_id": 7, "custom": {"score": 2}}
			]}}`,
		},
		{
			name: "per-kind subscriptions without schema version",
			input: `{"game": {"subscriptions": [
				{"chat_id": -100, "question": true}, {"chat_id": -200, "hints": true}
			]}}`,
			want: `{"game": {"subscriptions": [{"chat_id": -100}, {"chat_id": -200, "events_only": true}]}}`,
		},
		{
			name:  "unknown subscribers shape",
			input: `{"game_config": {"subscribers": {"-100": "everything"}}}`,
			want:  `{"game_config": {"subscribers": {"-100": "everything"}}}`,
		},
		{
			name:  "no subscribers",
			input: `{"game_config": {"city": "msk"}, "players": {}}`,
			want:  `{"game_config": {"dozor": {"city": "msk"}}, "players": {}}`,
		},
		{
			name: "dozor config with nested settings and unknown fields",
			input: `{
				"schema_version": 2,
				"game_config": {
					"city": "msk", "dozor": {"city": "msk", "league": "3", "extra": [1, 2]},
					"login": "team", "custom": {"x": 1}, "encounter": {"custom": "saved"}
				},
				"future_id": 9007199254740993
			}`,
			want: `{
				"game_config": {
					"dozor": {"city": "msk", "league": "3", "login": "team", "extra": [1, 2]},
					"custom": {"x": 1}, "encounter": {"custom": "saved"}
				},
				"future_id": 9007199254740993
			}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeState(t, tt.input)
			if _, err := Apply(path); err != nil {
				t.Fatal(err)
			}
			got := decodeState(t, string(readState(t, path)))
			want := decodeState(t, tt.want)
			want["schema_version"] = json.Number(strconv.Itoa(Current()))
			if !reflect.DeepEqual(got, want) {
				t.Errorf("state after Apply = %v, want %v", got, want)
			}
		})
	}
}

func TestApplyIsIdempotent(t *testing.T) {
	path := writeState(t, `{"game_config": {"subscribers": [1]}}`)
	applied, err := Apply(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(applied) != Current() {
		t.Errorf("Apply(unversioned state) = %v, want %d migrations", applied, Current())
	}
	want := readState(t, path)

	applied, err = Apply(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(applied) != 0 {
		t.Errorf("Apply(current state) = %v, want no migrations", applied)
	}
	if got := readState(t, path); !bytes.Equal(got, want) {
		t.Errorf("state after second Apply = %s, want %s", got, want)
	}
}

// TestMigrationBodiesAreIdempotent replays each conversion without the schema version gate.
func TestMigrationBodiesAreIdempotent(t *testing.T) {
	const input = `{
		"game_config": {"city": "msk", "subscribers": [-100, -200]},
		"game": {"subscriptions": [{"chat_id": 7, "notes": true}, {"chat_id": 8, "hints": true}]}
	}`
	for _, m := range all {
		t.Run(m.name, func(t *testing.T) {
			state := decodeState(t, input)
			if err := m.apply(state); err != nil {
				t.Fatal(err)
			}
			want, err := json.Marshal(state)
			if err != nil {
				t.Fatal(err)
			}
			if err := m.apply(state); err != nil {
				t.Fatal(err)
			}
			got, err := json.Marshal(state)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("state after replay = %s, want %s", got, want)
			}
		})
	}
}

func TestApplyErrorPreservesFile(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "invalid json", input: "{not json"},
		{name: "unknown version format", input: `{"schema_version": "draft"}`},
		{name: "fractional version", input: `{"schema_version": 1.5}`},
		{name: "negative version", input: `{"schema_version": -1}`},
		{name: "newer schema", input: fmt.Sprintf(`{"schema_version": %d}`, Current()+1)},
		{name: "unknown subscriber", input: `{"game": {"subscribers": [1, {"id": 2}]}}`},
		{name: "fractional chat ID", input: `{"game": {"subscribers": [1.5]}}`},
		{name: "overlapping subscription lists", input: `{"game": {"subscribers": [1], "subscriptions": [{"chat_id": 2}]}}`},
		{name: "unknown flag value", input: `{"game": {"subscriptions": [{"chat_id": 1, "notes": "sometimes"}]}}`},
		{name: "conflicting modes", input: `{"game": {"subscriptions": [{"chat_id": 1, "question": true, "events_only": true}]}}`},
		{name: "unknown dozor shape", input: `{"game_config": {"city": "msk", "dozor": "custom"}}`},
		{name: "conflicting dozor fields", input: `{"game_config": {"city": "msk", "login": "two", "dozor": {"login": "one"}, "subscribers": [1]}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeState(t, tt.input)
			if _, err := Apply(path); err == nil {
				t.Fatal("Apply = nil error, want an error")
			}
			if got := string(readState(t, path)); got != tt.input {
				t.Errorf("state after Apply = %s, want %s", got, tt.input)
			}
		})
	}
}

func TestApplyDozorConfigInStore(t *testing.T) {
	path := writeState(t, `{
		"schema_version": 2,
		"game_config": {
			"engine": "Encounter",
			"encounter": {"domain": "demo.en.cx", "game_id": "42", "login": "en", "password": "one"},
			"city": "msk", "login": "dz", "password": "two", "game_id": "7", "pincode": "123", "league": "9",
			"code_formats": [], "subscriptions": [{"chat_id": 10, "events_only": true}]
		},
		"game": {
			"engine": "DozorClassic", "run_id": "run", "city": "msk", "session": "current", "pinned_level": 3,
			"level_number": 5, "hint_number": 2, "solved_spoilers": [1],
			"code_formats": [["dr"]], "subscriptions": [{"chat_id": 20}]
		}
	}`)
	if _, err := Apply(path); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	wantConfig := store.GameConfig{
		Engine:    store.Encounter,
		Encounter: store.EncounterConfig{Domain: "demo.en.cx", GameID: "42", Login: "en", Password: "one", CodeFormats: [][]string{}},
		Dozor: store.DozorConfig{
			City: "msk", Login: "dz", Password: "two", GameID: "7", PIN: "123", League: "9", CodeFormats: [][]string{},
		},
		Subscriptions: store.Subscriptions{store.OnlyEvents(10)},
	}
	if got := st.GameConfig(); !reflect.DeepEqual(got, wantConfig) {
		t.Fatalf("GameConfig() = %+v, want %+v", got, wantConfig)
	}
	if err := st.Update(func(d *store.Data) { d.SetCodeFormats([][]string{{"en"}}) }); err != nil {
		t.Fatal(err)
	}

	st, err = store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	wantConfig.Encounter.CodeFormats = [][]string{{"en"}}
	if got := st.GameConfig(); !reflect.DeepEqual(got, wantConfig) {
		t.Errorf("GameConfig() after reopen = %+v, want %+v", got, wantConfig)
	}
	wantGame := store.Game{
		Engine: store.DozorClassic, RunID: "run", City: "msk", Session: "current", PinnedLevel: new(3),
		CodeFormats: [][]string{{"dr"}}, Subscriptions: store.Subscriptions{store.AllUpdates(20)},
		Observation: store.Observation{LevelNumber: new(5), HintNumber: new(2), SolvedSpoilers: []int{1}},
	}
	if got, ok := st.Game(); !ok || !reflect.DeepEqual(got, wantGame) {
		t.Errorf("Game() after reopen = (%+v, %v), want (%+v, true)", got, ok, wantGame)
	}
}
