// guiparse.go — `kc9k gui-parse`, for the graphical interfaces (R-GUI-1,
// SPEC §6 2026-12-05 later, ROADMAP W60 (12)): the GTK and Windows GUIs
// send what a person typed in a length, number, time or entry field and
// show what comes back: the value, its words, or what's wrong. The fields
// and the commands then read typed text one way, the CLI's.
//
//	echo '[{"kind":"length","text":"2h 30m","min":60}]' | kc9k gui-parse --clock 12
//	→ [{"value":9000,"arg":"150m","words":"2 hours 30 minutes"}]
package cli

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/smattermannen/kc9k/internal/db"
	"github.com/smattermannen/kc9k/internal/schedule"
	"github.com/spf13/cobra"
)

// guiParseRequest is one field's text and its rules.
type guiParseRequest struct {
	// Kind: length (days, hours, minutes; R-GUI-1), number (a whole
	// number), time (a time of day), end (a window's end: 24:00 or
	// 12:00 AM is midnight), entries (typed list entries, split).
	Kind string `json:"kind"`
	Text string `json:"text"`
	// Min and Max: seconds for a length, the bounds for a number; Max 0 is
	// no maximum for a length.
	Min int64 `json:"min,omitempty"`
	Max int64 `json:"max,omitempty"`
	// Zero: what an empty or 0 length means ("No re-lock"); "" when 0
	// isn't allowed.
	Zero string `json:"zero,omitempty"`
	// Bare: what a number alone counts in, for a length (60: minutes,
	// the default; 1: seconds).
	Bare int64 `json:"bare,omitempty"`
	// WhyMax is said after a length's maximum.
	WhyMax string `json:"why_max,omitempty"`
	// Phrases: entries are phrases, one per field (not split at spaces).
	Phrases bool `json:"phrases,omitempty"`
}

// guiParseResult is what the field shows: Problem, or the value and its
// words. Arg is the value as the commands take it ("150m", "45s",
// "18:30").
type guiParseResult struct {
	Problem string   `json:"problem,omitempty"`
	Value   int64    `json:"value"`
	Arg     string   `json:"arg,omitempty"`
	Words   string   `json:"words,omitempty"`
	Entries []string `json:"entries,omitempty"`
}

var guiParseCmd = &cobra.Command{
	Use:    "gui-parse",
	Short:  "Internal: read typed fields for the graphical interfaces (JSON on stdin)",
	Hidden: true,
	Args:   cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		// One line of JSON, read as the other commands read standard
		// input (forwarded by the Windows service too).
		line, err := stdinLines.ReadString('\n')
		if err != nil && line == "" {
			return fmt.Errorf("gui-parse reads a JSON list of fields on one line: %w", err)
		}
		var requests []guiParseRequest
		if err := json.Unmarshal([]byte(line), &requests); err != nil {
			return fmt.Errorf("gui-parse reads a JSON list of fields: %w", err)
		}
		clock, _ := cmd.Flags().GetString("clock")
		results := make([]guiParseResult, len(requests))
		for i, r := range requests {
			results[i] = guiParse(r, clock == "12")
		}
		out := json.NewEncoder(cmd.OutOrStdout())
		out.SetEscapeHTML(false)
		return out.Encode(results)
	},
}

func init() {
	guiParseCmd.Flags().String("clock", "24", "How times are worded: 24 or 12 (hours)")
	accessExempt = append(accessExempt, "gui-parse")
	rootCmd.AddCommand(guiParseCmd)
}

func guiParse(r guiParseRequest, twelve bool) guiParseResult {
	switch r.Kind {
	case "length":
		return guiParseLength(r)
	case "number":
		return guiParseNumber(r)
	case "time", "end":
		return guiParseTime(r, twelve)
	case "entries":
		return guiParseEntries(r)
	}
	return guiParseResult{Problem: fmt.Sprintf("unknown kind %q", r.Kind)}
}

// lengthExamples are said when a length can't be read.
const lengthExamples = "45m, 2h 30m, 3d or 1w"

var bareNumber = regexp.MustCompile(`^\d+(?:[.,]\d+)?$`)

func guiParseLength(r guiParseRequest) guiParseResult {
	bare := r.Bare
	if bare == 0 {
		bare = 60
	}
	unreadable := guiParseResult{Problem: "Type a length such as " + lengthExamples + "."}
	if bare == 1 {
		unreadable.Problem = "Type a length such as 30s, 90s or 2m."
	}
	text := strings.TrimSpace(r.Text)
	var seconds int64
	switch {
	case text == "":
	case bareNumber.MatchString(text):
		n, err := strconv.ParseFloat(strings.Replace(text, ",", ".", 1), 64)
		if err != nil || n*float64(bare) >= math.MaxInt64/float64(time.Second) {
			return unreadable
		}
		seconds = int64(math.RoundToEven(n * float64(bare)))
	default:
		d, err := parseUserDuration(text)
		if err != nil || d < 0 {
			return unreadable
		}
		seconds = int64(d.Round(time.Second) / time.Second)
	}
	if seconds == 0 && r.Zero != "" {
		words := ""
		if text != "" {
			words = r.Zero
		}
		return guiParseResult{Value: 0, Arg: "0", Words: words}
	}
	if seconds < r.Min || seconds == 0 {
		return guiParseResult{Problem: "At least " + lengthWords(max(r.Min, bare)) + "."}
	}
	if bare == 60 && seconds%60 != 0 {
		return guiParseResult{Problem: "Use whole minutes (the commands take minutes)."}
	}
	if r.Max > 0 && seconds > r.Max {
		p := "At most " + lengthWords(r.Max) + "."
		if r.WhyMax != "" {
			p += " " + r.WhyMax
		}
		return guiParseResult{Problem: p}
	}
	arg := fmt.Sprintf("%ds", seconds)
	if bare == 60 {
		arg = fmt.Sprintf("%dm", seconds/60)
	}
	return guiParseResult{Value: seconds, Arg: arg, Words: lengthWords(seconds)}
}

