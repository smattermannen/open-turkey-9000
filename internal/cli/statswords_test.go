package cli

import (
	"bufio"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/smattermannen/kc9k/internal/db"
	"github.com/smattermannen/kc9k/internal/enforce"
)

// W60 (12): the Statistics page's and the dashboard's words are the CLI's
// (the sums and words both GUIs made from the rows).
func TestStatsWords(t *testing.T) {
	rows := []db.UsageRow{
		{Day: "2026-11-02", Kind: db.UsageSite, Name: "a.com", Seconds: 3 * 3600},
		{Day: "2026-11-02", Kind: db.UsageSite, Name: "b.com", Seconds: 600},
		{Day: "2026-11-03", Kind: db.UsageSite, Name: "a.com", Seconds: 3600},
		{Day: "2026-11-03", Kind: db.UsageSite, Name: "c.com", Seconds: 45},
		{Day: "2026-11-03", Kind: db.UsageApp, Name: "steam.exe", Seconds: 1800},
		{Day: "2026-11-03", Kind: db.UsageBlocked, Name: "x.com", Seconds: 3},
		{Day: "2026-11-09", Kind: db.UsageSite, Name: "late.com", Seconds: 60}, // after the frame
	}
	w := wordStats(rows, "2026-11-02", "2026-11-04", 2, "2026-11-03")
	if w.Frame != "2 – 4 Nov 2026" {
		t.Errorf("frame %q", w.Frame)
	}
	site := w.Kinds[db.UsageSite]
	if site.Total != 4*3600+645 || site.TotalWords != "4h 10m" || site.AverageWords != "1h 23m" || site.Count != 3 {
		t.Errorf("site tiles %+v", site)
	}
	if len(site.Top) != 2 || site.Top[0].Name != "a.com" || site.Top[0].Words != "4h 00m" ||
		site.Top[0].Tip != "a.com: 4h 00m (96% of the listed total)" || site.Top[1].Name != "b.com" {
		t.Errorf("top %+v", site.Top)
	}
	if !reflect.DeepEqual(site.Series, []string{"a.com", "b.com"}) {
		t.Errorf("series %v", site.Series)
	}
	if len(site.Days) != 3 || site.Days[0].Label != "Mon" || site.Days[2].Seconds != 0 || site.Days[2].Tip != "Wed 4 Nov: 0s" {
		t.Errorf("days %+v", site.Days)
	}
	d := site.Days[1]
	if !reflect.DeepEqual(d.Parts, map[string]int64{"a.com": 3600, "b.com": 0, "Other": 45}) ||
		d.Tip != "Tue 3 Nov: 1h 00m (a.com 1h 00m, Other 45s)" || d.Words != "1h 00m" {
		t.Errorf("a day %+v", d)
	}
	// Gridlines: 3h 10m at most, a step of an hour.
	if len(site.Axis) != 5 || site.Axis[0].Words != "0" || site.Axis[1] != (statsTick{3600, "1h 00m"}) || site.Axis[4].Value != 4*3600 {
		t.Errorf("axis %+v", site.Axis)
	}
	blocked := w.Kinds[db.UsageBlocked]
	if blocked.TotalWords != "3×" || blocked.AverageWords != "1×" || blocked.Top[0].Words != "3×" || blocked.Axis[1].Words != "60×" {
		t.Errorf("blocked are counts %+v", blocked)
	}
	if w.Today.SitesWords != "1h 00m" || w.Today.AppsWords != "30m" || len(w.Today.Top) != 3 ||
		w.Today.Top[0].Name != "a.com" || w.Today.Top[1].Name != "steam.exe" {
		t.Errorf("today %+v", w.Today)
	}
	// Past a week, days are labelled by date; one day is a date alone.
	long := wordStats(nil, "2026-10-28", "2026-11-05", 5, "")
	if long.Frame != "28 Oct – 5 Nov 2026" || long.Kinds[db.UsageApp].Days[0].Label != "28 Oct" {
		t.Errorf("long frame %q %q", long.Frame, long.Kinds[db.UsageApp].Days[0].Label)
	}
	if got := frameWords(time.Date(2025, 12, 30, 0, 0, 0, 0, time.Local), time.Date(2026, 1, 2, 0, 0, 0, 0, time.Local)); got != "30 Dec 2025 – 2 Jan 2026" {
		t.Errorf("across years %q", got)
	}
	if got := wordStats(nil, "2026-11-02", "2026-11-02", 5, "").Frame; got != "2 Nov 2026" {
		t.Errorf("one day %q", got)
	}
}

// stats --json carries the words, and gui-words --stats words its output
// the same way (the Windows fake moves its fixture's days to today).
func TestStatsJSONWords(t *testing.T) {
	d := testDB(t)
	today := enforce.Day(time.Now())
	if err := d.AddUsage(today, db.UsageSite, "a.com", 125); err != nil {
		t.Fatal(err)
	}
	out := capture(t, "stats", "--json", "--days", "3", "--top", "5")
	var got struct {
		Rows  []db.UsageRow             `json:"rows"`
		Frame string                    `json:"frame_words"`
		Kinds map[string]statsKindWords `json:"kinds"`
		Today statsToday                `json:"today"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("%v: %.300s", err, out)
	}
	if len(got.Rows) != 1 || got.Frame == "" || got.Kinds[db.UsageSite].TotalWords != "2m" || got.Today.SitesWords != "2m" ||
		len(got.Kinds[db.UsageSite].Days) != 3 {
		t.Errorf("stats --json words: %.500s", out)
	}
	old := stdinLines
	t.Cleanup(func() { stdinLines = old })
	stdinLines = bufio.NewReader(strings.NewReader(out))
	again := capture(t, "gui-words", "--stats", "--top", "5")
	if strings.TrimSpace(again) != strings.TrimSpace(out) {
		t.Errorf("gui-words --stats:\n%s\nstats --json:\n%s", again, out)
	}
}
