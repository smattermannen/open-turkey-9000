// phrases.go — kc9k phrase-set: phrase sets (§3.1, §3.2, R-PHRASE-1 to 10).
//
//	kc9k phrase-set show <block> [<set>]
//	kc9k phrase-set create <block> [<set>] [--url --title --text]
//	kc9k phrase-set add <block> <set> "Cars: [Colour: red, blue] [car, bike]" ...
//	kc9k phrase-set remove <block> <set> "<phrase>"
//	kc9k phrase-set change <block> <set> "<old phrase>" "<new phrase>"
//	kc9k phrase-set scope <block> <set> url|title|text on|off
//	kc9k phrase-set action <block> <set> <action> on|off [--url U --image F --for D]
//	kc9k phrase-set threshold <block> <set> <action> <n>
//	kc9k phrase-set test <block> <set> on|off
//	kc9k phrase-set rename <block> <set> <new name>
//	kc9k phrase-set delete <block> <set>
//	kc9k phrase-set export <block> <set>          (one phrase per line)
//	kc9k phrase-set import <block> <set> <file>
//
// Strengthening is always allowed (adding a phrase, ticking a place or an
// action, a lower threshold, test mode off); everything else weakens the
// block and is refused while it is locked (R-LOCK-1).
package cli

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/smattermannen/kc9k/internal/db"
	"github.com/spf13/cobra"
)

var phraseSetCmd = &cobra.Command{
	Use:   "phrase-set",
	Short: "Phrase sets: terms that count only together, such as [red, blue] [car, bike]",
	Long: `A phrase set is a named set of phrases in a block, with a scope (where it
looks: url, title, text) and its own actions, like a blacklist. A phrase is
two or more term sets in brackets; a match takes one term from each, directly
after each other in any order, in one sentence:

  [red, blue] [car, bike]             matches "a red car", not "it was red, car keys"
  [long cat, neko] [running, sitting] matches "long cat running" and "long-cat sitting"
  [big-, strong] [-gorilla, cat]      a bridge: up to 20 words between big and gorilla
  [red] [car] [big]?                  a ? makes a term set (third or later) optional
  [red] [car] [big, small]? :3        :N is the phrase length: how many terms a match needs
  Cars: [Colour: red, blue] [car]     a phrase's name before it, a term set's in its brackets

Phrases and term sets without a name are called Phrase 1, Term set 1 and so
on. In a term, * matches inside a word (car*). Each action has a threshold:
how many different phrases of the set must match (default 1). The block's
exceptions spare pages from its phrase sets too.`,
}

func phraseSetArgs(database *db.DB, block, name string) (db.PhraseSet, error) {
	if _, err := database.GetBlock(block); err != nil {
		return db.PhraseSet{}, err
	}
	return database.FindPhraseSet(block, name)
}

var phraseSetShowCmd = &cobra.Command{
	Use:   "show <block> [<set>]",
	Short: "Show a block's phrase sets, or one with its phrases",
	Args:  cobra.RangeArgs(1, 2),
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		if len(args) == 2 {
			if err := revealBlock(database, args[0]); err != nil {
				return err
			}
		}
		sets, err := database.PhraseSets(args[0])
		if err != nil {
			return err
		}
		if len(sets) == 0 {
			fmt.Printf("Block '%s' has no phrase sets.\n", args[0])
		}
		if len(args) == 2 {
			if _, err := database.FindPhraseSet(args[0], args[1]); err != nil {
				return err
			}
		}
		for _, s := range sets {
			if len(args) == 2 && !strings.EqualFold(s.Name, args[1]) {
				continue
			}
			var acts []string
			for _, a := range s.Actions {
				acts = append(acts, fmt.Sprintf("%s (%d)", a.Name, a.Distinct))
			}
			test := ""
			if s.Test {
				test = "; test mode"
			}
			fmt.Printf("%s looks at: %s; actions: %s%s; %d phrases\n", s.Name, s.Where, strings.Join(acts, ", "), test, len(s.Phrases))
			if len(args) == 2 {
				for _, p := range s.Phrases {
					fmt.Printf("  %s\n", p)
				}
			}
		}
		return nil
	}),
}

