// phrases.go — phrase sets (§3.1, §3.2, R-PHRASE-1 to 10): named sets of
// phrases inside a block, each with a scope (url, title, text), its own
// actions with a threshold (how many different phrases must match), and
// test mode, like a blacklist. A phrase is term sets, each a list of terms
// and necessary or optional, and a length; it is stored as JSON.
package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const phrasesSchema = `CREATE TABLE IF NOT EXISTS phrase_sets (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    block_id INTEGER NOT NULL,
    name     TEXT NOT NULL,
    in_url   BOOLEAN NOT NULL DEFAULT 0,
    in_title BOOLEAN NOT NULL DEFAULT 0,
    in_text  BOOLEAN NOT NULL DEFAULT 1,
    test     BOOLEAN NOT NULL DEFAULT 0,
    UNIQUE (block_id, name),
    FOREIGN KEY (block_id) REFERENCES blocks(id) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS phrase_set_actions (
    set_id    INTEGER NOT NULL,
    action    TEXT NOT NULL,
    threshold INTEGER NOT NULL DEFAULT 1,
    param     TEXT NOT NULL DEFAULT '',
    minutes   INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (set_id, action),
    FOREIGN KEY (set_id) REFERENCES phrase_sets(id) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS phrases (
    id     INTEGER PRIMARY KEY AUTOINCREMENT,
    set_id INTEGER NOT NULL,
    spec   TEXT NOT NULL,
    FOREIGN KEY (set_id) REFERENCES phrase_sets(id) ON DELETE CASCADE
);`

// WordSet is a term set (§3.1, owner 2026-12-15: "term set" renamed): one
// place of a phrase, the terms that may fill it, and its name.
type WordSet struct {
	Name      string   `json:"name,omitempty"`
	Terms     []string `json:"terms"`
	Necessary bool     `json:"necessary"`
}

// Phrase is a name, term sets and a length (0: the number of necessary
// sets). Its name and its term sets' names are labels: two phrases that
// differ only in them are one phrase (Key).
type Phrase struct {
	Name   string    `json:"name,omitempty"`
	Sets   []WordSet `json:"sets"`
	Length int       `json:"length,omitempty"`
}

// cleanName trims a name and keeps out what its text form uses ([ ] : ,).
func cleanName(name string) string {
	name = strings.Map(func(r rune) rune {
		if strings.ContainsRune("[]:,", r) {
			return ' '
		}
		return r
	}, name)
	return strings.Join(strings.Fields(name), " ")
}

// Unnamed is the phrase without its names (what makes it the phrase it is).
func (p Phrase) Unnamed() Phrase {
	out := Phrase{Length: p.Length}
	for _, s := range p.Sets {
		out.Sets = append(out.Sets, WordSet{Terms: s.Terms, Necessary: s.Necessary})
	}
	return out
}

// DefaultNames names an unnamed phrase "Phrase N" (the first N no other
// phrase of taken has) and its unnamed term sets "Term set i", by place.
func (p Phrase) DefaultNames(taken []string) Phrase {
	out := p
	out.Sets = append([]WordSet{}, p.Sets...)
	for n := 1; out.Name == ""; n++ {
		if name := fmt.Sprintf("Phrase %d", n); !slices.Contains(taken, name) {
			out.Name = name
		}
	}
	for i := range out.Sets {
		if out.Sets[i].Name == "" {
			out.Sets[i].Name = fmt.Sprintf("Term set %d", i+1)
		}
	}
	return out
}

// MaxWordSets is only a sanity bound: a phrase may have any number of word
// sets (§4.3).
const MaxWordSets = 100

// Normalize trims
// and lowercases the terms, and drops empty ones.
func (p Phrase) Normalize() Phrase {
	out := Phrase{Name: cleanName(p.Name), Length: p.Length}
	for _, s := range p.Sets {
		set := WordSet{Name: cleanName(s.Name), Necessary: s.Necessary}
		for _, t := range s.Terms {
			if t = strings.ToLower(strings.Join(strings.Fields(t), " ")); t != "" && strings.Trim(t, "*-") != "" {
				set.Terms = append(set.Terms, t)
			}
		}
		out.Sets = append(out.Sets, set)
	}
	return out
}

