# Testing

Keep tests in the package they exercise. Use the standard library for
assertions, temporary files and local HTTP servers. Run the suite with the
race detector to cover the bot's background goroutines.

```sh
go test -race ./...
```

## Table tests

Use `t.Run` for each case. Choose a short English name that describes the
behavior. Name the fields `name`, the inputs, `want` and `wantOK` as
applicable. This example exercises the input parser in `internal/game`.

```go
g := store.Game{
	Engine:      store.DozorClassic,
	CodeFormats: [][]string{{"dr", "др"}},
}
tests := []struct {
	name   string
	input  string
	want   string
	wantOK bool
}{
	{name: "known alias", input: "др12", want: "dr12", wantOK: true},
	{name: "unknown prefix", input: "xy12", wantOK: false},
}
for _, tt := range tests {
	t.Run(tt.name, func(t *testing.T) {
		answer, ok := ParseAnswer(tt.input, g, false)
		if answer.Code != tt.want || ok != tt.wantOK {
			t.Errorf("ParseAnswer(%q) = (%q, %v), want (%q, %v)",
				tt.input, answer.Code, ok, tt.want, tt.wantOK)
		}
	})
}
```

Report the function, input, result and expectation in each failure message.
Use `t.Fatal` when the next check depends on the failed one. Use `t.Error`
when other checks can still run. Helpers that report failures call
`t.Helper()`. Helpers that only build values can return them directly.

## Engine fixtures

Keep fixtures inline with the test. Use synthetic game data and reproduce
the structure the engine sends, including malformed markup when relevant.
Add a one-line comment explaining the protocol detail.

| Client           | Example fixture                                      |
| ---------------- | ---------------------------------------------------- |
| [Encounter]      | A sector contains its answer in a nested JSON object |
| [Dozor Lite]     | Open and closed spoilers share an HTML wrapper       |
| [Dozor Classic]  | The level response contains an unquoted JSON key     |
| [Dozor prequels] | One HTML board contains codes in different states    |

Put shared builders such as `classicGame()`, `testEnv(srv)` and `testData()`
in the relevant package's `helpers_test.go`. For a parser that only needs a
payload, construct the snapshot in the test and exercise it directly.

## HTTP clients

Use `httptest.NewServer` or `httptest.NewTLSServer` for engine requests.
Check the method, path, query, cookies, fields and encoding relevant to the
case inside the handler. Check the client result in the test goroutine.
Use `t.Context()` for requests and `t.TempDir()` for files.

For Encounter, serve Play JSON. For submissions, verify the level ID, level
number and main or bonus answer field. For Dozor, check the encoded form and
return the status with a 302 redirect. This Dozor Classic example checks the
Windows-1251 bytes for `др12` and returns the status for an accepted code.

```go
handler := func(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		t.Error(err)
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	const want = "\xe4\xf012"
	if got := r.PostForm.Get("cod"); got != want {
		t.Errorf("PostForm.Get(%q) = %q, want %q", "cod", got, want)
	}
	w.Header().Set("Location", "?err=8")
	w.WriteHeader(http.StatusFound)
}
srv := httptest.NewServer(http.HandlerFunc(handler))
defer srv.Close()

engine := newClassic(classicGame(), testEnv(srv))
result := engine.Submit(t.Context(), Answer{Code: "др12"})
if !result.Accepted {
	t.Errorf("Submit(%q) = %+v, want accepted", "др12", result)
}
```

## Integration tests

- **Game input and boards.** Send a message or button click through its
  normal handler. Use local engine and Telegram servers to count answer
  POSTs and check the text and buttons that reach each chat.
- **Updates.** Advance the same game across polls and submissions. Check
  that notices reach the intended chats and that a second poll or a restart
  does not repeat an event.
- **State.** Verify that store getters return copies. Reopen the state file
  to check persistence. Exercise migration bodies on raw JSON and replay
  them to verify idempotence.
- **Rendering.** Test menu labels and layout through the render functions.
  Test HTML conversion, message splitting and coordinate parsing directly
  with representative input.

[Encounter]: ../internal/game/encounter_test.go
[Dozor Lite]: ../internal/game/dozor_lite_test.go
[Dozor Classic]: ../internal/game/dozor_classic_test.go
[Dozor prequels]: ../internal/game/dozor_prequel_test.go
