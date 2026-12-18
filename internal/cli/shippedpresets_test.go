package cli

import (
	"os"
	"reflect"
	"testing"

	"github.com/smattermannen/kc9k/internal/db"
)

// §4.4 (owner 2026-12-18): Gambling, Shopping, AI and Social media ship as
// list presets, written once; then they are the user's own.
func TestShippedListPresets(t *testing.T) {
	d := testDB(t)
	for _, p := range db.ShippedListPresets {
		c, err := d.GetCluster(p.Name)
		if err != nil {
			t.Fatal(err)
		}
		if c.Where != (db.Where{URL: true}) || c.Phrases || !reflect.DeepEqual(c.Entries, p.Entries) {
			t.Errorf("%s = %+v", p.Name, c)
		}
		// Entries are what adding them by hand would store: valid,
		// normalized, no duplicates.
		mustRun(t, "list-preset", "create", "check "+p.Name)
		mustRun(t, append([]string{"list-preset", "add", "check " + p.Name}, p.Entries...)...)
		if h, _ := d.GetCluster("check " + p.Name); !reflect.DeepEqual(h.Entries, p.Entries) {
			t.Errorf("%s entries not normalized: stored %q", p.Name, h.Entries)
		}
	}
	// Used like any preset: copied into a block as a blacklist that blocks.
	mustRun(t, "block", "create", "b")
	mustRun(t, "list-preset", "copy", "Gambling", "b")
	if l := list(t, d, "b", "Gambling"); l.IsExceptions() || !l.HasAction(db.ActionBlock) || len(l.Entries) != len(db.ShippedListPresets[0].Entries) {
		t.Errorf("copied list = %+v", l)
	}

	// Deleted, edited or renamed: never written again.
	mustRun(t, "list-preset", "delete", "AI")
	mustRun(t, "list-preset", "remove", "Shopping", "amazon.com")
	mustRun(t, "list-preset", "rename", "Social media", "Feeds")
	d.Close()
	reopen := func() *db.DB {
		t.Helper()
		r, err := db.OpenDB(os.Getenv("KC9K_DB"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { r.Close() })
		return r
	}
	r := reopen()
	if ok, _ := r.ClusterExists("AI"); ok {
		t.Error("a deleted shipped preset came back")
	}
	if ok, _ := r.ClusterExists("Social media"); ok {
		t.Error("a renamed shipped preset came back under its old name")
	}
	shopping := len(db.ShippedListPresets[1].Entries) - 1
	if c, _ := r.GetCluster("Shopping"); len(c.Entries) != shopping {
		t.Error("an edited shipped preset was refilled")
	}

	// Not yet written (a newer KC9K): a preset of the user's with the
	// name keeps it; free names get theirs.
	if err := r.SetSetting("shipped_list_presets", ""); err != nil {
		t.Fatal(err)
	}
	r.Close()
	r = reopen()
	if c, _ := r.GetCluster("Shopping"); len(c.Entries) != shopping {
		t.Error("the user's own preset was overwritten")
	}
	if ok, _ := r.ClusterExists("AI"); !ok {
		t.Error("a new shipped preset was not written")
	}
}