// Necessary counts the necessary term sets.
func (p Phrase) Necessary() int {
	n := 0
	for _, s := range p.Sets {
		if s.Necessary {
			n++
		}
	}
	return n
}

// MinLength is the shortest phrase length allowed: the necessary term sets,
// but at least two terms (R-PHRASE-1).
func (p Phrase) MinLength() int {
	return max(p.Necessary(), 2)
}

// Check refuses a phrase that can't be used (R-PHRASE-1, R-PHRASE-8).
func (p Phrase) Check() error {
	if len(p.Sets) < 2 {
		return fmt.Errorf("a phrase needs at least two term sets, such as [red, blue] [car, bike]")
	}
	if len(p.Sets) > MaxWordSets {
		return fmt.Errorf("a phrase has at most %d term sets", MaxWordSets)
	}
	// Which term sets hold a bridge's start (big-) and end (-gorilla); a
	// middle link (-strong-) is both.
	outs, ins := make([]bool, len(p.Sets)), make([]bool, len(p.Sets))
	for i, s := range p.Sets {
		if len(s.Terms) == 0 {
			return fmt.Errorf("a term set is empty")
		}
		for _, t := range s.Terms {
			if len(t) > 100 {
				return fmt.Errorf("the term %q is too long", t[:20]+"…")
			}
			in, out := BridgeEnds(t)
			ins[i] = ins[i] || in
			outs[i] = outs[i] || out
		}
	}
	// elsewhere reports whether a term set other than those skipped has it.
	elsewhere := func(has []bool, skip ...int) bool {
		for i, h := range has {
			if h && !slices.Contains(skip, i) {
				return true
			}
		}
		return false
	}
	for i, s := range p.Sets {
		for _, t := range s.Terms {
			switch in, out := BridgeEnds(t); {
			case in && out:
				if len(p.Sets) < 3 {
					return fmt.Errorf("a middle link (%s) needs at least three term sets", t)
				}
				ok := false
				for a := range p.Sets {
					if outs[a] && a != i && elsewhere(ins, i, a) {
						ok = true
					}
				}
				if !ok {
					return fmt.Errorf("the middle link %s needs a term ending in - (big-) and one starting with - (-gorilla), each in another term set", t)
				}
			case in && !elsewhere(outs, i):
				return fmt.Errorf("a bridge needs both ends: %s needs a term ending in - (big-) in another term set", t)
			case out && !elsewhere(ins, i):
				return fmt.Errorf("a bridge needs both ends: %s needs a term starting with - (-gorilla) in another term set", t)
			}
		}
	}
	if p.Length != 0 && (p.Length < p.MinLength() || p.Length > len(p.Sets)) {
		return fmt.Errorf("the phrase length is from %d (its necessary term sets, at least 2) to %d (all its term sets)", p.MinLength(), len(p.Sets))
	}
	return nil
}

// BridgeEnds reports whether a term ends a bridge (-gorilla) or starts one
// (big-); a middle link (-strong-) does both (R-PHRASE-7).
func BridgeEnds(term string) (in, out bool) {
	return strings.HasPrefix(term, "-"), strings.HasSuffix(term, "-") && len(term) > 1
}

// String writes a phrase as it is typed: [a, b] [c] [d]? with :N for a
// length other than the default, and its names unless they are the
// defaults ("Phrase 2", "Term set 1" for the first): "Cars: [Colour: red,
// blue] [car]".
func (p Phrase) String() string {
	var parts []string
	for i, s := range p.Sets {
		name := ""
		if s.Name != "" && s.Name != fmt.Sprintf("Term set %d", i+1) {
			name = s.Name + ": "
		}
		part := "[" + name + strings.Join(s.Terms, ", ") + "]"
		if !s.Necessary {
			part += "?"
		}
		parts = append(parts, part)
	}
	out := strings.Join(parts, " ")
	if p.Length != 0 && p.Length != p.MinLength() {
		out += fmt.Sprintf(" :%d", p.Length)
	}
	if p.Name != "" && !defaultPhraseName.MatchString(p.Name) {
		out = p.Name + ": " + out
	}
	return out
}

