package db

import (
	"encoding/json"
	"testing"
)

// TestMigratePhraseNames: phrases stored without names (before 2026-12-15)
// get the names they were shown with, stored; deleting the first then
// leaves the others' names as they were (owner 2026-12-16: existing data
// migrated; names never shift).
func TestMigratePhraseNames(t *testing.T) {
	d, path := openTest(t)
	if err := d.CreateBlock("b"); err != nil {
		t.Fatal(err)
	}
	id, err := d.CreatePhraseSet("b", "P", Where{Text: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, spec := range []string{
		`{"sets":[{"terms":["red"],"necessary":true},{"terms":["car"],"necessary":true}]}`,
		`{"name":"Phrase 1","sets":[{"terms":["blue"],"necessary":true},{"terms":["bike"],"necessary":true}]}`,
		`{"sets":[{"terms":["green"],"necessary":true},{"name":"Kind","terms":["boat"],"necessary":true}]}`,
	} {
		if _, err := d.conn.Exec("INSERT INTO phrases (set_id, spec) VALUES (?, ?)", id, spec); err != nil {
			t.Fatal(err)
		}
	}
	d.Close()
	if d, err = OpenDB(path); err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	stored := func() []Phrase {
		rows, err := d.conn.Query("SELECT spec FROM phrases WHERE set_id = ? ORDER BY id", id)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []Phrase
		for rows.Next() {
			var raw string
			var p Phrase
			if rows.Scan(&raw) != nil || json.Unmarshal([]byte(raw), &p) != nil {
				t.Fatal("unreadable row")
			}
			out = append(out, p)
		}
		return out
	}
	got := stored()
	if len(got) != 3 || got[0].Name != "Phrase 2" || got[1].Name != "Phrase 1" || got[2].Name != "Phrase 3" ||
		got[0].Sets[0].Name != "Term set 1" || got[2].Sets[1].Name != "Kind" || got[2].Sets[0].Name != "Term set 1" {
		t.Fatalf("stored after the migration: %+v", got)
	}
	if _, err := d.RemovePhrase(id, got[1]); err != nil {
		t.Fatal(err)
	}
	s, _, err := d.PhraseSetByID(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Phrases) != 2 || s.Phrases[0].Name != "Phrase 2" || s.Phrases[1].Name != "Phrase 3" {
		t.Errorf("names after deleting Phrase 1: %+v", s.Phrases)
	}
}
