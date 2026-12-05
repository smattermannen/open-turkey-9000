// Package schedule holds the pure time logic for recurring block windows,
// shared by the CLI (parsing/formatting user input) and the daemon (deciding
// whether a window is active right now).
//
// A window is a set of weekdays plus a start and end time-of-day. Windows are
// same-day only (start must be before end; the end may be 24:00); an overnight
// span like 22:00–06:00 is expressed as two windows. Keeping it same-day avoids
// ambiguous "which day does the mask refer to" logic and keeps the daemon's
// decision trivial to reason about.
//
// A window is either a block window (the block is on while it is open) or an
// allow window (the block is on at all times except while one is open). See
// Enforced.
package schedule

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Day bits. These match time.Weekday (Sunday = 0) shifted into a bitmask.
const (
	Sunday    = 1 << time.Sunday
	Monday    = 1 << time.Monday
	Tuesday   = 1 << time.Tuesday
	Wednesday = 1 << time.Wednesday
	Thursday  = 1 << time.Thursday
	Friday    = 1 << time.Friday
	Saturday  = 1 << time.Saturday

	Weekdays = Monday | Tuesday | Wednesday | Thursday | Friday
	Weekend  = Saturday | Sunday
	AllDays  = Weekdays | Weekend
)

// Window is a recurring window: the days it applies and the minute-of-day
// range [Start, End) it covers.
type Window struct {
	Days  int  // bitmask of day constants
	Start int  // minutes since midnight, inclusive
	End   int  // minutes since midnight, exclusive (up to 1440, i.e. 24:00)
	Allow bool // allow window (a gap in an always-on block) instead of a block window
}

// String renders the window as shown to users, e.g. "weekdays 09:00-17:00" or
// "allow fri,sat 18:00-24:00".
func (w Window) String() string {
	s := fmt.Sprintf("%s %s-%s", FormatDays(w.Days), FormatMinutes(w.Start), FormatMinutes(w.End))
	if w.Allow {
		s = "allow " + s
	}
	return s
}

// Overlaps reports whether two windows share a minute of some day
// (R-SCHED-2: one block's windows never overlap).
func (w Window) Overlaps(o Window) bool {
	return w.Days&o.Days != 0 && w.Start < o.End && o.Start < w.End
}

// Step is the grain of window times, in minutes (§3.6).
const Step = 5

// CheckStep refuses window times off the 5-minute grid (§3.6).
func (w Window) CheckStep() error {
	if w.Start%Step != 0 || w.End%Step != 0 {
		return fmt.Errorf("window times go in %d-minute steps (e.g. 09:05, not 09:03)", Step)
	}
	return nil
}

// ActiveAt reports whether the window covers the instant t.
func (w Window) ActiveAt(t time.Time) bool {
	if w.Days&(1<<uint(t.Weekday())) == 0 {
		return false
	}
	m := t.Hour()*60 + t.Minute()
	return m >= w.Start && m < w.End
}

// Enforced reports whether a block with the windows ws should be on at t: when
// any block window is open, or when it has allow windows and none of them is
// open. A block with no windows is never enforced by its schedule.
func Enforced(ws []Window, t time.Time) bool {
	hasAllow, inAllow := false, false
	for _, w := range ws {
		if !w.Allow {
			if w.ActiveAt(t) {
				return true
			}
			continue
		}
		hasAllow = true
		if w.ActiveAt(t) {
			inAllow = true
		}
	}
	return hasAllow && !inAllow
}

// EnforcedWithin reports whether Enforced(ws, ·) holds at any instant in
// [t, t+lead] (exact, since windows have minute granularity).
func EnforcedWithin(ws []Window, t time.Time, lead time.Duration) bool {
	for d := time.Duration(0); d <= lead; d += time.Minute {
		if Enforced(ws, t.Add(d)) {
			return true
		}
	}
	return false
}

// Weakens reports whether replacing the windows from with to would leave the
// block off at some instant in [t, t+lead] when it would otherwise be on. The
// CLI refuses such schedule changes (adding an allow window, removing a block
// window or the last allow window) within EditFreeze, so changing a schedule
// can't end a block early or keep it from starting.
func Weakens(from, to []Window, t time.Time, lead time.Duration) bool {
	for d := time.Duration(0); d <= lead; d += time.Minute {
		at := t.Add(d)
		if Enforced(from, at) && !Enforced(to, at) {
			return true
		}
	}
	return false
}

// EditFreeze was the built-in lead time before a window during which its
// block couldn't be weakened. Locks chosen by the user replaced it (schedule
// locks, R-LOCK-10); upgrades give older schedules a lock with this lead.
const EditFreeze = 2 * time.Hour

// ActiveWithin reports whether the window is open at any instant in
// [t, t+lead]. Windows have minute granularity, so checking each minute in the
// range is exact.
func (w Window) ActiveWithin(t time.Time, lead time.Duration) bool {
	for d := time.Duration(0); d <= lead; d += time.Minute {
		if w.ActiveAt(t.Add(d)) {
			return true
		}
	}
	return false
}

// dayNames maps the abbreviations users type to day bits.
var dayNames = map[string]int{
	"sun": Sunday, "mon": Monday, "tue": Tuesday, "wed": Wednesday,
	"thu": Thursday, "fri": Friday, "sat": Saturday,
}