// defaultPhraseName is the form of the names phrases get by default.
var defaultPhraseName = regexp.MustCompile(`^Phrase [0-9]+$`)

// ParsePhrase reads "[red, blue] [car, bike] [today]? :3": term sets
// in brackets, a ? after an optional one, and :N for
// the phrase length; it refuses a phrase that can't be used (Check).
func ParsePhrase(text string) (Phrase, error) {
	p, err := ParsePhraseLoose(text)
	if err != nil {
		return p, err
	}
	return p, p.Check()
}

// ParsePhraseLoose reads a phrase without checking it can be used: enough
// to find a stored phrase that today's rules would refuse, so it can still
// be removed or changed.
func ParsePhraseLoose(text string) (Phrase, error) {
	var p Phrase
	rest := strings.TrimSpace(text)
	// A name before the first [: "Cars: [red] [car]".
	if open := strings.Index(rest, "["); open > 0 {
		if head := strings.TrimSpace(rest[:open]); strings.HasSuffix(head, ":") {
			p.Name = strings.TrimSuffix(head, ":")
			rest = rest[open:]
		}
	}
	if i := strings.LastIndex(rest, ":"); i >= 0 && !strings.Contains(rest[i:], "]") {
		var n int
		if _, err := fmt.Sscanf(strings.TrimSpace(rest[i+1:]), "%d", &n); err != nil || n < 1 {
			return p, fmt.Errorf("after : comes the phrase length, a number")
		}
		p.Length = n
		rest = strings.TrimSpace(rest[:i])
	}
	for rest != "" {
		if !strings.HasPrefix(rest, "[") {
			return p, fmt.Errorf("write a phrase as term sets in brackets: [red, blue] [car, bike]")
		}
		end := strings.Index(rest, "]")
		if end < 0 {
			return p, fmt.Errorf("a [ has no ]")
		}
		set := WordSet{Necessary: true}
		inside := rest[1:end]
		// A term set's name before a colon: [Colour: red, blue].
		if colon := strings.Index(inside, ":"); colon >= 0 && !strings.Contains(inside[:colon], ",") {
			set.Name, inside = inside[:colon], inside[colon+1:]
		}
		for _, t := range strings.Split(inside, ",") {
			if t = strings.TrimSpace(t); t != "" {
				set.Terms = append(set.Terms, t)
			}
		}
		rest = strings.TrimSpace(rest[end+1:])
		if strings.HasPrefix(rest, "?") {
			set.Necessary = false
			rest = strings.TrimSpace(rest[1:])
		}
		p.Sets = append(p.Sets, set)
	}
	return p.Normalize(), nil
}

// PhraseSet is a block's phrase set.
type PhraseSet struct {
	ID      int
	Name    string
	Where   Where
	Test    bool
	Actions []ListAction // Distinct is the threshold: different phrases
	Phrases []Phrase
}

// Action returns one of the set's actions.
func (s PhraseSet) Action(name string) (ListAction, bool) {
	for _, a := range s.Actions {
		if a.Name == name {
			return a, true
		}
	}
	return ListAction{}, false
}

// hasPhrases reports whether a block has a phrase set that can act: with
// phrases and an action.
func (d *DB) hasPhrases(blockID int) bool {
	var n int
	err := d.conn.QueryRow(`SELECT COUNT(*) FROM phrase_sets s WHERE s.block_id = ?
		AND EXISTS (SELECT 1 FROM phrases p WHERE p.set_id = s.id)
		AND EXISTS (SELECT 1 FROM phrase_set_actions a WHERE a.set_id = s.id)`, blockID).Scan(&n)
	return err == nil && n > 0
}

