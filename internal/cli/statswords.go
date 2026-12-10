// statswords.go — the words the Statistics page and the dashboard show
// (R-GUI-1, SPEC §6 2026-12-05 later, ROADMAP W60 (12)): `stats --json`
// carries them, so both GUIs show the CLI's totals, charts' values and
// time frame without adding up or wording anything themselves.
package cli

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/smattermannen/kc9k/internal/db"
)

// statsKinds are the kinds the Statistics page shows (§4.9).
var statsKinds = []string{db.UsageSite, db.UsageApp, db.UsageBlocked}

// statsSeries is how many names the daily chart colours; the rest is Other.
const statsSeries = 7

// statsOther names the rest of a day's stack.
const statsOther = "Other"

// statsWords is what both GUIs show from a time frame's rows.
type statsWords struct {
	Frame string                    `json:"frame_words"` // the time frame: 2 – 16 Nov 2026
	Kinds map[string]statsKindWords `json:"kinds"`       // site, app, blocked
	Today statsToday                `json:"today"`       // the dashboard (today in the frame)
}

// statsKindWords is a kind over the time frame: its tiles, the most used
// (--top), and the daily chart.
type statsKindWords struct {
	Total        int64       `json:"total"`
	TotalWords   string      `json:"total_words"`
	Average      int64       `json:"average"` // a day
	AverageWords string      `json:"average_words"`
	Count        int         `json:"count"` // different names
	Top          []statsItem `json:"top"`
	// Series: the names the daily chart colours, the most used first
	// (at most seven of Top); a day's other names add up to Other.
	Series []string    `json:"series"`
	Days   []statsDay  `json:"days"`
	Axis   []statsTick `json:"axis"` // the daily chart's gridlines, from 0
}

// statsItem is a name and its time (or count) in a top list.
type statsItem struct {
	Name    string `json:"name"`
	Seconds int64  `json:"seconds"`
	Words   string `json:"words"`
	Tip     string `json:"tip"` // with its share of the listed total
}

// statsDay is a day of the daily chart.
type statsDay struct {
	Day     string           `json:"day"`
	Label   string           `json:"label"` // under its bar: Mon, or 7 Dec past a week
	Seconds int64            `json:"seconds"`
	Words   string           `json:"words"`
	Parts   map[string]int64 `json:"parts"` // Series names and Other
	Tip     string           `json:"tip"`
}

// statsTick is a gridline: its value and its words.
type statsTick struct {
	Value int64  `json:"value"`
	Words string `json:"words"`
}

// statsToday is the dashboard's statistics: today's time on websites and
// apps, and the five most used of either.
type statsToday struct {
	Sites      int64       `json:"sites"`
	SitesWords string      `json:"sites_words"`
	Apps       int64       `json:"apps"`
	AppsWords  string      `json:"apps_words"`
	Top        []statsItem `json:"top"`
}

// statsValueWords words a kind's value: times blocked are counts (§4.9).
func statsValueWords(kind string, v int64) string {
	if kind == db.UsageBlocked || kind == db.UsageBlockedBlock {
		return fmt.Sprintf("%d×", v)
	}
	return formatSpent(v)
}

// frameWords is a time frame in words: 2 – 16 Nov 2026, 28 Oct – 3 Nov 2026.
func frameWords(first, last time.Time) string {
	full := func(t time.Time) string { return t.Format("2 Jan 2006") }
	switch {
	case first.Equal(last):
		return full(first)
	case first.Year() != last.Year():
		return full(first) + " – " + full(last)
	case first.Month() != last.Month():
		return first.Format("2 Jan") + " – " + full(last)
	}
	return fmt.Sprintf("%d – %s", first.Day(), full(last))
}

// statsStep is a round gridline step in seconds (or counts) for the axis.
func statsStep(maximum int64) int64 {
	for _, step := range []int64{60, 300, 600, 900, 1800, 3600, 7200, 10800, 21600} {
		if float64(maximum)/float64(step) <= 4 {
			return step
		}
	}
	return 43200
}

// topItems words the most used, each with its share of the listed total.
func topItems(kind string, totals map[string]int64, names []string) []statsItem {
	var listed int64
	for _, n := range names {
		listed += totals[n]
	}
	if listed == 0 {
		listed = 1
	}
	out := make([]statsItem, len(names))
	for i, n := range names {
		w := statsValueWords(kind, totals[n])
		share := int64(math.Round(100 * float64(totals[n]) / float64(listed)))
		out[i] = statsItem{Name: n, Seconds: totals[n], Words: w, Tip: fmt.Sprintf("%s: %s (%d%% of the listed total)", n, w, share)}
	}
	return out
}