var phraseSetCreateCmd = &cobra.Command{
	Use:   "create <block> [<set>] [--url --title --text]",
	Short: "Make a phrase set (looks at the text unless told otherwise; named \"Phrase set N\" when no name is given)",
	Args:  cobra.RangeArgs(1, 2),
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		if len(args) == 1 {
			sets, err := database.PhraseSets(args[0])
			if err != nil {
				return err
			}
			args = append(args, nextPhraseSetName(sets))
		}
		var where db.Where
		for _, place := range []string{db.PlaceURL, db.PlaceTitle, db.PlaceText} {
			if on, _ := cmd.Flags().GetBool(place); on {
				where = where.With(place, true)
			}
		}
		if !where.Any() {
			where.Text = true
		}
		if err := ensureEditable(database, args[0], true); err != nil {
			return err
		}
		id, err := database.CreatePhraseSet(args[0], args[1], where)
		if err != nil {
			return err
		}
		if none, _ := cmd.Flags().GetBool("no-action"); none {
			if err := database.SetPhraseSetAction(id, db.ActionBlock, false, "", 0); err != nil {
				return err
			}
		}
		fmt.Printf("Phrase set '%s' added to block '%s' (looks at: %s).\n", args[1], args[0], where)
		return nil
	}),
}

// nextPhraseSetName is the first "Phrase set N" a block's sets don't have.
func nextPhraseSetName(sets []db.PhraseSet) string {
	for n := 1; ; n++ {
		name := fmt.Sprintf("Phrase set %d", n)
		if !slices.ContainsFunc(sets, func(s db.PhraseSet) bool { return strings.EqualFold(s.Name, name) }) {
			return name
		}
	}
}

var phraseSetAddCmd = &cobra.Command{
	Use:   "add <block> <set> <phrase>...",
	Short: "Add phrases (always allowed: it makes the block stricter)",
	Args:  cobra.MinimumNArgs(3),
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		return phraseAdd(database, args[0], args[1], args[2:])
	}),
}

// phraseAdd adds typed phrases to a set: all are checked before any is
// added. Adding is always allowed (it makes the block stricter).
func phraseAdd(database *db.DB, block, set string, texts []string) error {
	s, err := phraseSetArgs(database, block, set)
	if err != nil {
		return err
	}
	var phrases []db.Phrase
	for _, text := range texts {
		p, err := db.ParsePhrase(text)
		if err != nil {
			return fmt.Errorf("%q: %w", text, err)
		}
		phrases = append(phrases, p)
	}
	if err := ensureEditable(database, block, true); err != nil {
		return err
	}
	added := 0
	for _, p := range phrases {
		ok, err := database.AddPhrase(s.ID, p)
		if err != nil {
			return err
		}
		if ok {
			added++
		}
	}
	if err := reapplyIfActive(database, block); err != nil {
		return err
	}
	noun := "phrases"
	if added == 1 {
		noun = "phrase"
	}
	fmt.Printf("%d %s added to '%s' of '%s'.\n", added, noun, s.Name, block)
	return nil
}

var phraseSetExportCmd = &cobra.Command{
	Use:   "export <block> <set>",
	Short: "Print a phrase set's phrases, one per line (redirect to a .txt file to save them)",
	Args:  cobra.ExactArgs(2),
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		s, err := phraseSetArgs(database, args[0], args[1])
		if err != nil {
			return err
		}
		for _, p := range s.Phrases {
			fmt.Println(p)
		}
		return nil
	}),
}