// PhraseSets returns a block's phrase sets, in the order they were made.
func (d *DB) PhraseSets(block string) ([]PhraseSet, error) {
	blockID, err := d.getBlockID(block)
	if err != nil {
		return nil, err
	}
	rows, err := d.conn.Query("SELECT id, name, in_url, in_title, in_text, test FROM phrase_sets WHERE block_id = ? ORDER BY id", blockID)
	if err != nil {
		return nil, fmt.Errorf("failed to read phrase sets: %w", err)
	}
	var out []PhraseSet
	for rows.Next() {
		var s PhraseSet
		if err := rows.Scan(&s.ID, &s.Name, &s.Where.URL, &s.Where.Title, &s.Where.Text, &s.Test); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, s)
	}
	rows.Close()
	for i := range out {
		if err := d.fillPhraseSet(&out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// PhraseSetByID returns a phrase set with the name of its block.
func (d *DB) PhraseSetByID(id int) (PhraseSet, string, error) {
	var s PhraseSet
	var block string
	err := d.conn.QueryRow(`SELECT s.id, s.name, s.in_url, s.in_title, s.in_text, s.test, b.name
		FROM phrase_sets s JOIN blocks b ON b.id = s.block_id WHERE s.id = ?`, id).
		Scan(&s.ID, &s.Name, &s.Where.URL, &s.Where.Title, &s.Where.Text, &s.Test, &block)
	if err == sql.ErrNoRows {
		return s, "", fmt.Errorf("there is no phrase set %d", id)
	}
	if err != nil {
		return s, "", err
	}
	return s, block, d.fillPhraseSet(&s)
}

func (d *DB) fillPhraseSet(s *PhraseSet) error {
	rows, err := d.conn.Query("SELECT action, threshold, param, minutes FROM phrase_set_actions WHERE set_id = ? ORDER BY action", s.ID)
	if err != nil {
		return err
	}
	for rows.Next() {
		a := ListAction{Hits: 1}
		if err := rows.Scan(&a.Name, &a.Distinct, &a.Param, &a.Minutes); err != nil {
			rows.Close()
			return err
		}
		s.Actions = append(s.Actions, a)
	}
	rows.Close()
	rows, err = d.conn.Query("SELECT spec FROM phrases WHERE set_id = ? ORDER BY id", s.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return err
		}
		var p Phrase
		if json.Unmarshal([]byte(raw), &p) != nil {
			continue
		}
		// One phrase stored twice (a default length written out once and
		// once not) is shown and matched once.
		if key := p.Key(); !seen[key] {
			seen[key] = true
			s.Phrases = append(s.Phrases, p.Canonical())
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	s.Phrases = namedPhrases(s.Phrases)
	return nil
}

// namedPhrases gives every phrase and term set a name (DefaultNames):
// phrases stored before names, or added without one.
func namedPhrases(phrases []Phrase) []Phrase {
	var taken []string
	for _, p := range phrases {
		if p.Name != "" {
			taken = append(taken, p.Name)
		}
	}
	out := make([]Phrase, len(phrases))
	for i, p := range phrases {
		out[i] = p.DefaultNames(taken)
		if p.Name == "" {
			taken = append(taken, out[i].Name)
		}
	}
	return out
}

// FindPhraseSet returns a block's phrase set by name.
func (d *DB) FindPhraseSet(block, name string) (PhraseSet, error) {
	sets, err := d.PhraseSets(block)
	if err != nil {
		return PhraseSet{}, err
	}
	for _, s := range sets {
		if strings.EqualFold(s.Name, name) {
			return s, nil
		}
	}
	return PhraseSet{}, fmt.Errorf("block '%s' has no phrase set '%s'", block, name)
}

// phraseSetNameTaken reports whether another set of the block has the name,
// in any case: sets are found by name without regard to case.
func (d *DB) phraseSetNameTaken(blockID, except int, name string) bool {
	var n int
	err := d.conn.QueryRow("SELECT COUNT(*) FROM phrase_sets WHERE block_id = ? AND id != ? AND lower(name) = lower(?)",
		blockID, except, name).Scan(&n)
	return err == nil && n > 0
}

// CreatePhraseSet adds a phrase set that blocks what it matches.
func (d *DB) CreatePhraseSet(block, name string, where Where) (int, error) {
	if err := CheckListName(name); err != nil {
		return 0, err
	}
	if !where.Any() {
		return 0, fmt.Errorf("a phrase set looks at the address, the title or the text")
	}
	blockID, err := d.getBlockID(block)
	if err != nil {
		return 0, err
	}
	if d.phraseSetNameTaken(blockID, 0, name) {
		return 0, fmt.Errorf("the block already has a phrase set named '%s'", name)
	}
	res, err := d.conn.Exec("INSERT INTO phrase_sets (block_id, name, in_url, in_title, in_text) VALUES (?, ?, ?, ?, ?)",
		blockID, name, where.URL, where.Title, where.Text)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return 0, fmt.Errorf("the block already has a phrase set named '%s'", name)
		}
		return 0, fmt.Errorf("failed to create the phrase set: %w", err)
	}
	id, _ := res.LastInsertId()
	if _, err := d.conn.Exec("INSERT INTO phrase_set_actions (set_id, action) VALUES (?, ?)", id, ActionBlock); err != nil {
		return 0, err
	}
	return int(id), nil
}

// DeletePhraseSet removes a phrase set with its phrases.
func (d *DB) DeletePhraseSet(id int) error {
	_, err := d.conn.Exec("DELETE FROM phrase_sets WHERE id = ?", id)
	return err
}

// RenamePhraseSet renames a phrase set.
func (d *DB) RenamePhraseSet(id int, name string) error {
	if err := CheckListName(name); err != nil {
		return err
	}
	var blockID int
	if err := d.conn.QueryRow("SELECT block_id FROM phrase_sets WHERE id = ?", id).Scan(&blockID); err != nil {
		return fmt.Errorf("there is no phrase set %d", id)
	}
	if d.phraseSetNameTaken(blockID, id, name) {
		return fmt.Errorf("the block already has a phrase set named '%s'", name)
	}
	if _, err := d.conn.Exec("UPDATE phrase_sets SET name = ? WHERE id = ?", name, id); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return fmt.Errorf("the block already has a phrase set named '%s'", name)
		}
		return err
	}
	return nil
}

