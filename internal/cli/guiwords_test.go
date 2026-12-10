package cli

import (
	"bufio"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/smattermannen/kc9k/internal/db"
)

// W60 (12): the sentences the GUIs showed (Words.cs, gui/kc9k_gui), now
// the CLI's: the same words for the same state (CoreTests' cases).
func TestGUIWordsLengths(t *testing.T) {
	for _, c := range []struct {
		got, want string
	}{
		{secondsWords(69*86400 + 10*3600 + 40*60), "69 days 10 h"},
		{secondsWords(86400), "1 day"},
		{secondsWords(7500), "2 h 5 min"},
		{secondsWords(10), "1 min"},
		{minutesWords(90), "1 h 30 min"},
		{minutesWords(120), "2 h"},
		{minutesWords(30), "30 min"},
	} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}

func TestGUIWordsClock(t *testing.T) {
	c24, c12 := wordClock{}, wordClock{twelve: true}
	for _, c := range []struct {
		got, want string
	}{
		{c24.show(18*60+30, false), "18:30"},
		{c12.show(18*60+30, false), "6:30 PM"},
		{c12.show(0, false), "12:00 AM"},
		{c12.show(12*60, false), "12:00 PM"},
		{c24.show(1440, true), "24:00"},
		{c24.show(1440, false), "00:00"},
		{clockText(1440 + 5), "00:05"},
	} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}

func TestGUIWordsSchedules(t *testing.T) {
	weekdays := guiWin{Days: 62, Start: 540, End: 1020}
	weekend := guiWin{Days: 65, Start: 0, End: 1440}
	c := wordClock{}
	if got := c.scheduleSummary([]guiWin{weekdays, weekend}); got != "weekdays 09:00–17:00, weekends 00:00–24:00 · 88 h a week" {
		t.Errorf("summary %q", got)
	}
	if got := c.scheduleSummary(nil); got != "no windows yet" {
		t.Errorf("no windows: %q", got)
	}
	// Allow windows don't count towards the hours; a fourth window is "1 more".
	allow := guiWin{Days: 62, Start: 600, End: 660, Allow: true}
	if got := c.scheduleSummary([]guiWin{weekdays, allow, weekend, weekdays}); !strings.HasSuffix(got, ", 1 more · 88 h a week") {
		t.Errorf("four windows: %q", got)
	}
	// A window's days from the first weekday, and its times by the clock.
	sunMon := guiWin{Days: 3, Start: 9 * 60, End: 1440}
	if got := c.windowWords(sunMon); got != "Mon, Sun 09:00–24:00" {
		t.Errorf("Monday first: %q", got)
	}
	if got := (wordClock{twelve: true, firstDay: 6}).windowWords(sunMon); got != "Sun, Mon 9:00 AM–12:00 AM" {
		t.Errorf("Sunday first, 12-hour: %q", got)
	}
	if got := c.windowWords(guiWin{Days: 127, Start: 0, End: 60}); got != "Every day 00:00–01:00" {
		t.Errorf("every day: %q", got)
	}
}

func TestGUIWordsBlock(t *testing.T) {
	// A Pomodoro block, unlocked and lifted (CoreTests: evening).
	evening := guiBlock{Active: true, PomodoroOn: 1500, PomodoroOff: 300}
	if got := breaksWords(evening); got != "Breaks: Pomodoro" {
		t.Errorf("breaks %q", got)
	}
	if got := lockWords(evening); got != "Unlocked" {
		t.Errorf("lock %q", got)
	}
	if got := blockPills(evening)[0]; got != (guiPill{"Lifted now", "lifted"}) {
		t.Errorf("first pill %v", got)
	}
	if got := blockSummary(evening); got != "Active, lifted · Pomodoro 25+5 min" {
		t.Errorf("summary %q", got)
	}

	// Locks in their unlock order (R-LOCK-6), a lock not on now last.
	locked := guiBlock{Active: true, Enabled: true, Held: true, LockSeconds: 7500, CharLocked: true,
		RangeLock: "mon 09:00-17:00", LockOrder: []string{"text", "timer"}, QuotaLimit: 3600, QuotaUsed: 600,
		BreakAllowance: 300, BreakPer: 7200}
	want := []guiPill{{"On", "on"}, {"Text lock", "locked"}, {"Locked 2 h 5 min", "locked"}, {"Range mon 09:00-17:00", "off"}}
	if got := blockPills(locked); !reflect.DeepEqual(got, want) {
		t.Errorf("pills %v, want %v", got, want)
	}
	if got := lockWords(locked); got != "Locked: text lock" {
		t.Errorf("lock %q", got)
	}
	if got := breaksWords(locked); got != "Breaks: 5 min every 2 hours, allowance" {
		t.Errorf("breaks %q", got)
	}
	if got := blockSummary(locked); got != "Active, enabled · timer lock, 2 h 5 min left · text lock · range lock mon 09:00-17:00 (off now) · "+
		"unlock order: text lock → timer lock · allowance 10 of 60 min" {
		t.Errorf("summary %q", got)
	}
	if got := unlockOrderWords([]string{"password", "text", "timer", "range"}); got !=
		"unlock order: password lock → text lock → timer lock → range lock" {
		t.Errorf("unlock order %q", got)
	}
	timerFirst := guiBlock{Held: true, LockSeconds: 600}
	if got := lockWords(timerFirst); got != "Locked, 10 min left" {
		t.Errorf("timer first: %q", got)
	}
}