var phraseSetImportCmd = &cobra.Command{
	Use:   "import <block> <set> <file>",
	Short: "Add phrases from a text file with one phrase per line",
	Long: `Adds a file's phrases ("[red, blue] [car, bike]", one per line, #
comments) to a phrase set. Lines that are entries (sites, rendered terms)
are left out and named: they go in a list. In the interface, Import… on a
phrase set takes a file of rendered terms too: they become one term set.`,
	Args: cobra.ExactArgs(3),
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		f, err := readEntries(args[2])
		if err != nil {
			return err
		}
		if len(f.Phrases) == 0 {
			return fmt.Errorf("%s holds %s, no phrases; entries go in a list ('kc9k list import')", args[2], describeEntryFile(f))
		}
		if err := phraseAdd(database, args[0], args[1], f.Phrases); err != nil {
			return err
		}
		noteLeftOut(f, true)
		return nil
	}),
}

var phraseSetRemoveCmd = &cobra.Command{
	Use:   "remove <block> <set> <phrase>...",
	Short: "Remove phrases (weakens the block)",
	Args:  cobra.MinimumNArgs(3),
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		s, err := phraseSetArgs(database, args[0], args[1])
		if err != nil {
			return err
		}
		// Every phrase must be there before any is removed. Read loosely:
		// a stored phrase today's rules refuse can still be removed.
		var phrases []db.Phrase
		for _, text := range args[2:] {
			p, err := db.ParsePhraseLoose(text)
			if err != nil {
				return fmt.Errorf("%q: %w", text, err)
			}
			stored, ok := storedPhrase(s, p)
			if !ok {
				return fmt.Errorf("'%s' has no phrase %s", s.Name, p)
			}
			phrases = append(phrases, stored)
		}
		if err := ensureEditable(database, args[0], false); err != nil {
			return err
		}
		for _, p := range phrases {
			if _, err := database.RemovePhrase(s.ID, p); err != nil {
				return err
			}
		}
		fmt.Printf("Removed from '%s' of '%s'.\n", s.Name, args[0])
		return settle(database, args[0])
	}),
}

// storedPhrase finds a set's phrase as it is stored: older versions may
// have stored it in other case or spacing, or with its default length
// spelled out, so phrases are compared by Key.
func storedPhrase(s db.PhraseSet, p db.Phrase) (db.Phrase, bool) {
	i := slices.IndexFunc(s.Phrases, func(q db.Phrase) bool { return q.Key() == p.Key() })
	if i < 0 {
		return db.Phrase{}, false
	}
	return s.Phrases[i], true
}

// renamesPhrase reports whether p gives stored's phrase or one of its term
// sets (by place) a name other than the one it has.
func renamesPhrase(stored, p db.Phrase) bool {
	if p.Name != "" && p.Name != stored.Name {
		return true
	}
	for i, set := range p.Sets {
		if set.Name != "" && (i >= len(stored.Sets) || set.Name != stored.Sets[i].Name) {
			return true
		}
	}
	return false
}

var phraseSetChangeCmd = &cobra.Command{
	Use:     "change <block> <set> <old phrase> <new phrase>",
	Aliases: []string{"edit"},
	Short:   "Change a phrase in one step (weakens the block unless the new one only adds terms)",
	Args:    cobra.ExactArgs(4),
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		s, err := phraseSetArgs(database, args[0], args[1])
		if err != nil {
			return err
		}
		// The old phrase is read loosely: one stored by an older version that
		// today's rules refuse can still be changed into a usable one.
		old, err := db.ParsePhraseLoose(args[2])
		if err != nil {
			return fmt.Errorf("%q: %w", args[2], err)
		}
		p, err := db.ParsePhrase(args[3])
		if err != nil {
			return fmt.Errorf("%q: %w", args[3], err)
		}
		stored, ok := storedPhrase(s, old)
		if !ok {
			return fmt.Errorf("'%s' has no phrase %s", s.Name, old)
		}
		renamed := renamesPhrase(stored, p)
		if p.Key() == stored.Key() && !renamed {
			fmt.Println("No change.")
			return nil
		}
		// Names are labels: a rename alone never weakens the block.
		if err := ensureEditable(database, args[0], p.Key() == stored.Key() || p.Widens(stored)); err != nil {
			return err
		}
		if _, err := database.ReplacePhrase(s.ID, stored, p); err != nil {
			return err
		}
		fmt.Printf("Changed in '%s' of '%s': %s\n", s.Name, args[0], p)
		return settle(database, args[0])
	}),
}

