// guiwords.go — the sentences the graphical interfaces show (R-GUI-1, SPEC
// §6 2026-12-05 later, ROADMAP W60 (12)): `gui-state` carries them, worded
// by the clock and first weekday the GUI passes (--clock, --first-day), so
// the GTK and Windows GUIs read alike without wording anything themselves.
// The words are those both GUIs used (gui/kc9k_gui fmt_*, block_pills,
// lock_words, breaks_words, block_summary, schedule_summary; Words.cs).
package cli

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/smattermannen/kc9k/internal/db"
	"github.com/smattermannen/kc9k/internal/enforce"
	"github.com/spf13/cobra"
)

// wordClock is how times are worded: a 12- or 24-hour clock, and the
// week's first day (0 Monday ... 6 Sunday).
type wordClock struct {
	twelve   bool
	firstDay int
}

// weekdayKeys are the days Monday first, with their short titles.
var weekdayKeys = []struct{ key, title string }{
	{"mon", "Mon"}, {"tue", "Tue"}, {"wed", "Wed"}, {"thu", "Thu"}, {"fri", "Fri"}, {"sat", "Sat"}, {"sun", "Sun"},
}

// dayBit is a weekday key's bit in a window's days (bit 0 is Sunday).
func dayBit(key string) int {
	for i, d := range weekdayKeys {
		if d.key == key {
			return 1 << ((i + 1) % 7)
		}
	}
	return 0
}

func mod(a, b int) int { return ((a % b) + b) % b }

// clockText is HH:MM as the commands take it.
func clockText(minute int) string {
	m := mod(minute, 1440)
	return fmt.Sprintf("%02d:%02d", m/60, m%60)
}

// show is a time of day for reading; end shows a window's end at midnight
// as 24:00 (12:00 AM on a 12-hour clock).
func (c wordClock) show(minute int, end bool) string {
	m := minute
	if !(end && m >= 1440) {
		m = mod(m, 1440)
	}
	if !c.twelve {
		return fmt.Sprintf("%02d:%02d", m/60, m%60)
	}
	hour, rest := mod(m, 1440)/60, mod(m, 1440)%60
	h12 := hour % 12
	if h12 == 0 {
		h12 = 12
	}
	half := "AM"
	if hour >= 12 {
		half = "PM"
	}
	return fmt.Sprintf("%d:%02d %s", h12, rest, half)
}

// weekdays are the days from the first day.
func (c wordClock) weekdays() []struct{ key, title string } {
	f := mod(c.firstDay, 7)
	return append(append([]struct{ key, title string }{}, weekdayKeys[f:]...), weekdayKeys[:f]...)
}

// minutesWords: '30 min', '2 h', '1 h 30 min'.
func minutesWords(minutes int64) string {
	hours, rest := minutes/60, minutes%60
	if hours == 0 {
		return fmt.Sprintf("%d min", rest)
	}
	if rest == 0 {
		return fmt.Sprintf("%d h", hours)
	}
	return fmt.Sprintf("%d h %d min", hours, rest)
}

// secondsWords is a remaining time, rounded to minutes: '69 days 10 h',
// '2 h 5 min', '3 min'.
func secondsWords(seconds int64) string {
	if seconds >= 86400 {
		days, hours := seconds/86400, seconds%86400/3600
		s := fmt.Sprintf("%d day", days)
		if days != 1 {
			s += "s"
		}
		if hours != 0 {
			s += fmt.Sprintf(" %d h", hours)
		}
		return s
	}
	h, rest := seconds/3600, seconds%3600
	if h != 0 {
		return fmt.Sprintf("%d h %d min", h, rest/60)
	}
	return fmt.Sprintf("%d min", max(rest/60, 1))
}

// guiPill is a block's state or one of its locks, as a pill: Kind is on,
// locked, lifted, off or warn (its colour).
type guiPill struct {
	Text string `json:"text"`
	Kind string `json:"kind"`
}