// SetPhraseSetWhere sets a phrase set's scope.
func (d *DB) SetPhraseSetWhere(id int, where Where) error {
	if !where.Any() {
		return fmt.Errorf("a phrase set looks at the address, the title or the text")
	}
	_, err := d.conn.Exec("UPDATE phrase_sets SET in_url = ?, in_title = ?, in_text = ? WHERE id = ?", where.URL, where.Title, where.Text, id)
	return err
}

// SetPhraseSetTest turns test mode on or off.
func (d *DB) SetPhraseSetTest(id int, on bool) error {
	_, err := d.conn.Exec("UPDATE phrase_sets SET test = ? WHERE id = ?", on, id)
	return err
}

// SetPhraseSetAction turns an action on (threshold 1) or off.
func (d *DB) SetPhraseSetAction(id int, action string, on bool, param string, minutes int) error {
	if !on {
		_, err := d.conn.Exec("DELETE FROM phrase_set_actions WHERE set_id = ? AND action = ?", id, action)
		return err
	}
	_, err := d.conn.Exec(`INSERT INTO phrase_set_actions (set_id, action, param, minutes) VALUES (?, ?, ?, ?)
		ON CONFLICT(set_id, action) DO UPDATE SET param = excluded.param, minutes = excluded.minutes`, id, action, param, minutes)
	return err
}

// SetPhraseSetThreshold sets how many different phrases an action needs.
func (d *DB) SetPhraseSetThreshold(id int, action string, n int) error {
	if n < 1 || n > MaxThreshold {
		return fmt.Errorf("the threshold is from 1 to %d", MaxThreshold)
	}
	res, err := d.conn.Exec("UPDATE phrase_set_actions SET threshold = ? WHERE set_id = ? AND action = ?", n, id, action)
	if err != nil {
		return err
	}
	if k, _ := res.RowsAffected(); k == 0 {
		return fmt.Errorf("the phrase set doesn't have the action %s", action)
	}
	return nil
}

