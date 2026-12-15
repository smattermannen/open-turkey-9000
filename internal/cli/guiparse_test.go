package cli

import (
	"bufio"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

// W60 (12): the GUIs' typed fields read by the CLI, once for both.
func TestGUIParse(t *testing.T) {
	testDB(t)
	in := strings.NewReplacer("\n", "", "\t", "").Replace(`[
		{"kind":"length","text":"2 days and 4 hours","min":60},
		{"kind":"length","text":"90","min":60},
		{"kind":"length","text":"90","bare":1,"min":30},
		{"kind":"length","text":"1h","min":60,"max":1800,"why_max":"Half an hour at most."},
		{"kind":"length","text":"","zero":"No re-lock","min":60},
		{"kind":"length","text":"0","zero":"No re-lock","min":60},
		{"kind":"length","text":"999999999999999w","min":60},
		{"kind":"length","text":"１h","min":60},
		{"kind":"length","text":"90s","min":60},
		{"kind":"number","text":"12","min":4,"max":10},
		{"kind":"number","text":"99999999999999999999","min":4,"max":10},
		{"kind":"number","text":"８","min":4,"max":10},
		{"kind":"time","text":"6:30 pm"},
		{"kind":"end","text":"12:00 AM"},
		{"kind":"end","text":"24:00"},
		{"kind":"time","text":"25:00"},
		{"kind":"entries","text":"a.com  cars (red, big) (x, y):2 b.org"},
		{"kind":"entries","text":"(a,b):99999999999"},
		{"kind":"entries","text":"two words","phrases":true},
		{"kind":"entries","text":"true  name"},
		{"kind":"entries","text":"reddit.com *casino*\ntrue name"}
	]`)
	out := runWithStdin(t, in, "gui-parse", "--clock", "12")
	var got []guiParseResult
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	want := []guiParseResult{
		{Value: 52 * 3600, Arg: "3120m", Words: "2 days 4 hours"},
		{Value: 5400, Arg: "90m", Words: "1 hour 30 minutes"},
		{Value: 90, Arg: "90s", Words: "1 minute 30 seconds"},
		{Problem: "At most 30 minutes. Half an hour at most."},
		{Value: 0, Arg: "0"},
		{Value: 0, Arg: "0", Words: "No re-lock"},
		{Problem: "Type a length such as " + lengthExamples + "."},
		{Problem: "Type a length such as " + lengthExamples + "."},
		{Problem: "Use whole minutes (the commands take minutes)."},
		{Problem: "At most 10."},
		{Problem: "Type a whole number from 4 to 10."},
		{Problem: "Type a whole number from 4 to 10."},
		{Value: 1110, Arg: "18:30", Words: "6:30 PM"},
		{Value: 1440, Arg: "24:00", Words: "12:00 AM"},
		{Value: 1440, Arg: "24:00", Words: "12:00 AM"},
		{Problem: "Type a time of day such as 6:00 PM."},
		{Value: 3, Entries: []string{"a.com", "cars (red, big) (x, y):2", "b.org"}},
		{Value: 1, Entries: []string{"(a,b):99999999999"}},
		{Value: 1, Entries: []string{"two words"}},
		{Value: 1, Entries: []string{"true name"}},
		{Value: 3, Entries: []string{"reddit.com", "*casino*", "true name"}},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d results: %s", len(got), out)
	}
	for i := range want {
		if got[i].Problem != want[i].Problem || got[i].Value != want[i].Value || got[i].Arg != want[i].Arg ||
			got[i].Words != want[i].Words || !slices.Equal(got[i].Entries, want[i].Entries) {
			t.Errorf("field %d = %+v; want %+v", i, got[i], want[i])
		}
	}
	if strings.Contains(runWithStdin(t, `[{"kind":"time","text":"18:05"}]`, "gui-parse"), `"words":"18:05"`) == false {
		t.Error("the 24-hour clock words 18:05 as 18:05")
	}
}

// runWithStdin runs a command with text on standard input and returns its
// output.
func runWithStdin(t *testing.T, text string, args ...string) string {
	t.Helper()
	stdinLines = bufio.NewReader(strings.NewReader(text + "\n"))
	t.Cleanup(func() { stdinLines = bufio.NewReader(os.Stdin) })
	out, err := captureStdout(func() error { return runCLI(t, args...) })
	if err != nil {
		t.Fatalf("%s: %v", strings.Join(args, " "), err)
	}
	return out
}