// lengthWords writes seconds for people: "2 days 4 hours", "1 minute 30
// seconds", "45 seconds".
func lengthWords(seconds int64) string {
	seconds = max(seconds, 0)
	var parts []string
	for _, u := range []struct {
		size int64
		unit string
	}{{86400, "day"}, {3600, "hour"}, {60, "minute"}, {1, "second"}} {
		n := seconds / u.size
		seconds %= u.size
		if n == 1 {
			parts = append(parts, "1 "+u.unit)
		} else if n > 1 {
			parts = append(parts, fmt.Sprintf("%d %ss", n, u.unit))
		}
	}
	if len(parts) == 0 {
		return "0 seconds"
	}
	return strings.Join(parts, " ")
}

func guiParseNumber(r guiParseRequest) guiParseResult {
	text := strings.ReplaceAll(strings.TrimSpace(r.Text), " ", "")
	n, err := strconv.ParseInt(text, 10, 64)
	if err != nil || strings.ContainsAny(text, "+-") {
		return guiParseResult{Problem: fmt.Sprintf("Type a whole number from %d to %d.", r.Min, r.Max)}
	}
	if n < r.Min {
		return guiParseResult{Problem: fmt.Sprintf("At least %d.", r.Min)}
	}
	if n > r.Max {
		return guiParseResult{Problem: fmt.Sprintf("At most %d.", r.Max)}
	}
	return guiParseResult{Value: n, Arg: strconv.FormatInt(n, 10), Words: strconv.FormatInt(n, 10)}
}

func guiParseTime(r guiParseRequest, twelve bool) guiParseResult {
	parse := schedule.ParseTimeOfDay
	if r.Kind == "end" {
		parse = schedule.ParseEndTime
	}
	minute, err := parse(r.Text)
	if err != nil {
		example := "18:00"
		if twelve {
			example = "6:00 PM"
		}
		return guiParseResult{Problem: "Type a time of day such as " + example + "."}
	}
	return guiParseResult{Value: int64(minute), Arg: schedule.FormatMinutes(minute), Words: clockWords(minute, twelve, r.Kind == "end")}
}

// clockWords shows minutes after midnight by the person's clock: "18:30"
// or "6:30 PM"; a window's end at midnight is "24:00" or "12:00 AM".
func clockWords(minute int, twelve, end bool) string {
	if !(end && minute >= 24*60) {
		minute = ((minute % 1440) + 1440) % 1440
	}
	if !twelve {
		return schedule.FormatMinutes(minute)
	}
	minute %= 1440
	h, m := minute/60, minute%60
	half := "AM"
	if h >= 12 {
		half = "PM"
	}
	if h%12 == 0 {
		return fmt.Sprintf("12:%02d %s", m, half)
	}
	return fmt.Sprintf("%d:%02d %s", h%12, m, half)
}

func guiParseEntries(r guiParseRequest) guiParseResult {
	var entries []string
	if r.Phrases {
		if t := strings.TrimSpace(r.Text); t != "" {
			entries = []string{t}
		}
	} else {
		entries = splitTypedEntries(r.Text)
	}
	if len(entries) == 0 {
		return guiParseResult{Problem: "Type an entry."}
	}
	return guiParseResult{Value: int64(len(entries)), Entries: entries}
}

// loneGroup is a bracket group with nothing else, "(a, b)" or "(a):2".
var loneGroup = regexp.MustCompile(`^\([^()]*\)(:\d+)?$`)

// splitTypedEntries splits typed entries: one per line, and a line at
// spaces when every part is an address or a word combination (§4.3 Add:
// several at once), as the extension's kc9kCombination reads them. A line
// with plain words is one entry, words and spaces as typed ("true name",
// owner 2026-12-15).
func splitTypedEntries(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		parts := splitTypedLine(line)
		if len(parts) > 1 && !slices.ContainsFunc(parts, func(p string) bool { return !addressLike(p) }) {
			out = append(out, parts...)
		} else if line := strings.Join(strings.Fields(line), " "); line != "" {
			out = append(out, line)
		}
	}
	return out
}

// addressLike is a typed part that is no plain word: an address, a
// pattern or a word combination.
func addressLike(part string) bool {
	return strings.ContainsAny(part, "./*:()")
}

func splitTypedLine(text string) []string {
	var parts []string
	var current strings.Builder
	depth := 0
	for _, c := range text {
		if unicode.IsSpace(c) && depth == 0 {
			if current.Len() > 0 {
				parts = append(parts, current.String())
			}
			current.Reset()
			continue
		}
		switch c {
		case '(':
			depth++
		case ')':
			depth = max(depth-1, 0)
		}
		current.WriteRune(c)
	}
	if current.Len() > 0 {
		parts = append(parts, current.String())
	}
	lone := func(part string) bool {
		if !loneGroup.MatchString(part) {
			return false
		}
		_, ok := db.ParseCombination(part)
		return !ok
	}
	var out []string
	for _, part := range parts {
		if n := len(out); n > 0 {
			last := out[n-1]
			if ((strings.HasPrefix(part, "(") || strings.HasPrefix(part, ":")) && strings.Contains(last, ")")) ||
				lone(last) || (lone(part) && !strings.Contains(last, "(")) {
				out[n-1] = last + " " + part
				continue
			}
		}
		out = append(out, part)
	}
	return out
}