// AddPhrase adds a phrase to a set, unless it has it already; it reports
// whether it was new.
func (d *DB) AddPhrase(id int, p Phrase) (bool, error) {
	p = p.Normalize()
	if err := p.Check(); err != nil {
		return false, err
	}
	if p.Name == "" {
		set, _, err := d.PhraseSetByID(id)
		if err != nil {
			return false, err
		}
		var taken []string
		for _, q := range set.Phrases {
			taken = append(taken, q.Name)
		}
		p = p.DefaultNames(taken)
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return false, err
	}
	if same, err := phraseRows(d.conn, id, p); err != nil || len(same) > 0 {
		return false, err
	}
	_, err = d.conn.Exec("INSERT INTO phrases (set_id, spec) VALUES (?, ?)", id, string(raw))
	return err == nil, err
}

// Key is what makes two phrases the same phrase: normalized, with the
// default length spelled the same way. Phrases stored by older versions
// (migrated combinations, imports) may differ from their typed form only
// in case, spacing or a spelled-out default length.
func (p Phrase) Key() string {
	p = p.Unnamed().Normalize()
	if p.Length == p.MinLength() {
		p.Length = 0
	}
	return p.String()
}

// Canonical is the phrase in its one stored form (Key's phrase): normalized,
// the default length written as 0.
func (p Phrase) Canonical() Phrase {
	n := p.Normalize()
	if n.Length == n.MinLength() {
		n.Length = 0
	}
	return n
}

// Same reports whether two phrases are one (equal keys).
func (p Phrase) Same(q Phrase) bool {
	return p.Key() == q.Key()
}