// ranked is the names by total, most first, then by name.
func ranked(totals map[string]int64) []string {
	names := make([]string, 0, len(totals))
	for n := range totals {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool {
		if totals[names[i]] != totals[names[j]] {
			return totals[names[i]] > totals[names[j]]
		}
		return names[i] < names[j]
	})
	return names
}

// wordStats words a time frame's rows (since..until, both days included)
// for the GUIs: top is how many names the top lists hold; today is
// today's day.
func wordStats(rows []db.UsageRow, since, until string, top int, today string) statsWords {
	first, _ := time.ParseInLocation("2006-01-02", since, time.Local)
	last, _ := time.ParseInLocation("2006-01-02", until, time.Local)
	var days []time.Time
	for d := first; !d.After(last); d = d.AddDate(0, 0, 1) {
		days = append(days, d)
	}
	out := statsWords{Frame: frameWords(first, last), Kinds: map[string]statsKindWords{}}
	for _, kind := range statsKinds {
		out.Kinds[kind] = wordKind(rows, kind, days, top)
	}
	// The dashboard: today's rows, websites and apps (§4.1).
	todayTotals := map[string]int64{}
	for _, r := range rows {
		if r.Day != today {
			continue
		}
		switch r.Kind {
		case db.UsageSite:
			out.Today.Sites += r.Seconds
		case db.UsageApp:
			out.Today.Apps += r.Seconds
		default:
			continue
		}
		todayTotals[r.Name] += r.Seconds
	}
	out.Today.SitesWords, out.Today.AppsWords = formatSpent(out.Today.Sites), formatSpent(out.Today.Apps)
	names := ranked(todayTotals)
	out.Today.Top = topItems(db.UsageSite, todayTotals, names[:min(5, len(names))])
	return out
}

func wordKind(rows []db.UsageRow, kind string, days []time.Time, top int) statsKindWords {
	perDay := map[string]int64{}
	byName := map[string]map[string]int64{}
	totals := map[string]int64{}
	inFrame := map[string]bool{}
	for _, d := range days {
		inFrame[d.Format("2006-01-02")] = true
	}
	for _, r := range rows {
		if r.Kind != kind || !inFrame[r.Day] {
			continue
		}
		perDay[r.Day] += r.Seconds
		if byName[r.Day] == nil {
			byName[r.Day] = map[string]int64{}
		}
		byName[r.Day][r.Name] += r.Seconds
		totals[r.Name] += r.Seconds
	}
	var total int64
	for _, v := range perDay {
		total += v
	}
	n := int64(max(len(days), 1))
	k := statsKindWords{Total: total, TotalWords: statsValueWords(kind, total), Average: total / n,
		AverageWords: statsValueWords(kind, total/n), Count: len(totals)}
	names := ranked(totals)
	k.Top = topItems(kind, totals, names[:min(max(top, 0), len(names))])
	for _, it := range k.Top[:min(statsSeries, len(k.Top))] {
		k.Series = append(k.Series, it.Name)
	}
	coloured := map[string]bool{}
	for _, s := range k.Series {
		coloured[s] = true
	}
	var maximum int64 = 60
	for _, d := range days {
		key := d.Format("2006-01-02")
		day := statsDay{Day: key, Label: d.Format("Mon"), Seconds: perDay[key], Words: statsValueWords(kind, perDay[key]), Parts: map[string]int64{}}
		if len(days) > 7 {
			day.Label = d.Format("2 Jan")
		}
		for _, s := range k.Series {
			day.Parts[s] = byName[key][s]
		}
		for name, v := range byName[key] {
			if !coloured[name] {
				day.Parts[statsOther] += v
			}
		}
		// Its tip: the day and its total, then each part, the most first.
		var parts []string
		for _, name := range append(append([]string{}, k.Series...), statsOther) {
			if v := day.Parts[name]; v > 0 {
				parts = append(parts, name)
			}
		}
		sort.SliceStable(parts, func(i, j int) bool { return day.Parts[parts[i]] > day.Parts[parts[j]] })
		words := make([]string, len(parts))
		for i, name := range parts {
			words[i] = name + " " + statsValueWords(kind, day.Parts[name])
		}
		day.Tip = d.Format("Mon 2 Jan") + ": " + day.Words
		if len(words) > 0 {
			day.Tip += " (" + strings.Join(words, ", ") + ")"
		}
		k.Days = append(k.Days, day)
		maximum = max(maximum, perDay[key])
	}
	step := statsStep(maximum)
	topValue := (maximum + step - 1) / step * step
	for v := int64(0); v <= topValue; v += step {
		w := "0"
		if v > 0 {
			w = statsValueWords(kind, v)
		}
		k.Axis = append(k.Axis, statsTick{Value: v, Words: w})
	}
	return k
}