// guiBlockWords are a block's sentences.
type guiBlockWords struct {
	Pills   []guiPill `json:"pills"`   // state, then locks in unlock order (R-LOCK-6, R-GUI-3)
	Lock    string    `json:"lock"`    // the lock unlocked next, in short
	Breaks  string    `json:"breaks"`  // what breaks it allows (§4.2 block list)
	Summary string    `json:"summary"` // state and locks in a line
	Nepsis  string    `json:"nepsis"`  // its bypass prevention, a line per step
	Ladder  string    `json:"ladder,omitempty"`
	Windows []string  `json:"windows"` // its schedule_windows in words
}

var lockKindNames = map[string]string{
	"timer": "timer lock", "text": "text lock", "password": "password lock",
	"restart": "restart lock", "delay": "delay lock", "range": "range lock",
}

var cardLockWords = map[string]string{
	"text": "text lock", "password": "password", "restart": "until restart",
	"range": "range lock", "delay": "delay lock", "timer": "timer lock",
}

func kindName(k string) string {
	if n, ok := lockKindNames[k]; ok {
		return n
	}
	return k
}

func unlockOrderWords(order []string) string {
	names := make([]string, len(order))
	for i, k := range order {
		names[i] = kindName(k)
	}
	return "unlock order: " + strings.Join(names, " → ")
}

// blockPills: on/off, enabled/lifted, each lock with its time.
func blockPills(b guiBlock) []guiPill {
	var out []guiPill
	switch {
	case !b.Active:
		out = append(out, guiPill{"Off", "off"})
	case b.Enabled:
		out = append(out, guiPill{"On", "on"})
	default:
		out = append(out, guiPill{"Lifted now", "lifted"})
	}
	type kindPill struct {
		kind string
		pill guiPill
	}
	var locks []kindPill
	if b.LockSeconds > 0 {
		locks = append(locks, kindPill{"timer", guiPill{"Locked " + secondsWords(b.LockSeconds), "locked"}})
	}
	if b.CharLocked {
		locks = append(locks, kindPill{"text", guiPill{"Text lock", "locked"}})
	}
	if b.Password {
		locks = append(locks, kindPill{"password", guiPill{"Password lock", "locked"}})
	}
	if b.Restart {
		locks = append(locks, kindPill{"restart", guiPill{"Until restart", "locked"}})
	}
	if b.DelayLeft > 0 {
		locks = append(locks, kindPill{"delay", guiPill{"Unlocks in " + secondsWords(b.DelayLeft), "warn"}})
	} else if b.Delay > 0 {
		locks = append(locks, kindPill{"delay", guiPill{"Delay " + secondsWords(b.Delay), "locked"}})
	}
	if b.TimerAfter > 0 {
		locks = append(locks, kindPill{"timer", guiPill{"Then locked " + secondsWords(b.TimerAfter), "locked"}})
	}
	if b.RangeLock != "" {
		kind := "off"
		if b.RangeOn {
			kind = "locked"
		}
		locks = append(locks, kindPill{"range", guiPill{"Range " + b.RangeLock, kind}})
	}
	// R-LOCK-6: in the order they are unlocked; locks not in it (off now) last.
	at := func(kind string) int {
		for i, k := range b.LockOrder {
			if k == kind {
				return i
			}
		}
		return len(b.LockOrder)
	}
	sort.SliceStable(locks, func(i, j int) bool { return at(locks[i].kind) < at(locks[j].kind) })
	for _, l := range locks {
		out = append(out, l.pill)
	}
	if b.ScheduleLock {
		out = append(out, guiPill{"Schedule lock", "locked"})
	}
	if b.PausedSeconds > 0 {
		out = append(out, guiPill{"Break " + secondsWords(b.PausedSeconds), "lifted"})
	}
	if b.QuotaOpen {
		out = append(out, guiPill{"Allowance session", "lifted"})
	}
	return out
}

