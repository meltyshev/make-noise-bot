package store

import "testing"

// TestLabelIsDisplayOnly pins that every engine gets a readable label while
// the stored name keeps its wire spelling, which callback data and state.json
// both carry.
func TestLabelIsDisplayOnly(t *testing.T) {
	tests := []struct {
		name EngineName
		want string
	}{
		{name: Encounter, want: "Encounter"},
		{name: DozorLite, want: "Dozor Lite"},
		{name: DozorClassic, want: "Dozor Classic"},
		{name: DozorLitePrequel, want: "Dozor Lite Prequel"},
		{name: DozorClassicPrequel, want: "Dozor Classic Prequel"},
	}

	for _, tt := range tests {
		t.Run(string(tt.name), func(t *testing.T) {
			if got := tt.name.Label(); got != tt.want {
				t.Errorf("Label(%q) = %q, want %q", tt.name, got, tt.want)
			}
			if !tt.name.Valid() {
				t.Errorf("%q.Valid() = false, want true", tt.name)
			}
		})
	}

	// An unknown name is shown as it is stored rather than swallowed.
	if got := EngineName("Nonsense").Label(); got != "Nonsense" {
		t.Errorf("Label(\"Nonsense\") = %q, want it echoed back", got)
	}
}
