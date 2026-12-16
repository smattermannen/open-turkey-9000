package cli

import (
	"database/sql"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/smattermannen/kc9k/internal/db"
	"github.com/smattermannen/kc9k/internal/enforce"
)

func phraseSet(t *testing.T, d *db.DB, block, name string) db.PhraseSet {
	t.Helper()
	s, err := d.FindPhraseSet(block, name)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestPhraseSetCommands(t *testing.T) {
	d := testDB(t)
	mustRun(t, "block", "create", "b")
	mustRun(t, "phrase-set", "create", "b", "Boat")
	if err := runCLI(t, "phrase-set", "create", "b", "boat"); err == nil {
		t.Error("two phrase sets got the same name")
	}
	s := phraseSet(t, d, "b", "Boat")
	if s.Where != (db.Where{Text: true}) || len(s.Actions) != 1 || s.Actions[0].Name != db.ActionBlock || s.Actions[0].Distinct != 1 {
		t.Errorf("a new phrase set = %+v; want text, block at 1", s)
	}
	mustRun(t, "phrase-set", "add", "b", "Boat", "[Paint, bright] [wooden, boat]", "[long cat, neko] [running, sitting] [fast]? :3")
	// Adding the same phrase again changes nothing; a bad one adds nothing.
	mustRun(t, "phrase-set", "add", "b", "Boat", "[paint, bright]  [wooden, boat]")
	if err := runCLI(t, "phrase-set", "add", "b", "Boat", "[red] [car]", "paint boat"); err == nil {
		t.Error("a phrase without brackets was accepted")
	}
	s = phraseSet(t, d, "b", "Boat")
	got := []string{}
	for _, p := range s.Phrases {
		got = append(got, p.String())
	}
	if strings.Join(got, " | ") != "[paint, bright] [wooden, boat] | [long cat, neko] [running, sitting] [fast]? :3" {
		t.Errorf("phrases = %q", got)
	}

	out, err := captureStdout(func() error { return runCLI(t, "phrase-set", "show", "b", "Boat") })
	if err != nil || !strings.Contains(out, "  [paint, bright] [wooden, boat]\n") || !strings.Contains(out, "block (1)") {
		t.Errorf("show = %q, %v", out, err)
	}
	if err := runCLI(t, "phrase-set", "show", "b", "nothere"); err == nil {
		t.Error("show of a missing set succeeded")
	}

	// Removing checks every phrase first: nothing goes if one is missing.
	if err := runCLI(t, "phrase-set", "remove", "b", "Boat", "[paint, bright] [wooden, boat]", "[x] [y]"); err == nil {
		t.Error("removing a missing phrase succeeded")
	}
	if n := len(phraseSet(t, d, "b", "Boat").Phrases); n != 2 {
		t.Errorf("a failed remove left %d phrases", n)
	}
	mustRun(t, "phrase-set", "remove", "b", "Boat", "[Paint, bright] [wooden, boat]")

	mustRun(t, "phrase-set", "scope", "b", "Boat", "url", "on")
	mustRun(t, "phrase-set", "scope", "b", "Boat", "text", "off")
	if err := runCLI(t, "phrase-set", "scope", "b", "Boat", "url", "off"); err == nil {
		t.Error("a phrase set was left looking nowhere")
	}
	mustRun(t, "phrase-set", "test", "b", "Boat", "on")
	mustRun(t, "phrase-set", "rename", "b", "Boat", "Cats")
	if s := phraseSet(t, d, "b", "Cats"); s.Where != (db.Where{URL: true}) || !s.Test || len(s.Phrases) != 1 {
		t.Errorf("after edits: %+v", s)
	}
	mustRun(t, "phrase-set", "delete", "b", "Cats")
	if sets, _ := d.PhraseSets("b"); len(sets) != 0 {
		t.Errorf("sets after delete: %+v", sets)
	}
}

// R-PHRASE-1: a phrase has at least two term sets, each freely necessary or
// optional (none necessary allowed); the length is at least 2.
func TestRPhrase1(t *testing.T) {
	d := testDB(t)
	mustRun(t, "block", "create", "b")
	mustRun(t, "phrase-set", "create", "b", "P")
	if err := runCLI(t, "phrase-set", "add", "b", "P", "[paint, bright]"); err == nil {
		t.Error("a phrase of one term set was accepted")
	}
	mustRun(t, "phrase-set", "add", "b", "P", "[a] [b]? [c]?")
	p := phraseSet(t, d, "b", "P").Phrases[0]
	if !p.Sets[0].Necessary || p.Sets[1].Necessary || p.Sets[2].Necessary {
		t.Errorf("term sets = %+v; want only the first necessary", p.Sets)
	}
	mustRun(t, "phrase-set", "add", "b", "P", "[x]? [y]? [z]?")
	if q := phraseSet(t, d, "b", "P").Phrases[1]; q.Necessary() != 0 || q.String() != "[x]? [y]? [z]?" {
		t.Errorf("no necessary sets: %+v %q", q.Sets, q.String())
	}
	if err := runCLI(t, "phrase-set", "add", "b", "P", "[x]? [y]? :1"); err == nil {
		t.Error("a phrase length of 1 was accepted")
	}
	// R-PHRASE-2: the length is from the necessary sets to all of them.
	if err := runCLI(t, "phrase-set", "add", "b", "P", "[a] [b] [c]? :4"); err == nil {
		t.Error("a length beyond the term sets was accepted")
	}
	if err := runCLI(t, "phrase-set", "add", "b", "P", "[a] [b] [c] :2"); err == nil {
		t.Error("a length below the necessary term sets was accepted")
	}
}

// R-PHRASE-8: a bridge needs both ends, each in another term set, and a
// phrase with a one-ended bridge is refused when entered.
func TestRPhrase8(t *testing.T) {
	d := testDB(t)
	mustRun(t, "block", "create", "b")
	mustRun(t, "phrase-set", "create", "b", "P")
	refused := []string{
		"[-gorilla, cat] [jumping, river]", // SPEC's example: no big-
		"[big-, strong] [cat, river]",      // no -gorilla
		"[big-, -gorilla] [cat]",           // both ends in one term set
		"[-strong-] [big] [cat]",           // a middle link without ends
		"[big-] [-strong-]",                // a middle link needs three sets
		"[big-, -gorilla] [-strong-] [x]",  // the ends share a set
	}
	for _, text := range refused {
		err := runCLI(t, "phrase-set", "add", "b", "P", text)
		if err == nil || !strings.Contains(err.Error(), "bridge") && !strings.Contains(err.Error(), "middle link") {
			t.Errorf("%s: %v; want refused as a one-ended bridge", text, err)
		}
	}
	if n := len(phraseSet(t, d, "b", "P").Phrases); n != 0 {
		t.Errorf("%d refused phrases were stored", n)
	}
	for _, text := range []string{
		"[big-, strong] [-gorilla, cat]", // R-PHRASE-7's example
		"[big-] [-strong-] [-gorilla]",   // a middle link
		"[a-, b] [-c, d-] [-e]",          // bridges both ways
	} {
		if err := runCLI(t, "phrase-set", "add", "b", "P", text); err != nil {
			t.Errorf("%s was refused: %v", text, err)
		}
	}
}

// R-PHRASE-9: each action has its own threshold of different phrases
// (default 1); phrase sets have no hit count and no rate.
func TestRPhrase9(t *testing.T) {
	d := testDB(t)
	mustRun(t, "block", "create", "b")
	mustRun(t, "phrase-set", "create", "b", "P", "--title", "--text")
	mustRun(t, "phrase-set", "add", "b", "P", "[paint] [boat]", "[long cat] [running]", "[red] [car]")
	mustRun(t, "phrase-set", "action", "b", "P", "Greyscale", "on")
	mustRun(t, "phrase-set", "threshold", "b", "P", "block", "3")
	s := phraseSet(t, d, "b", "P")
	if a, _ := s.Action(db.ActionBlock); a.Distinct != 3 {
		t.Errorf("block threshold = %d, want 3", a.Distinct)
	}
	if a, _ := s.Action(db.ActionGreyscale); a.Distinct != 1 {
		t.Errorf("greyscale threshold = %d, want the default 1", a.Distinct)
	}
	if err := runCLI(t, "phrase-set", "threshold", "b", "P", "no-images", "2"); err == nil {
		t.Error("a threshold for an action the set doesn't have was accepted")
	}
	if err := runCLI(t, "phrase-set", "threshold", "b", "P", "block", "0"); err == nil {
		t.Error("threshold 0 was accepted")
	}
	for _, c := range phraseSetCmd.Commands() {
		if c.Name() == "hits" || c.Name() == "rate" {
			t.Errorf("phrase sets have a %s command", c.Name())
		}
	}
	if err := runCLI(t, "list", "hits", "b", "P", "block", "2"); err == nil {
		t.Error("list hits reached a phrase set")
	}

	// The extension gets each action with its own threshold, and its scope.
	mustRun(t, "start", "b")
	rules, err := enforce.BuildRules(d)
	if err != nil {
		t.Fatal(err)
	}
	var rule *enforce.ListRule
	for i := range rules.Lists {
		if rules.Lists[i].ID == -s.ID {
			rule = &rules.Lists[i]
		}
	}
	if rule == nil {
		t.Fatalf("no rule for the phrase set in %+v", rules.Lists)
	}
	want := map[string]int{db.ActionBlock: 3, db.ActionGreyscale: 1}
	for _, a := range rule.Actions {
		if want[a.Name] != a.Distinct || a.Hits != 1 {
			t.Errorf("rule action %+v", a)
		}
		delete(want, a.Name)
	}
	if len(want) > 0 || len(rule.Phrases) != 3 || strings.Join(rule.PhraseScope, ",") != "title,text" {
		t.Errorf("rule = %+v", rule)
	}
	// A set in test mode reports instead of acting.
	mustRun(t, "stop", "b")
	mustRun(t, "phrase-set", "test", "b", "P", "on")
	mustRun(t, "start", "b")
	rules, _ = enforce.BuildRules(d)
	for _, r := range rules.Lists {
		if r.ID == -s.ID && !r.Test {
			t.Error("a phrase set in test mode went out without test")
		}
	}
	mustRun(t, "stop", "b")
}

// R-LOCK-1: what strengthens a phrase set is always allowed; what weakens
// it is refused while the block is locked.
func TestPhraseSetGating(t *testing.T) {
	d := testDB(t)
	mustRun(t, "block", "create", "b")
	mustRun(t, "phrase-set", "create", "b", "P")
	mustRun(t, "phrase-set", "add", "b", "P", "[paint] [boat]")
	mustRun(t, "phrase-set", "action", "b", "P", "greyscale", "on")
	mustRun(t, "phrase-set", "threshold", "b", "P", "block", "3")
	mustRun(t, "phrase-set", "test", "b", "P", "on")
	if err := d.ActivateBlock("b", true, 300, 0, false); err != nil {
		t.Fatal(err)
	}
	allowed := [][]string{
		{"phrase-set", "add", "b", "P", "[red] [car]"},
		{"phrase-set", "create", "b", "Q"},
		{"phrase-set", "scope", "b", "P", "title", "on"},
		{"phrase-set", "action", "b", "P", "no-images", "on"},
		{"phrase-set", "threshold", "b", "P", "block", "2"},
		{"phrase-set", "test", "b", "P", "off"},
		{"phrase-set", "delete", "b", "Q"}, // empty: nothing is lost
	}
	for _, args := range allowed {
		if err := runCLI(t, args...); err != nil {
			t.Errorf("%s on a locked block: %v; want allowed", strings.Join(args, " "), err)
		}
	}
	refused := [][]string{
		{"phrase-set", "remove", "b", "P", "[paint] [boat]"},
		{"phrase-set", "scope", "b", "P", "text", "off"},
		{"phrase-set", "action", "b", "P", "greyscale", "off"},
		{"phrase-set", "threshold", "b", "P", "block", "3"},
		{"phrase-set", "test", "b", "P", "on"},
		{"phrase-set", "delete", "b", "P"},
	}
	for _, args := range refused {
		if err := runCLI(t, args...); err == nil || !strings.Contains(err.Error(), "locked") {
			t.Errorf("%s on a locked block: %v; want refused as locked", strings.Join(args, " "), err)
		}
	}
	s := phraseSet(t, d, "b", "P")
	if a, _ := s.Action(db.ActionBlock); len(s.Phrases) != 2 || s.Test || !s.Where.Text || a.Distinct != 2 || len(s.Actions) != 3 {
		t.Errorf("after refused edits: %+v", s)
	}
}

// R-MONK-1: monk mode's own block can't start monk mode, from a phrase set
// either.
func TestPhraseSetMonk(t *testing.T) {
	testDB(t)
	mustRun(t, "block", "create", "b")
	mustRun(t, "phrase-set", "create", "b", "P")
	if err := runCLI(t, "phrase-set", "action", "b", "P", "greyscale", "off", "--for", "1h"); err == nil {
		t.Error("--for was taken with off")
	}
	// A phrase set may have no action (§3.9): it then does nothing.
	mustRun(t, "phrase-set", "action", "b", "P", "block", "off")
	mustRun(t, "phrase-set", "action", "b", "P", "block", "on")
	if err := runCLI(t, "phrase-set", "action", "b", "P", "launch", "on"); err == nil {
		t.Error("an unknown action was accepted")
	}
}

// A block whose last phrase goes is left with nothing to enforce and stops,
// as with lists.
func TestPhraseSetSettle(t *testing.T) {
	d := testDB(t)
	mustRun(t, "block", "create", "b")
	if err := runCLI(t, "list", "delete", "b", "Blocked"); err != nil {
		t.Fatal(err)
	}
	mustRun(t, "phrase-set", "create", "b", "P")
	mustRun(t, "phrase-set", "add", "b", "P", "[paint] [boat]")
	mustRun(t, "start", "b")
	if on, _ := d.IsBlockActive("b"); !on {
		t.Fatal("a block with only a phrase set didn't start")
	}
	mustRun(t, "phrase-set", "remove", "b", "P", "[paint] [boat]")
	if on, _ := d.IsBlockActive("b"); on {
		t.Error("a block with nothing left to enforce stayed on")
	}
}

// R-PHRASE-10: phrase sets go through block and project files, .txt files
// and clusters, and take no part in recording.
func TestRPhrase10(t *testing.T) {
	d := testDB(t)
	mustRun(t, "block", "create", "b")
	mustRun(t, "phrase-set", "create", "b", "Boat", "--url", "--text")
	mustRun(t, "phrase-set", "add", "b", "Boat", "[paint, bright] [wooden, boat]", "[big-] [-gorilla] [x]? :3")
	mustRun(t, "phrase-set", "action", "b", "Boat", "greyscale", "on")
	mustRun(t, "phrase-set", "threshold", "b", "Boat", "block", "2")
	mustRun(t, "phrase-set", "test", "b", "Boat", "on")
	want := phraseSet(t, d, "b", "Boat")
	same := func(what string, got db.PhraseSet) {
		t.Helper()
		got.ID = want.ID
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s:\n got %+v\nwant %+v", what, got, want)
		}
	}
	dir := t.TempDir()

	// Block export and import.
	file := filepath.Join(dir, "b.json")
	out := strings.Replace(capture(t, "block", "export", "b"), `"name": "b"`, `"name": "copy"`, 1)
	if !strings.Contains(out, `"[paint, bright] [wooden, boat]"`) {
		t.Errorf("phrases aren't written as typed: %s", out)
	}
	if err := os.WriteFile(file, []byte(out), 0o600); err != nil {
		t.Fatal(err)
	}
	mustRun(t, "block", "import", file)
	same("block import", phraseSet(t, d, "copy", "Boat"))
	// A file with a one-ended bridge is refused before anything is written.
	bad := strings.Replace(strings.Replace(out, `"name": "copy"`, `"name": "bad"`, 1), "[big-] [-gorilla]", "[big] [-gorilla]", 1)
	if err := os.WriteFile(file, []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := runCLI(t, "block", "import", file); err == nil {
		t.Error("a block file with a one-ended bridge was imported")
	}
	if _, err := d.GetBlock("bad"); err == nil {
		t.Error("a refused import left a block behind")
	}

	// Project export and import, into an empty setup.
	mustRun(t, "cluster", "create", "Cats", "--phrases", "--title")
	mustRun(t, "cluster", "add", "Cats", "[long cat, neko] [running,sitting]")
	project := filepath.Join(dir, "project.json")
	if err := os.WriteFile(project, []byte(capture(t, "project", "export")), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KC9K_DB", filepath.Join(dir, "fresh.db"))
	fresh, err := openDB()
	if err != nil {
		t.Fatal(err)
	}
	defer fresh.Close()
	capture(t, "project", "import", project)
	same("project import", phraseSet(t, fresh, "b", "Boat"))
	if c, err := fresh.GetCluster("Cats"); err != nil || !c.Phrases || c.Where != (db.Where{Title: true}) ||
		strings.Join(c.Entries, "|") != "[long cat, neko] [running, sitting]" {
		t.Errorf("phrase set preset after project import: %+v, %v", c, err)
	}

	// .txt: one phrase per line, read back into another set.
	txt := filepath.Join(dir, "phrases.txt")
	if err := os.WriteFile(txt, []byte(capture(t, "phrase-set", "export", "b", "Boat")), 0o600); err != nil {
		t.Fatal(err)
	}
	mustRun(t, "phrase-set", "create", "b", "Again")
	mustRun(t, "phrase-set", "import", "b", "Again", txt)
	if got := phraseSet(t, fresh, "b", "Again").Phrases; !reflect.DeepEqual(got, want.Phrases) {
		t.Errorf(".txt round trip: %+v", got)
	}

	// Clusters: save a phrase set, copy it as a new set or into one.
	mustRun(t, "cluster", "save", "b", "Boat", "Saved")
	if c, _ := fresh.GetCluster("Saved"); !c.Phrases || c.Where != want.Where || len(c.Entries) != 2 {
		t.Errorf("saved list preset: %+v", c)
	}
	mustRun(t, "cluster", "copy", "Cats", "b")
	if s := phraseSet(t, fresh, "b", "Cats"); s.Where != (db.Where{Title: true}) || len(s.Phrases) != 1 || len(s.Actions) != 1 || s.Actions[0].Name != db.ActionBlock {
		t.Errorf("copied set: %+v", s)
	}
	mustRun(t, "cluster", "copy", "Cats", "b", "--into", "Again")
	if n := len(phraseSet(t, fresh, "b", "Again").Phrases); n != 3 {
		t.Errorf("copy --into: %d phrases, want 3", n)
	}
	if err := runCLI(t, "cluster", "copy", "Cats", "b", "--as", "X", "--exceptions"); err == nil {
		t.Error("a phrase set preset was copied as exceptions (there are no phrase exceptions)")
	}
	if err := runCLI(t, "cluster", "add", "Cats", "reddit.com"); err == nil {
		t.Error("a phrase set preset took an address")
	}
	if err := runCLI(t, "cluster", "save", "b", "Blocked", "Cats"); err == nil {
		t.Error("a list was saved into a phrase set preset")
	}
	ctxt := filepath.Join(dir, "cats.txt")
	if err := os.WriteFile(ctxt, []byte(capture(t, "cluster", "export", "Cats")), 0o600); err != nil {
		t.Fatal(err)
	}
	mustRun(t, "cluster", "import", "Cats2", ctxt)
	if c, _ := fresh.GetCluster("Cats2"); !c.Phrases || c.Where != (db.Where{Title: true}) || len(c.Entries) != 1 {
		t.Errorf("list preset .txt round trip: %+v", c)
	}

	// No recording into phrase sets or phrase clusters.
	mustRun(t, "cluster", "scope", "Cats", "url", "on")
	if err := runCLI(t, "record", "start", "--cluster", "Cats"); err == nil {
		mustRun(t, "record", "stop", "--discard")
		t.Error("recording into a phrase set preset started")
	}
	if err := runCLI(t, "record", "start", "b", "Boat"); err == nil {
		mustRun(t, "record", "stop", "--discard")
		t.Error("recording into a phrase set started")
	}
}

// R-PHRASE-6, §3.2: a list looking at the url holds sites, URL entries and
// rendered terms. Its terms go to the extension as url_terms (read in the
// decoded address) and never to the hosts file, the firewall or the browser
// policy; its sites and patterns go to both. --terms is an old alias that
// changes nothing.
func TestRPhrase6(t *testing.T) {
	d := testDB(t)
	mustRun(t, "tamper", "embedded", "on") // patterns reach the policy (off by default since 2026-12-16)
	mustRun(t, "block", "create", "b")
	mustRun(t, "list", "create", "b", "Url words", "--url", "--terms")
	mustRun(t, "list", "add", "b", "Url words", "dice", "long cat", "*casino*")
	if err := runCLI(t, "list", "add", "b", "Url words", "***"); err == nil {
		t.Error("an entry of only wildcards was accepted")
	}
	l := list(t, d, "b", "Url words")
	if l.Where != (db.Where{URL: true}) || len(l.Entries) != 3 {
		t.Fatalf("Url words = %+v", l)
	}
	mustRun(t, "list", "create", "b", "Lectures", "--exceptions", "--url", "--title")
	mustRun(t, "list", "add", "b", "Lectures", "lecture")
	mustRun(t, "list", "add", "b", "Blocked", "reddit.com")
	mustRun(t, "start", "b")
	defer mustRun(t, "stop", "b")
	rules, err := enforce.BuildRules(d)
	if err != nil {
		t.Fatal(err)
	}
	var rule *enforce.ListRule
	for i := range rules.Lists {
		if rules.Lists[i].ID == l.ID {
			rule = &rules.Lists[i]
		}
	}
	if rule == nil || strings.Join(rule.URL, "|") != "*casino*" || strings.Join(rule.URLTerms, "|") != "dice|long cat" ||
		strings.Join(rule.Except.URLTerms, "|") != "lecture" || strings.Join(rule.Except.Title, "|") != "lecture" {
		t.Errorf("rule = %+v", rule)
	}
	active, err := d.GetActiveBlocks()
	if err != nil {
		t.Fatal(err)
	}
	// A term exception spares pages by their words, which hosts and the
	// firewall can't see: the block's addresses stay with the extension.
	hosts, _, policy := enforce.Inputs(active)
	if len(hosts) != 0 || len(policy.BlockDomains)+len(policy.BlockPatterns) != 0 {
		t.Errorf("hosts %q, policy %+v; want nothing outside the extension", hosts, policy)
	}
	mustRun(t, "stop", "b")
	mustRun(t, "list", "delete", "b", "Lectures")
	mustRun(t, "start", "b")
	active, _ = d.GetActiveBlocks()
	hosts, _, policy = enforce.Inputs(active)
	if strings.Join(hosts, "|") != "reddit.com" || strings.Join(policy.BlockPatterns, "|") != "*casino*" ||
		strings.Contains(strings.Join(policy.BlockDomains, "|"), "dice") {
		t.Errorf("hosts %q, policy %+v; want reddit.com, and *casino* in the policy", hosts, policy)
	}

	// Clusters keep the scope and entries through save, copy and a .txt file.
	mustRun(t, "cluster", "save", "b", "Url words", "words")
	if c, _ := d.GetCluster("words"); c.Where != (db.Where{URL: true}) || len(c.Entries) != 3 {
		t.Errorf("saved list preset = %+v", c)
	}
	mustRun(t, "cluster", "copy", "words", "b", "--as", "Again")
	if l := list(t, d, "b", "Again"); l.Where != (db.Where{URL: true}) || len(l.Entries) != 3 {
		t.Errorf("copied list = %+v", l)
	}
	file := filepath.Join(t.TempDir(), "words.txt")
	if err := os.WriteFile(file, []byte(capture(t, "cluster", "export", "words")), 0o600); err != nil {
		t.Fatal(err)
	}
	mustRun(t, "cluster", "import", "words2", file)
	if c, _ := d.GetCluster("words2"); c.Where != (db.Where{URL: true}) || len(c.Entries) != 3 {
		t.Errorf("imported list preset = %+v", c)
	}
	// And block files.
	out := strings.Replace(capture(t, "block", "export", "b"), `"name": "b"`, `"name": "copy"`, 1)
	if err := os.WriteFile(file, []byte(out), 0o600); err != nil {
		t.Fatal(err)
	}
	mustRun(t, "block", "import", file)
	if l := list(t, d, "copy", "Url words"); l.Where != (db.Where{URL: true}) || len(l.Entries) != 3 {
		t.Errorf("imported list = %+v", l)
	}
	if strings.Contains(out, `"type"`) {
		t.Error("a block export still names a list type")
	}
}

// §3.2: files written while lists had types still import: the type is
// ignored and each list keeps its scope. An old term cluster file too.
func TestOldTypedFilesImport(t *testing.T) {
	d := testDB(t)
	dir := t.TempDir()
	block := filepath.Join(dir, "old.json")
	if err := os.WriteFile(block, []byte(`{"name": "old", "apps": [], "lists": [
		{"name": "Blocked", "kind": "blacklist", "type": "address", "where": ["url"], "actions": [{"action": "block", "distinct": 1, "hits": 1}], "entries": ["reddit.com", "*casino*"]},
		{"name": "Blocked terms", "kind": "blacklist", "type": "term", "where": ["title", "text"], "actions": [{"action": "block", "distinct": 1, "hits": 1}], "entries": ["reddit.com", "*casino*"]},
		{"name": "Url words", "kind": "blacklist", "type": "term", "where": ["url"], "actions": [{"action": "block", "distinct": 1, "hits": 1}], "entries": ["dice"]},
		{"name": "Exceptions", "kind": "exceptions", "type": "address", "where": ["url"], "entries": ["file://*"]}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	mustRun(t, "block", "import", block)
	b, err := d.GetBlock("old")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, l := range b.Lists {
		names = append(names, l.Name+"="+l.Where.String())
	}
	if got := strings.Join(names, "|"); got != "Blocked=url|Blocked terms=title, text|Url words=url|Exceptions=url" {
		t.Errorf("imported lists = %s", got)
	}
	if err := os.WriteFile(block, []byte(`{"name": "bad", "apps": [], "lists": [{"name": "X", "kind": "blacklist", "type": "odd", "where": ["url"], "entries": []}]}`), 0o600); err == nil {
		if runCLI(t, "block", "import", block) == nil {
			t.Error("an unknown list type was accepted")
		}
	}
	cluster := filepath.Join(dir, "words.txt")
	if err := os.WriteFile(cluster, []byte("# kc9k rendered term list preset, looks at: url\ndice\nlong cat\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	mustRun(t, "cluster", "import", "words", cluster)
	if c, err := d.GetCluster("words"); err != nil || c.Where != (db.Where{URL: true}) || len(c.Entries) != 2 {
		t.Errorf("old rendered term list preset = %+v, %v", c, err)
	}
}

// Changing a phrase (§4.3, R-WEAK-5): one command, never a lost or doubled
// phrase.
func TestPhraseChange(t *testing.T) {
	d := testDB(t)
	mustRun(t, "block", "create", "b")
	mustRun(t, "phrase-set", "create", "b", "P", "--text")
	mustRun(t, "phrase-set", "add", "b", "P", "[paint, bright] [wooden, boat]")
	phrases := func() []string {
		s, err := d.FindPhraseSet("b", "P")
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, p := range s.Phrases {
			out = append(out, p.String())
		}
		return out
	}
	// Only letter case or spacing: unchanged, not removed.
	mustRun(t, "phrase-set", "change", "b", "P", "[paint, bright] [wooden, boat]", "[Paint,  bright] [wooden, Boat]")
	if got := phrases(); len(got) != 1 || got[0] != "[paint, bright] [wooden, boat]" {
		t.Fatalf("a case-only change: %v", got)
	}
	mustRun(t, "phrase-set", "add", "b", "P", "[second] [one]")
	mustRun(t, "phrase-set", "change", "b", "P", "[paint, bright] [wooden, boat]", "[paint] [boat] [now]?")
	if got := phrases(); len(got) != 2 || got[0] != "[paint] [boat] [now]?" {
		t.Fatalf("after a change (in place, first): %v", got)
	}
	// Changed into one the set has: the old one just goes.
	mustRun(t, "phrase-set", "change", "b", "P", "[second] [one]", "[paint] [boat] [now]?")
	if got := phrases(); len(got) != 1 || got[0] != "[paint] [boat] [now]?" {
		t.Fatalf("after a change into an existing phrase: %v", got)
	}
	// The old phrase written with its default length still matches.
	mustRun(t, "phrase-set", "change", "b", "P", "[paint] [boat] [now]? :2", "[paint] [boat] [now]? :3")
	if got := phrases(); len(got) != 1 || got[0] != "[paint] [boat] [now]? :3" {
		t.Fatalf("after a length change: %v", got)
	}
	for _, bad := range [][]string{
		{"[not] [there]", "[a] [b]"},                    // no such phrase
		{"[paint] [boat] [now]? :3", "[-gorilla] [x]"}, // a one-ended bridge
		{"[paint] [boat] [now]? :3", "paint boat"},    // not a phrase
	} {
		if err := runCLI(t, "phrase-set", "change", "b", "P", bad[0], bad[1]); err == nil {
			t.Errorf("change %q -> %q was accepted", bad[0], bad[1])
		}
	}
	if got := phrases(); len(got) != 1 {
		t.Fatalf("a refused change touched the set: %v", got)
	}
	// Locked: a change that doesn't only add terms is refused whole; the
	// set is left as it was (R-WEAK-5).
	mustRun(t, "block", "add", "b", "reddit.com")
	if err := d.ActivateBlock("b", true, 0, 0, false); err != nil {
		t.Fatal(err)
	}
	if err := runCLI(t, "phrase-set", "change", "b", "P", "[paint] [boat] [now]? :3", "[paint] [canoe]"); err == nil {
		t.Error("a weakening change on a locked block was taken")
	}
	if got := phrases(); len(got) != 1 || got[0] != "[paint] [boat] [now]? :3" {
		t.Errorf("locked: the set changed: %v", got)
	}
	// Owner 2026-12-15: names are labels: a rename is taken, even locked.
	mustRun(t, "phrase-set", "change", "b", "P", "[paint] [boat] [now]? :3", "Boats: [Colour: paint] [boat] [now]? :3")
	if got := phrases(); len(got) != 1 || got[0] != "Boats: [Colour: paint] [boat] [now]? :3" {
		t.Errorf("locked: a rename: %v", got)
	}
	if err := d.DeactivateBlock("b"); err != nil {
		t.Fatal(err)
	}
	mustRun(t, "phrase-set", "remove", "b", "P", "[paint] [boat] [now]? :3")
	if got := phrases(); len(got) != 0 {
		t.Errorf("after removing it: %v", got)
	}
}

// A phrase stored by an older version that today's rules refuse (a
// one-ended bridge) can still be changed into a usable one, or removed.
func TestPhraseChangeOldRefusedForm(t *testing.T) {
	d := testDB(t)
	mustRun(t, "block", "create", "b")
	mustRun(t, "phrase-set", "create", "b", "P", "--text")
	s := phraseSet(t, d, "b", "P")
	raw, err := sql.Open("sqlite", os.Getenv("KC9K_DB")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	for _, spec := range []string{
		`{"sets":[{"terms":["-gorilla"],"necessary":true},{"terms":["x"],"necessary":true}]}`,
		`{"sets":[{"terms":["-ape"],"necessary":true},{"terms":["y"],"necessary":true}]}`,
	} {
		if _, err := raw.Exec("INSERT INTO phrases (set_id, spec) VALUES (?, ?)", s.ID, spec); err != nil {
			t.Fatal(err)
		}
	}
	mustRun(t, "phrase-set", "change", "b", "P", "[-gorilla] [x]", "[big-] [-gorilla] [x]")
	mustRun(t, "phrase-set", "remove", "b", "P", "[-ape] [y]")
	var got []string
	for _, p := range phraseSet(t, d, "b", "P").Phrases {
		got = append(got, p.String())
	}
	if strings.Join(got, " | ") != "[big-] [-gorilla] [x]" {
		t.Errorf("phrases = %q", got)
	}
}

// §4.3: saving a loaded phrase changes it in one step, in place; a second
// save of the same change names the missing phrase and adds nothing.
// R-WEAK-5: only adding terms is free on a locked block.
func TestPhraseSetChange(t *testing.T) {
	d := testDB(t)
	mustRun(t, "block", "create", "b")
	mustRun(t, "phrase-set", "create", "b", "P")
	seven := "[a, b] [c, d] [e] [f] [g]? [h] [i]"
	mustRun(t, "phrase-set", "add", "b", "P", "[x] [y]", seven, "[z] [w]")
	// Copy one term set's terms into another.
	copied := "[a, b] [c, d, a, b] [e] [f] [g]? [h] [i]"
	mustRun(t, "phrase-set", "change", "b", "P", seven, "[A, B] [c, d, a, b] [e] [f] [g]? [h] [i]")
	texts := func() string {
		var out []string
		for _, p := range phraseSet(t, d, "b", "P").Phrases {
			out = append(out, p.String())
		}
		return strings.Join(out, " | ")
	}
	if got := texts(); got != "[x] [y] | "+copied+" | [z] [w]" {
		t.Errorf("after change: %q", got)
	}
	if err := runCLI(t, "phrase-set", "change", "b", "P", seven, copied+" [j]"); err == nil || !strings.Contains(err.Error(), "has no phrase") {
		t.Errorf("changing a phrase that is gone: %v", err)
	}
	// Changing into a phrase the set has merges them.
	mustRun(t, "phrase-set", "change", "b", "P", "[z] [w]", "[x] [y]")
	if got := texts(); got != "[x] [y] | "+copied {
		t.Errorf("after merge: %q", got)
	}
	// A stored length equal to the default still matches.
	mustRun(t, "phrase-set", "add", "b", "P", "[q] [r] [s]? :2")
	mustRun(t, "phrase-set", "change", "b", "P", "[q] [r] [s]?", "[q] [r, t] [s]?")

	if err := d.ActivateBlock("b", true, 300, 0, false); err != nil {
		t.Fatal(err)
	}
	mustRun(t, "phrase-set", "change", "b", "P", copied, "[a, b, k] [c, d, a, b] [e] [f] [g]? [h] [i]")
	for _, to := range []string{"[x] [y, v]?", "[x] [y] [v]", "[x]  [v]", "[x] [y] :2 [v]?"} {
		if err := runCLI(t, "phrase-set", "change", "b", "P", "[x] [y]", to); err == nil {
			t.Errorf("change to %s on a locked block was allowed", to)
		}
	}
}

// Phrases stored by older versions (migrated word combinations, imports)
// may differ from their typed form in case, spacing or a spelled-out
// default length; removing or changing them must still find them.
func TestPhraseSetOldStoredForm(t *testing.T) {
	d := testDB(t)
	mustRun(t, "block", "create", "b")
	mustRun(t, "phrase-set", "create", "b", "P")
	s := phraseSet(t, d, "b", "P")
	raw, err := sql.Open("sqlite", os.Getenv("KC9K_DB")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	for _, spec := range []string{
		`{"sets":[{"terms":["A","B ","c"],"necessary":true},{"terms":["d","e","f"],"necessary":true}]}`,
		`{"sets":[{"terms":["x"],"necessary":true},{"terms":["y"],"necessary":true}],"length":2}`,
	} {
		if _, err := raw.Exec("INSERT INTO phrases (set_id, spec) VALUES (?, ?)", s.ID, spec); err != nil {
			t.Fatal(err)
		}
	}
	out, err := captureStdout(func() error { return runCLI(t, "gui-state") })
	if err != nil || !strings.Contains(out, `"text": "[a, b, c] [d, e, f]"`) && !strings.Contains(out, `"text":"[a, b, c] [d, e, f]"`) {
		t.Errorf("gui-state does not show the normalized phrase: %v", err)
	}
	// The owner's report: set 2's terms pasted into set 1, then saved.
	mustRun(t, "phrase-set", "change", "b", "P", "[a, b, c] [d, e, f]", "[a, b, c, d, e, f] [d, e, f]")
	mustRun(t, "phrase-set", "add", "b", "P", "[X] [Y]") // already there
	mustRun(t, "phrase-set", "remove", "b", "P", "[x] [y]")
	var got []string
	for _, p := range phraseSet(t, d, "b", "P").Phrases {
		got = append(got, p.String())
	}
	if strings.Join(got, " | ") != "[a, b, c, d, e, f] [d, e, f]" {
		t.Errorf("phrases = %q", got)
	}
}

// Owner 2026-12-15: the GUI makes blocks, lists and phrase sets with no
// action ticked (--no-action); the command line keeps blocking by default.
func TestCreateWithNoAction(t *testing.T) {
	d := testDB(t)
	mustRun(t, "block", "create", "b", "--no-action")
	mustRun(t, "list", "create", "b", "More", "--no-action")
	mustRun(t, "list", "create", "b", "Plain")
	mustRun(t, "phrase-set", "create", "b", "--no-action")
	detail, err := d.GetBlock("b")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range detail.Lists.Blacklists() {
		if want := l.Name == "Plain"; (len(l.Actions) > 0) != want {
			t.Errorf("%s: actions %v", l.Name, l.Actions)
		}
	}
	sets, err := d.PhraseSets("b")
	if err != nil || len(sets) != 1 || len(sets[0].Actions) != 0 || sets[0].Name != "Phrase set 1" {
		t.Errorf("phrase set: %+v %v", sets, err)
	}
}