// phraseRows returns the ids of a set's stored phrases that are p.
func phraseRows(q interface {
	Query(string, ...any) (*sql.Rows, error)
}, id int, p Phrase) ([]int64, error) {
	rows, err := q.Query("SELECT id, spec FROM phrases WHERE set_id = ? ORDER BY id", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	key := p.Key()
	var out []int64
	for rows.Next() {
		var rowID int64
		var raw string
		if err := rows.Scan(&rowID, &raw); err != nil {
			return nil, err
		}
		var stored Phrase
		if json.Unmarshal([]byte(raw), &stored) == nil && stored.Key() == key {
			out = append(out, rowID)
		}
	}
	return out, rows.Err()
}

// RemovePhrase removes a phrase from a set; it reports whether it was there.
func (d *DB) RemovePhrase(id int, p Phrase) (bool, error) {
	ids, err := phraseRows(d.conn, id, p)
	if err != nil {
		return false, err
	}
	for _, rowID := range ids {
		if _, err := d.conn.Exec("DELETE FROM phrases WHERE id = ?", rowID); err != nil {
			return false, err
		}
	}
	return len(ids) > 0, nil
}

// ReplacePhrase changes a phrase of a set in place (it keeps its place in
// the list); if the set already has the new one, the old one just goes. It
// reports whether the old one was there.
func (d *DB) ReplacePhrase(id int, old, p Phrase) (bool, error) {
	p = p.Normalize()
	if err := p.Check(); err != nil {
		return false, err
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return false, err
	}
	tx, err := d.conn.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	olds, err := phraseRows(tx, id, old)
	if err != nil || len(olds) == 0 {
		return false, err
	}
	// Names not given are kept: the phrase's, and each term set's by place.
	var stored Phrase
	var oldRaw string
	if tx.QueryRow("SELECT spec FROM phrases WHERE id = ?", olds[0]).Scan(&oldRaw) == nil && json.Unmarshal([]byte(oldRaw), &stored) == nil {
		if p.Name == "" {
			p.Name = stored.Name
		}
		for i := range p.Sets {
			if p.Sets[i].Name == "" && i < len(stored.Sets) {
				p.Sets[i].Name = stored.Sets[i].Name
			}
		}
		if raw, err = json.Marshal(p); err != nil {
			return false, err
		}
	}
	news, err := phraseRows(tx, id, p)
	if err != nil {
		return false, err
	}
	// The first old row becomes the new phrase, unless the set has it
	// already; other copies of the old one go.
	drop := olds[1:]
	if len(news) > 0 && news[0] != olds[0] {
		drop = olds
	} else if _, err := tx.Exec("UPDATE phrases SET spec = ? WHERE id = ?", string(raw), olds[0]); err != nil {
		return false, err
	}
	for _, rowID := range drop {
		if _, err := tx.Exec("DELETE FROM phrases WHERE id = ?", rowID); err != nil {
			return false, err
		}
	}
	return true, tx.Commit()
}

// Widens reports whether p matches everything old matches: the same word
// sets, each just as necessary and holding at least old's terms, and the
// same phrase length (R-WEAK-5: such a change is not weakening).
func (p Phrase) Widens(old Phrase) bool {
	p, old = p.Normalize(), old.Normalize()
	if len(p.Sets) != len(old.Sets) || p.effectiveLength() != old.effectiveLength() {
		return false
	}
	for i, s := range old.Sets {
		if s.Necessary != p.Sets[i].Necessary {
			return false
		}
		for _, t := range s.Terms {
			if !slices.Contains(p.Sets[i].Terms, t) {
				return false
			}
		}
	}
	return true
}

func (p Phrase) effectiveLength() int {
	if p.Length == 0 {
		return p.MinLength()
	}
	return p.Length
}

// AddPhraseSet adds a whole phrase set to a block (from an import or a
// cluster), with its scope, actions, test mode and phrases, in one go.
func (d *DB) AddPhraseSet(block string, s PhraseSet) error {
	if err := CheckListName(s.Name); err != nil {
		return err
	}
	if !s.Where.Any() {
		return fmt.Errorf("a phrase set looks at the address, the title or the text")
	}
	blockID, err := d.getBlockID(block)
	if err != nil {
		return err
	}
	if d.phraseSetNameTaken(blockID, 0, s.Name) {
		return fmt.Errorf("the block already has a phrase set named '%s'", s.Name)
	}
	actions := s.Actions
	if len(actions) == 0 {
		actions = []ListAction{{Name: ActionBlock, Distinct: 1, Hits: 1}}
	}
	tx, err := d.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec("INSERT INTO phrase_sets (block_id, name, in_url, in_title, in_text, test) VALUES (?, ?, ?, ?, ?, ?)",
		blockID, s.Name, s.Where.URL, s.Where.Title, s.Where.Text, s.Test)
	if err != nil {
		return fmt.Errorf("failed to create the phrase set: %w", err)
	}
	id, _ := res.LastInsertId()
	for _, a := range actions {
		n := a.Distinct
		if n < 1 || n > MaxThreshold {
			n = 1
		}
		if _, err := tx.Exec("INSERT INTO phrase_set_actions (set_id, action, threshold, param, minutes) VALUES (?, ?, ?, ?, ?)",
			id, a.Name, n, a.Param, a.Minutes); err != nil {
			return err
		}
	}
	seen := map[string]bool{}
	// A file from before names (2026-12-15) gives none: stored named.
	for _, p := range namedPhrases(s.Phrases) {
		p = p.Normalize()
		if err := p.Check(); err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		raw, err := json.Marshal(p)
		if err != nil {
			return err
		}
		if seen[string(raw)] {
			continue
		}
		seen[string(raw)] = true
		if _, err := tx.Exec("INSERT INTO phrases (set_id, spec) VALUES (?, ?)", id, string(raw)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// CopyPhraseSet copies a phrase set as it is stored (scope, test mode,
// actions, phrases, also ones in older forms today's rules refuse) into a
// block: a draft or a duplicate (§4.3), or a set a draft added, on save.
func (d *DB) CopyPhraseSet(setID int, block string) error {
	blockID, err := d.getBlockID(block)
	if err != nil {
		return err
	}
	var name string
	var where Where
	var test bool
	if err := d.conn.QueryRow("SELECT name, in_url, in_title, in_text, test FROM phrase_sets WHERE id = ?", setID).
		Scan(&name, &where.URL, &where.Title, &where.Text, &test); err != nil {
		return fmt.Errorf("failed to read the phrase set: %w", err)
	}
	if d.phraseSetNameTaken(blockID, 0, name) {
		return fmt.Errorf("the block already has a phrase set named '%s'", name)
	}
	tx, err := d.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec("INSERT INTO phrase_sets (block_id, name, in_url, in_title, in_text, test) VALUES (?, ?, ?, ?, ?, ?)",
		blockID, name, where.URL, where.Title, where.Text, test)
	if err != nil {
		return fmt.Errorf("failed to copy the phrase set: %w", err)
	}
	id, _ := res.LastInsertId()
	if _, err := tx.Exec(`INSERT INTO phrase_set_actions (set_id, action, threshold, param, minutes)
		SELECT ?, action, threshold, param, minutes FROM phrase_set_actions WHERE set_id = ?`, id, setID); err != nil {
		return fmt.Errorf("failed to copy the phrase set's actions: %w", err)
	}
	if _, err := tx.Exec(`INSERT INTO phrases (set_id, spec) SELECT ?, spec FROM phrases WHERE set_id = ? ORDER BY id`,
		id, setID); err != nil {
		return fmt.Errorf("failed to copy the phrases: %w", err)
	}
	return tx.Commit()
}

// CopyPhraseSets copies every phrase set of a block into another.
func (d *DB) CopyPhraseSets(from, to string) error {
	sets, err := d.PhraseSets(from)
	if err != nil {
		return err
	}
	for _, s := range sets {
		if err := d.CopyPhraseSet(s.ID, to); err != nil {
			return err
		}
	}
	return nil
}

// phraseNamesSeen: the highest phrase row migratePhraseNames has read.
const phraseNamesSeen = "migrated.phrase_names"

// migratePhraseNames stores the names of phrases and term sets that were
// stored without them (before 2026-12-15, or moved from combinations):
// the names they are shown with now (namedPhrases, in row order), so a
// name no longer shifts when an earlier phrase goes (owner 2026-12-16:
// existing data migrated). Only rows added since it last ran are read.
func migratePhraseNames(conn *sql.DB) error {
	tx, err := conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var seen int64
	_ = tx.QueryRow("SELECT CAST(value AS INTEGER) FROM settings WHERE key = ?", phraseNamesSeen).Scan(&seen)
	var sets []int
	rows, err := tx.Query("SELECT DISTINCT set_id FROM phrases WHERE id > ?", seen)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		sets = append(sets, id)
	}
	rows.Close()
	type row struct {
		id     int64
		phrase Phrase
	}
	for _, set := range sets {
		var all []row
		rows, err := tx.Query("SELECT id, spec FROM phrases WHERE set_id = ? ORDER BY id", set)
		if err != nil {
			return err
		}
		for rows.Next() {
			var r row
			var raw string
			if err := rows.Scan(&r.id, &raw); err != nil {
				rows.Close()
				return err
			}
			if json.Unmarshal([]byte(raw), &r.phrase) == nil {
				all = append(all, r)
			}
		}
		rows.Close()
		// Named as a read names them: one phrase stored twice once.
		var shown []Phrase
		first := map[string]int{}
		for _, r := range all {
			if _, ok := first[r.phrase.Key()]; !ok {
				first[r.phrase.Key()] = len(shown)
				shown = append(shown, r.phrase)
			}
		}
		named := namedPhrases(shown)
		for _, r := range all {
			want := named[first[r.phrase.Key()]]
			p := r.phrase
			changed := p.Name == ""
			if changed {
				p.Name = want.Name
			}
			p.Sets = append([]WordSet{}, p.Sets...)
			for i := range p.Sets {
				if p.Sets[i].Name == "" {
					p.Sets[i].Name = fmt.Sprintf("Term set %d", i+1)
					changed = true
				}
			}
			if !changed {
				continue
			}
			raw, err := json.Marshal(p)
			if err != nil {
				return err
			}
			if _, err := tx.Exec("UPDATE phrases SET spec = ? WHERE id = ?", string(raw), r.id); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(`INSERT INTO settings (key, value) SELECT ?, COALESCE(MAX(id), 0) FROM phrases
		WHERE true ON CONFLICT(key) DO UPDATE SET value = excluded.value`, phraseNamesSeen); err != nil {
		return err
	}
	return tx.Commit()
}