func TestGUIWordsNepsis(t *testing.T) {
	n := db.Nepsis{Steps: []db.NepsisStep{
		{Count: 3, Minutes: 10, Actions: []db.NepsisAction{{Kind: "warning"}, {Kind: "lock-screen", Minutes: 5}}},
		{Count: 2, Minutes: 30, Actions: []db.NepsisAction{{Kind: "mode", Param: "Study", Minutes: 90},
			{Kind: "custom", Param: `[{"open":"https://example.org"},{"run":"notify-send hi"}]`}}},
	}, QuietMinutes: 60}
	count := 4
	want := "Step 1: 3 stopped things within 10 min: show a warning, lock the screen for 5 min.\n" +
		"Step 2: 2 stopped things within 30 min: run Study, locked, for 1 h 30 min, open https://example.org; run notify-send hi.\n" +
		"Falls back a step after 1 h without tripping. 4 so far."
	if got := nepsisWords(n, &count); got != want {
		t.Errorf("nepsis:\n%s\nwant\n%s", got, want)
	}
	if got := nepsisWords(db.Nepsis{}, nil); got != "Off." {
		t.Errorf("off: %q", got)
	}
	if got := ladderWords(n, 1, 1); got != "bypass prevention step 2 of 2: 1 of 2 in 30 min" {
		t.Errorf("ladder %q", got)
	}
	if got := ladderWords(n, 7, 0); got != "bypass prevention step 2 of 2: 0 of 2 in 30 min" {
		t.Errorf("ladder past the end %q", got)
	}
	one := db.Nepsis{Steps: []db.NepsisStep{{Count: 5, Minutes: 10}}}
	if got := ladderWords(one, 0, 2); got != "bypass prevention: 2 of 5 in 10 min" {
		t.Errorf("one step %q", got)
	}
	if got := ladderWords(db.Nepsis{}, 0, 0); got != "" {
		t.Errorf("off: %q", got)
	}
}

func TestGUIWordsBrowsersAndSettingLocks(t *testing.T) {
	if got := browserStatus(guiBrowser{ID: "edge"}); got != "Not installed." {
		t.Errorf("%q", got)
	}
	if got := browserStatus(guiBrowser{ID: "edge", Found: true, Waiting: "chrome-web-store"}); got !=
		"Installed. Gets the extension once there is the extension's Chrome Web Store listing; until then it is closed as a browser without it." {
		t.Errorf("%q", got)
	}
	if got := browserStatus(guiBrowser{ID: "firefox", Waiting: "mozilla-signature"}); got !=
		"Not installed. Supported once there is Mozilla's signature on the extension." {
		t.Errorf("%q", got)
	}
	if got := browserStatus(guiBrowser{ID: "edge", Found: true}); !strings.HasPrefix(got, "Installed, but Killer Chicken 9000 can't give it the extension yet") {
		t.Errorf("found, not supported: %q", got)
	}
	if got := browserStatus(guiBrowser{ID: "chrome", Installed: true, Found: true, CheckIn: 5}); got != "Installed. Extension working." {
		t.Errorf("%q", got)
	}
	if got := browserStatus(guiBrowser{Installed: true, CheckIn: -1}); got != "Installed. Extension not seen yet: open it once." {
		t.Errorf("never checked in: %q", got)
	}
	if got := browserStatus(guiBrowser{Installed: true, CheckIn: 3 * 86400}); got != "Installed. Extension last seen 3 days ago." {
		t.Errorf("%q", got)
	}
	l := guiSettingLock{Seconds: 3600, Password: true, Relock: 600, LockOrder: []string{"password", "timer"}}
	want := []string{"for 1 h 0 min", "password", "re-lock 10 min after unlocking", "unlock order: password lock → timer lock"}
	if got := settingLockParts(l); !reflect.DeepEqual(got, want) {
		t.Errorf("parts %q, want %q", got, want)
	}
	if got := settingLockParts(guiSettingLock{}); len(got) != 0 {
		t.Errorf("no locks: %q", got)
	}
}