var phraseSetScopeCmd = &cobra.Command{
	Use:   "scope <block> <set> url|title|text on|off",
	Short: "Tick or untick where a phrase set looks (unticking weakens the block)",
	Args:  cobra.ExactArgs(4),
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		s, err := phraseSetArgs(database, args[0], args[1])
		if err != nil {
			return err
		}
		if !db.IsPlace(args[2]) || args[2] == db.PlaceAds || (args[3] != "on" && args[3] != "off") {
			return fmt.Errorf("usage: kc9k phrase-set scope <block> <set> url|title|text on|off")
		}
		on := args[3] == "on"
		if err := ensureEditable(database, args[0], on); err != nil {
			return err
		}
		if err := database.SetPhraseSetWhere(s.ID, s.Where.With(args[2], on)); err != nil {
			return err
		}
		fmt.Printf("'%s' of '%s' looks at: %s\n", s.Name, args[0], s.Where.With(args[2], on))
		return reapplyIfActive(database, args[0])
	}),
}

var phraseSetActionCmd = &cobra.Command{
	Use:   "action <block> <set> <action> on|off",
	Short: "Turn one of a phrase set's actions on or off (off weakens the block)",
	Args:  cobra.ExactArgs(4),
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		s, err := phraseSetArgs(database, args[0], args[1])
		if err != nil {
			return err
		}
		action := strings.ToLower(args[2])
		if !db.IsAction(action) {
			return fmt.Errorf("unknown action %q (use %s)", action, strings.Join(db.ActionNames, ", "))
		}
		if args[3] != "on" && args[3] != "off" {
			return fmt.Errorf("use 'on' or 'off'")
		}
		on := args[3] == "on"
		if on && (action == db.ActionMonk || action == db.ActionMode) {
			if err := requireMonkAck(cmd, "a phrase set's "+action+" action"); err != nil {
				return err
			}
		}
		if !on && (cmd.Flags().Changed("url") || cmd.Flags().Changed("image") || cmd.Flags().Changed("for") ||
			cmd.Flags().Changed("target") || cmd.Flags().Changed("custom")) {
			return fmt.Errorf("--url, --image, --target, --custom and --for only go with 'on'")
		}
		var set actionSettings
		if on {
			if set, err = readActionSettings(cmd, action); err != nil {
				return err
			}
		}
		// Turning on is stricter, unless it changes the settings of an
		// action the set has (another address).
		cur, has := s.Action(action)
		strengthens := on && (!has || db.ParamsStricter(action, cur.Param, set.param, cur.Minutes, set.minutes))
		if err := ensureEditable(database, args[0], strengthens); err != nil {
			return err
		}
		if err := database.SetPhraseSetAction(s.ID, action, on, set.param, set.minutes); err != nil {
			return err
		}
		fmt.Printf("'%s' of '%s': %s %s\n", s.Name, args[0], action, args[3])
		return settle(database, args[0])
	}),
}