// breaksWords: what breaks a block allows, in short.
func breaksWords(b guiBlock) string {
	var parts []string
	if b.BreakAllowance > 0 {
		per := b.BreakPer
		if per <= 0 {
			per = 3600
		}
		every := secondsWords(per)
		switch {
		case per == 3600:
			every = "hour"
		case per%3600 == 0:
			every = fmt.Sprintf("%d hours", per/3600)
		}
		parts = append(parts, secondsWords(b.BreakAllowance)+" every "+every)
	}
	if b.Relock > 0 {
		parts = append(parts, "on unlocking")
	}
	if b.DelayBreak > 0 {
		parts = append(parts, "after a wait")
	}
	if b.PomodoroOn > 0 {
		parts = append(parts, "Pomodoro")
	}
	if b.QuotaLimit > 0 {
		parts = append(parts, "allowance")
	}
	if len(parts) == 0 {
		return "No breaks"
	}
	return "Breaks: " + strings.Join(parts, ", ")
}

// lockWords: a block's lock state in short, the lock unlocked next.
func lockWords(b guiBlock) string {
	if !b.Held {
		return "Unlocked"
	}
	first := ""
	if len(b.LockOrder) > 0 {
		first = b.LockOrder[0]
	}
	if b.LockSeconds > 0 && (first == "" || first == "timer") {
		return "Locked, " + secondsWords(b.LockSeconds) + " left"
	}
	if w, ok := cardLockWords[first]; ok {
		return "Locked: " + w
	}
	switch {
	case b.CharLocked:
		return "Locked: text lock"
	case b.Password:
		return "Locked: password"
	case b.Restart:
		return "Locked: until restart"
	case b.RangeLock != "":
		return "Locked: range lock"
	}
	return "Locked"
}

// blockSummary: a block's state and locks in a line.
func blockSummary(b guiBlock) string {
	state := "Inactive"
	if b.Active {
		state = "Active, lifted"
		if b.Enabled {
			state = "Active, enabled"
		}
	}
	parts := []string{state}
	add := func(cond bool, s string) {
		if cond {
			parts = append(parts, s)
		}
	}
	add(b.LockSeconds > 0, "timer lock, "+secondsWords(b.LockSeconds)+" left")
	add(b.CharLocked, "text lock")
	add(b.Password, "password-locked")
	add(b.Restart, "on until restart")
	add(b.StopSeconds > 0, "stops in "+secondsWords(b.StopSeconds))
	if b.DelayLeft > 0 {
		parts = append(parts, "delay lock unlocks in "+secondsWords(b.DelayLeft))
	} else {
		add(b.Delay > 0, "delay lock of "+secondsWords(b.Delay))
	}
	add(b.TimerAfter > 0, "timer lock of "+secondsWords(b.TimerAfter)+" after the locks before it")
	if b.RangeLock != "" {
		now := "off"
		if b.RangeOn {
			now = "on"
		}
		parts = append(parts, fmt.Sprintf("range lock %s (%s now)", b.RangeLock, now))
	}
	add(len(b.LockOrder) > 1, unlockOrderWords(b.LockOrder))
	add(b.PomodoroOn > 0, fmt.Sprintf("Pomodoro %d+%d min", b.PomodoroOn/60, b.PomodoroOff/60))
	add(b.PausedSeconds > 0, "on a break for "+secondsWords(b.PausedSeconds))
	add(b.OnBreak, "on a break")
	add(b.Scheduled, "automated")
	add(b.Lifted, "lifted by its automation now")
	add(len(b.TodayWindows) > 0, "today: "+strings.Join(b.TodayWindows, ", "))
	add(b.QuotaLimit > 0, fmt.Sprintf("allowance %d of %d min", b.QuotaUsed/60, b.QuotaLimit/60))
	add(b.QuotaOpen, "allowance session open")
	return strings.Join(parts, " · ")
}