// orderedDays is used when formatting a mask back to text.
var orderedDays = []struct {
	name string
	bit  int
}{
	{"mon", Monday}, {"tue", Tuesday}, {"wed", Wednesday}, {"thu", Thursday},
	{"fri", Friday}, {"sat", Saturday}, {"sun", Sunday},
}

// ParseDays turns a day specification into a bitmask. Accepted forms:
//
//	"daily" / "everyday" / "all"     → every day
//	"weekdays"                       → Mon–Fri
//	"weekends"                       → Sat, Sun
//	"mon-fri"                        → a range
//	"mon,wed,fri"                    → a list
//
// Ranges and lists may be combined with commas (e.g. "mon-thu,sun").
func ParseDays(spec string) (int, error) {
	spec = strings.ToLower(strings.TrimSpace(spec))
	if spec == "" {
		return 0, fmt.Errorf("empty day specification")
	}
	switch spec {
	case "daily", "everyday", "all":
		return AllDays, nil
	case "weekdays", "weekday":
		return Weekdays, nil
	case "weekends", "weekend":
		return Weekend, nil
	}

	mask := 0
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.Contains(part, "-") {
			ends := strings.SplitN(part, "-", 2)
			from, ok1 := dayNames[strings.TrimSpace(ends[0])]
			to, ok2 := dayNames[strings.TrimSpace(ends[1])]
			if !ok1 || !ok2 {
				return 0, fmt.Errorf("invalid day range %q", part)
			}
			mask |= dayRange(from, to)
		} else {
			bit, ok := dayNames[part]
			if !ok {
				return 0, fmt.Errorf("invalid day %q (use mon,tue,...,sun)", part)
			}
			mask |= bit
		}
	}
	if mask == 0 {
		return 0, fmt.Errorf("no valid days in %q", spec)
	}
	return mask, nil
}

// dayRange returns the bitmask covering from..to inclusive, walking the week
// forward from `from` (so "fri-mon" wraps across the weekend).
func dayRange(from, to int) int {
	// Convert bits back to weekday indices.
	start := bitIndex(from)
	end := bitIndex(to)
	mask := 0
	for i := 0; i < 7; i++ {
		d := (start + i) % 7
		mask |= 1 << uint(d)
		if d == end {
			break
		}
	}
	return mask
}

func bitIndex(bit int) int {
	for i := 0; i < 7; i++ {
		if bit == 1<<uint(i) {
			return i
		}
	}
	return 0
}

// FormatDays renders a mask back to a compact, human-readable string.
func FormatDays(mask int) string {
	switch mask {
	case AllDays:
		return "daily"
	case Weekdays:
		return "weekdays"
	case Weekend:
		return "weekends"
	}
	var parts []string
	for _, d := range orderedDays {
		if mask&d.bit != 0 {
			parts = append(parts, d.name)
		}
	}
	return strings.Join(parts, ",")
}

// clockText is a typed time of day: "18:00", "18.00", "6:30 pm", "6pm",
// "12:00 AM" (W60 (12): the GUIs pass times as typed, 12-hour ones too).
var clockText = regexp.MustCompile(`^(\d{1,2})(?:[:.](\d{2}))?\s*([ap]\.?m\.?)?$`)

// parseClock reads a typed time of day: minutes since midnight, and
// whether it was written with AM or PM.
func parseClock(s string) (minute int, twelve bool, err error) {
	text := strings.ToLower(strings.TrimSpace(s))
	m := clockText.FindStringSubmatch(text)
	if m == nil || (m[2] == "" && m[3] == "") {
		return 0, false, fmt.Errorf("invalid time %q (want HH:MM, or 6:30 pm)", s)
	}
	h, _ := strconv.Atoi(m[1])
	min := 0
	if m[2] != "" {
		min, _ = strconv.Atoi(m[2])
	}
	if m[3] != "" {
		if h < 1 || h > 12 {
			return 0, false, fmt.Errorf("invalid hour in %q (1 to 12 with AM or PM)", s)
		}
		h %= 12
		if m[3][0] == 'p' {
			h += 12
		}
	}
	if h > 23 {
		return 0, false, fmt.Errorf("invalid hour in %q", s)
	}
	if min > 59 {
		return 0, false, fmt.Errorf("invalid minute in %q", s)
	}
	return h*60 + min, m[3] != "", nil
}

// ParseTimeOfDay parses a time of day ("09:30", "9:30 pm", "6pm") into
// minutes since midnight.
func ParseTimeOfDay(s string) (int, error) {
	m, _, err := parseClock(s)
	return m, err
}

// ParseEndTime is ParseTimeOfDay for a window's end, which may also be
// "24:00" or, on a 12-hour clock, "12:00 AM" (the end of the day), so a
// window can run up to midnight with no gap.
func ParseEndTime(s string) (int, error) {
	if strings.TrimSpace(s) == "24:00" {
		return 24 * 60, nil
	}
	m, twelve, err := parseClock(s)
	if err == nil && m == 0 && twelve {
		return 24 * 60, nil
	}
	return m, err
}

// FormatMinutes renders minutes-since-midnight as "HH:MM".
func FormatMinutes(m int) string {
	return fmt.Sprintf("%02d:%02d", m/60, m%60)
}