var phraseSetThresholdCmd = &cobra.Command{
	Use:   "threshold <block> <set> <action> <n>",
	Short: "How many different phrases an action needs (a higher number weakens the block)",
	Args:  cobra.ExactArgs(4),
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		s, err := phraseSetArgs(database, args[0], args[1])
		if err != nil {
			return err
		}
		n, err := strconv.Atoi(args[3])
		if err != nil {
			return fmt.Errorf("the threshold is a number")
		}
		cur, has := s.Action(args[2])
		if !has {
			return fmt.Errorf("'%s' doesn't have the action %s", s.Name, args[2])
		}
		if err := ensureEditable(database, args[0], n <= cur.Distinct); err != nil {
			return err
		}
		if err := database.SetPhraseSetThreshold(s.ID, args[2], n); err != nil {
			return err
		}
		fmt.Printf("'%s' of '%s': %s needs %d different phrases\n", s.Name, args[0], args[2], n)
		return reapplyIfActive(database, args[0])
	}),
}

var phraseSetTestCmd = &cobra.Command{
	Use:   "test <block> <set> on|off",
	Short: "Test mode: show what the set finds in pages instead of acting (on weakens the block)",
	Args:  cobra.ExactArgs(3),
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		s, err := phraseSetArgs(database, args[0], args[1])
		if err != nil {
			return err
		}
		if args[2] != "on" && args[2] != "off" {
			return fmt.Errorf("use 'on' or 'off'")
		}
		on := args[2] == "on"
		if err := ensureEditable(database, args[0], !on); err != nil {
			return err
		}
		if err := database.SetPhraseSetTest(s.ID, on); err != nil {
			return err
		}
		fmt.Printf("Test mode for '%s' of '%s': %s\n", s.Name, args[0], args[2])
		return reapplyIfActive(database, args[0])
	}),
}

var phraseSetRenameCmd = &cobra.Command{
	Use:   "rename <block> <set> <new name>",
	Short: "Rename a phrase set",
	Args:  cobra.ExactArgs(3),
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		s, err := phraseSetArgs(database, args[0], args[1])
		if err != nil {
			return err
		}
		if err := database.RenamePhraseSet(s.ID, args[2]); err != nil {
			return err
		}
		fmt.Printf("Phrase set '%s' of '%s' is now '%s'.\n", s.Name, args[0], args[2])
		return nil
	}),
}

var phraseSetDeleteCmd = &cobra.Command{
	Use:   "delete <block> <set>",
	Short: "Delete a phrase set (weakens the block)",
	Args:  cobra.ExactArgs(2),
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		s, err := phraseSetArgs(database, args[0], args[1])
		if err != nil {
			return err
		}
		if err := ensureEditable(database, args[0], len(s.Phrases) == 0); err != nil {
			return err
		}
		if err := database.DeletePhraseSet(s.ID); err != nil {
			return err
		}
		fmt.Printf("Phrase set '%s' removed from '%s'.\n", s.Name, args[0])
		return settle(database, args[0])
	}),
}

func init() {
	for _, place := range []string{db.PlaceURL, db.PlaceTitle, db.PlaceText} {
		phraseSetCreateCmd.Flags().Bool(place, false, "Look at the page's "+map[string]string{"url": "address", "title": "title", "text": "text"}[place])
	}
	phraseSetCreateCmd.Flags().Bool("no-action", false, "No action ticked: it does nothing until one is")
	phraseSetActionCmd.Flags().String("url", "", "For redirect: the address to open instead")
	phraseSetActionCmd.Flags().String("image", "", "For image: the picture to show instead")
	addMonkAckFlag(phraseSetActionCmd)
	phraseSetActionCmd.Flags().String("for", "", "For monk, mode, logout and shutdown: how long (e.g. 30m, 2h)")
	addActionParamFlags(phraseSetActionCmd)
	phraseSetCmd.AddCommand(phraseSetShowCmd, phraseSetCreateCmd, phraseSetAddCmd, phraseSetRemoveCmd, phraseSetChangeCmd, phraseSetScopeCmd,
		phraseSetActionCmd, phraseSetThresholdCmd, phraseSetTestCmd, phraseSetRenameCmd, phraseSetDeleteCmd,
		phraseSetExportCmd, phraseSetImportCmd)
	rootCmd.AddCommand(phraseSetCmd)
}