// settingLockParts: the parts of a setting lock that hold, as words.
func settingLockParts(l guiSettingLock) []string {
	parts := []string{}
	if l.Seconds > 0 {
		parts = append(parts, "for "+secondsWords(l.Seconds))
	}
	if l.Restart {
		parts = append(parts, "until restart")
	}
	if l.CharLocked {
		parts = append(parts, "text lock")
	}
	if l.Password {
		parts = append(parts, "password")
	}
	if l.TimerAfter > 0 {
		parts = append(parts, "timer "+secondsWords(l.TimerAfter)+" after the locks before it")
	}
	if l.Relock > 0 && (l.CharLocked || l.Password) {
		parts = append(parts, "re-lock "+secondsWords(l.Relock)+" after unlocking")
	}
	if len(l.LockOrder) > 1 {
		parts = append(parts, unlockOrderWords(l.LockOrder))
	}
	return parts
}

// browserStatus is a supported browser's line in the Browsers list (the
// GTK GUI's words: they also cover a browser waiting but not found).
func browserStatus(b guiBrowser) string {
	waiting := map[string]string{
		"chrome-web-store":  "the extension's Chrome Web Store listing",
		"mozilla-signature": "Mozilla's signature on the extension",
	}[b.Waiting]
	switch {
	case waiting != "" && b.Found:
		return "Installed. Gets the extension once there is " + waiting + "; until then it is closed as a browser without it."
	case waiting != "":
		return "Not installed. Supported once there is " + waiting + "."
	case !b.Installed && b.Found:
		return "Installed, but Killer Chicken 9000 can't give it the extension yet, so it counts as an unsupported browser: closed while anything is locked."
	case !b.Installed:
		return "Not installed."
	}
	s := b.CheckIn
	switch {
	case s < 0:
		return "Installed. Extension not seen yet: open it once."
	case s < 120:
		return "Installed. Extension working."
	case s < 2*86400:
		return "Installed. Extension last seen " + secondsWords(s) + " ago."
	}
	return fmt.Sprintf("Installed. Extension last seen %d days ago.", s/86400)
}

// consequenceTitles are what bypass prevention can do (db.Consequences).
var consequenceTitles = map[string]string{
	"warning": "Show a warning", "close-tab": "Close the tab that tripped it", "close-browser": "Close the browser",
	"lock-screen": "Lock the screen", "logout": "Log out", "shutdown": "Shut down", "monk": "Monk mode",
	"mode": "Run a mode, locked, for", "custom": "Custom action",
}