// gui-state carries the words, by the clock and first weekday asked.
func TestGUIStateWords(t *testing.T) {
	testDB(t)
	mustRun(t, "block", "create", "b")
	mustRun(t, "schedule", "add", "b", "--days", "sun,mon", "--from", "18:30", "--to", "24:00")
	var state struct {
		Blocks []struct {
			Name  string        `json:"name"`
			Words guiBlockWords `json:"words"`
		} `json:"blocks"`
		NepsisWords string `json:"nepsis_words"`
	}
	read := func(args ...string) {
		t.Helper()
		out := capture(t, append([]string{"gui-state"}, args...)...)
		if err := json.Unmarshal([]byte(out), &state); err != nil {
			t.Fatalf("%v: %.300s", err, out)
		}
		if len(state.Blocks) != 1 {
			t.Fatalf("blocks %+v", state.Blocks)
		}
	}
	read()
	w := state.Blocks[0].Words
	if !reflect.DeepEqual(w.Windows, []string{"Mon, Sun 18:30–24:00"}) || w.Lock != "Unlocked" || w.Breaks != "No breaks" ||
		len(w.Pills) == 0 || w.Pills[0].Text != "Off" || !strings.HasPrefix(w.Summary, "Inactive") || w.Nepsis == "" {
		t.Errorf("words %+v", w)
	}
	if state.NepsisWords == "" {
		t.Error("no global bypass prevention words")
	}
	read("--clock", "12", "--first-day", "sunday")
	if got := state.Blocks[0].Words.Windows; !reflect.DeepEqual(got, []string{"Sun, Mon 6:30 PM–12:00 AM"}) {
		t.Errorf("12-hour, Sunday first: %q", got)
	}
	if err := runCLI(t, "gui-state", "--clock", "13"); err == nil {
		t.Error("--clock 13 taken")
	}
}

// gui-words words a state read back as gui-state words it: nothing the words
// need is lost on the way through JSON (the Windows fake relies on it).
func TestGUIWordsOfAState(t *testing.T) {
	testDB(t)
	mustRun(t, "block", "create", "b")
	mustRun(t, "block", "add", "b", "example.com")
	mustRun(t, "schedule", "add", "b", "--days", "sat,sun", "--from", "09:00", "--to", "17:30")
	mustRun(t, "pomodoro", "set", "b", "25m", "5m")
	mustRun(t, "bypass", "set", "--count", "5", "--within", "10m", "--then", "warning")
	mustRun(t, "start", "b", "--for", "2h", "--yes")
	plain := capture(t, "gui-state")
	want := capture(t, "gui-state", "--clock", "12", "--first-day", "sunday")
	old := stdinLines
	t.Cleanup(func() { stdinLines = old })
	stdinLines = bufio.NewReader(strings.NewReader(plain))
	got := capture(t, "gui-words", "--clock", "12", "--first-day", "sunday")
	var a, b map[string]any
	if err := json.Unmarshal([]byte(want), &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(got), &b); err != nil {
		t.Fatalf("%v: %.300s", err, got)
	}
	// Seconds left may tick between the reads: compare the words only.
	words := func(m map[string]any) []any {
		out := []any{m["nepsis_words"], m["nepsis_ladder"], m["schedules"], m["modes"], m["browsers"]}
		for _, bl := range m["blocks"].([]any) {
			out = append(out, bl.(map[string]any)["words"])
		}
		return out
	}
	if !reflect.DeepEqual(words(a), words(b)) {
		t.Errorf("gui-words:\n%v\ngui-state:\n%v", words(b), words(a))
	}
	if !strings.Contains(got, "PM") {
		t.Errorf("no 12-hour clock: %.300s", got)
	}
}
