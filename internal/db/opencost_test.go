package db

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

// TestOpenCostIndependentOfEntries: every kc9k command opens the database
// (twice: the access gate and the command), so what OpenDB does must not
// grow with the number of list entries (principle 9: huge lists never slow
// the computer). Owner 2026-12-16: editing a block was slow; the
// retired ad groups' and the word combinations' migrations read every
// entry at each open.
func TestOpenCostIndependentOfEntries(t *testing.T) {
	fastest := func(path string) time.Duration {
		best := time.Hour
		for range 5 {
			start := time.Now()
			d, err := OpenDB(path)
			if err != nil {
				t.Fatal(err)
			}
			best = min(best, time.Since(start))
			d.Close()
		}
		return best
	}
	emptyPath := filepath.Join(t.TempDir(), "empty.db")
	if d, err := OpenDB(emptyPath); err == nil {
		d.Close()
	}

	d, path := openTest(t)
	if err := d.CreateBlock("b"); err != nil {
		t.Fatal(err)
	}
	sites, err := d.CreateList("b", ListBlacklist, "Sites", Where{URL: true})
	if err != nil {
		t.Fatal(err)
	}
	ads, err := d.CreateList("b", ListBlacklist, "Ads", Where{URL: true, Ads: true})
	if err != nil {
		t.Fatal(err)
	}
	words, err := d.CreateList("b", ListBlacklist, "Words", Where{Text: true})
	if err != nil {
		t.Fatal(err)
	}
	entries := func(n int, format string) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = fmt.Sprintf(format, i)
		}
		return out
	}
	for _, l := range []struct {
		id      int
		entries []string
	}{{sites, entries(150000, "site%d.example")}, {ads, entries(20000, "ads%d.example")}, {words, entries(30000, "word%d")}} {
		if err := d.AddListEntries(l.id, l.entries); err != nil {
			t.Fatal(err)
		}
	}
	d.Close()
	if d, err = OpenDB(path); err != nil { // the first open may read the new entries once
		t.Fatal(err)
	}
	d.Close()

	base, big := fastest(emptyPath), fastest(path)
	if big > 3*base+30*time.Millisecond {
		t.Errorf("opening a database with 200,000 entries took %s; an empty one %s", big, base)
	}
}