// customWords is a custom action ([{"open": "..."}, {"run": "..."}]) as
// "open x; run y": each item names one thing.
func customWords(param string) string {
	if param == "" {
		return ""
	}
	var items []map[string]string
	if err := json.Unmarshal([]byte(param), &items); err != nil {
		return ""
	}
	var parts []string
	for _, item := range items {
		keys := make([]string, 0, len(item))
		for k := range item {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		if len(keys) > 0 {
			parts = append(parts, keys[0]+" "+item[keys[0]])
		}
	}
	return strings.Join(parts, "; ")
}

// stepWords is a bypass prevention step in words.
func stepWords(s db.NepsisStep) string {
	actions := make([]string, len(s.Actions))
	for i, a := range s.Actions {
		switch a.Kind {
		case "mode":
			actions[i] = fmt.Sprintf("run %s, locked, for %s", a.Param, minutesWords(int64(a.Minutes)))
		case "custom":
			actions[i] = customWords(a.Param)
			if actions[i] == "" {
				actions[i] = "a custom action"
			}
		default:
			text := a.Kind
			if t, ok := consequenceTitles[a.Kind]; ok {
				text = strings.ToLower(t)
			}
			if a.Minutes > 0 {
				text += " for " + minutesWords(int64(a.Minutes))
			}
			actions[i] = text
		}
	}
	return fmt.Sprintf("%d stopped things within %s: %s.", s.Count, minutesWords(int64(s.Minutes)), strings.Join(actions, ", "))
}

// nepsisWords is a bypass prevention setting in words: a line per step.
func nepsisWords(n db.Nepsis, count *int) string {
	if len(n.Steps) == 0 {
		return "Off."
	}
	var text string
	if len(n.Steps) == 1 {
		text = stepWords(n.Steps[0])
	} else {
		lines := make([]string, len(n.Steps))
		for i, s := range n.Steps {
			lines[i] = fmt.Sprintf("Step %d: %s", i+1, stepWords(s))
		}
		text = strings.Join(lines, "\n")
		if n.QuietMinutes > 0 {
			text += "\nFalls back a step after " + minutesWords(int64(n.QuietMinutes)) + " without tripping."
		}
	}
	if count != nil {
		text += fmt.Sprintf(" %d so far.", *count)
	}
	return text
}

// ladderWords is where a ladder stands: its step and how many events count
// towards it; "" when it is off.
func ladderWords(n db.Nepsis, level, count int) string {
	if len(n.Steps) == 0 {
		return ""
	}
	i := min(max(level, 0), len(n.Steps)-1)
	step := n.Steps[i]
	where := "bypass prevention"
	if len(n.Steps) > 1 {
		where = fmt.Sprintf("bypass prevention step %d of %d", i+1, len(n.Steps))
	}
	return fmt.Sprintf("%s: %d of %d in %s", where, count, step.Count, minutesWords(int64(step.Minutes)))
}

// windowWords: 'Mon, Tue 09:00–17:00', days from the first weekday.
func (c wordClock) windowWords(w guiWin) string {
	var days []string
	for _, d := range c.weekdays() {
		if w.Days&dayBit(d.key) != 0 {
			days = append(days, d.title)
		}
	}
	text := strings.Join(days, ", ")
	switch len(days) {
	case 7:
		text = "Every day"
	case 0:
		text = "No day"
	}
	return text + " " + c.show(w.Start, false) + "–" + c.show(w.End, true)
}

// hoursAWeek: the hours a week windows (not allow windows) cover.
func hoursAWeek(windows []guiWin) float64 {
	covered := map[[2]int]bool{}
	for _, w := range windows {
		if w.Allow {
			continue
		}
		for day := 0; day < 7; day++ {
			if w.Days&(1<<day) != 0 {
				for m := w.Start; m < w.End; m++ {
					covered[[2]int{day, m}] = true
				}
			}
		}
	}
	return float64(len(covered)) / 60
}

// scheduleSummary: a schedule's first windows in a line, and its hours a
// week.
func (c wordClock) scheduleSummary(windows []guiWin) string {
	var parts []string
	for i, w := range windows {
		if i == 3 {
			parts = append(parts, fmt.Sprintf("%d more", len(windows)-3))
			break
		}
		var names []string
		for _, d := range weekdayKeys {
			if w.Days&dayBit(d.key) != 0 {
				names = append(names, d.key)
			}
		}
		days := "daily"
		if len(names) < 7 {
			days = strings.Join(names, ",")
		}
		days = strings.ReplaceAll(strings.ReplaceAll(days, "mon,tue,wed,thu,fri", "weekdays"), "sat,sun", "weekends")
		parts = append(parts, days+" "+c.show(w.Start, false)+"–"+c.show(w.End, true))
	}
	hours := "no windows yet"
	if h := hoursAWeek(windows); h > 0 {
		hours = fmt.Sprintf("%.0f h a week", math.RoundToEven(h))
	}
	if len(parts) == 0 {
		return hours
	}
	return strings.Join(parts, ", ") + " · " + hours
}

// blockWords are a block's sentences.
func (c wordClock) blockWords(b guiBlock) guiBlockWords {
	// Its count only while it is on (Words.Nepsis in BlockView).
	var count *int
	if b.Active {
		count = &b.NepsisCount
	}
	return guiBlockWords{Pills: blockPills(b), Lock: lockWords(b), Breaks: breaksWords(b), Summary: blockSummary(b),
		Nepsis: nepsisWords(b.Nepsis, count), Ladder: ladderWords(b.Nepsis, b.NepsisLevel, b.NepsisCount),
		Windows: c.windowsWords(b.Windows)}
}

// addWordClockFlags gives cmd --clock and --first-day.
func addWordClockFlags(cmd *cobra.Command) {
	cmd.Flags().String("clock", "24", "How times are worded: 24 or 12 (hours)")
	cmd.Flags().String("first-day", "monday", "The week's first day, for days in words: monday or sunday")
}

// wordClockFlags reads --clock and --first-day.
func wordClockFlags(cmd *cobra.Command) (wordClock, error) {
	clock, _ := cmd.Flags().GetString("clock")
	first, _ := cmd.Flags().GetString("first-day")
	c := wordClock{twelve: clock == "12"}
	if clock != "12" && clock != "24" {
		return c, fmt.Errorf("--clock is 24 or 12, not %q", clock)
	}
	switch first {
	case "monday":
	case "sunday":
		c.firstDay = 6
	default:
		return c, fmt.Errorf("--first-day is monday or sunday, not %q", first)
	}
	return c, nil
}

// addWords fills in the state's sentences.
func (s *guiState) addWords(c wordClock) {
	for i := range s.Blocks {
		s.Blocks[i].Words = c.blockWords(s.Blocks[i])
	}
	for i := range s.Schedules {
		sc := &s.Schedules[i]
		sc.Summary, sc.WindowWords = c.scheduleSummary(sc.Windows), c.windowsWords(sc.Windows)
	}
	for i := range s.Modes {
		m := &s.Modes[i]
		m.Summary, m.WindowWords = c.scheduleSummary(m.Windows), c.windowsWords(m.Windows)
	}
	for i := range s.Browsers {
		s.Browsers[i].Status = browserStatus(s.Browsers[i])
	}
	count := s.NepsisCount
	s.NepsisWords = nepsisWords(s.Nepsis, &count)
	s.NepsisLadder = ladderWords(s.Nepsis, s.NepsisLevel, s.NepsisCount)
}

func (c wordClock) windowsWords(windows []guiWin) []string {
	out := make([]string, len(windows))
	for i, w := range windows {
		out[i] = c.windowWords(w)
	}
	return out
}

// guiWordsCmd words a state as gui-state does, read from standard input
// (with --stats, a `stats --json` output as it words one): the Windows
// GUI's fake kc9k words its fixtures and the states its tests change with
// it (W60 (12)), so those tests show the CLI's words, not copies of them.
var guiWordsCmd = &cobra.Command{
	Use:    "gui-words",
	Short:  "Internal: word a gui-state JSON read on stdin (for the GUIs' test fakes)",
	Hidden: true,
	Args:   cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out := json.NewEncoder(cmd.OutOrStdout())
		out.SetEscapeHTML(false)
		if stats, _ := cmd.Flags().GetBool("stats"); stats {
			var s statsOutput
			if err := json.NewDecoder(stdinLines).Decode(&s); err != nil {
				return fmt.Errorf("gui-words --stats reads a stats --json output: %w", err)
			}
			top, _ := cmd.Flags().GetInt("top")
			s.statsWords = wordStats(s.Rows, s.Since, s.Until, top, enforce.Day(time.Now()))
			return out.Encode(s)
		}
		c, err := wordClockFlags(cmd)
		if err != nil {
			return err
		}
		var state guiState
		if err := json.NewDecoder(stdinLines).Decode(&state); err != nil {
			return fmt.Errorf("gui-words reads a gui-state JSON: %w", err)
		}
		state.addWords(c)
		return out.Encode(state)
	},
}

func init() {
	addWordClockFlags(guiWordsCmd)
	guiWordsCmd.Flags().Bool("stats", false, "Word a stats --json output instead")
	guiWordsCmd.Flags().Int("top", 15, "With --stats: the top lists' length")
	accessExempt = append(accessExempt, "gui-words")
	rootCmd.AddCommand(guiWordsCmd)
}
