// This file defines the CLI commands for managing blocks in Killer Chicken 9000.
//
// A "block" is a named group of sites and applications that the user wants to
// block together. For example, a "social-media" block might contain the
// domains facebook.com, instagram.com and the processes discord, telegram.
//
// The commands here are the interface between the user and the database.
// Each command follows the same pattern:
//  1. Open the database (openDB)
//  2. Call the matching function in the db package
//  3. Print the result or the error message
//
// Every subcommand lives under "kc9k block":
//   - kc9k block create [name]
//   - kc9k block add-site [block] [domains...]
//   - kc9k block remove-site [block] [domains...]
//   - kc9k block add-app [block] [processes...]
//   - kc9k block remove-app [block] [processes...]
//   - kc9k block list
//   - kc9k block info [name]
//   - kc9k block remove [name]
//
// A locked block (any of its locks on, its schedule lock included) only
// accepts edits that make it stricter; see ensureEditable and gateEdit.
package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/smattermannen/kc9k/internal/blocker"
	"github.com/smattermannen/kc9k/internal/db"
	"github.com/smattermannen/kc9k/internal/enforce"
	"github.com/spf13/cobra"
)

// --------------------------------------------------------------------------
// Helper function to open the database
// --------------------------------------------------------------------------

// openDB opens the connection to the SQLite database.
// Before opening, we create the parent directory if it doesn't exist
// (os.MkdirAll). This is needed because SQLite doesn't create directories
// automatically — it only creates the .db file, and needs the directory to
// already exist.
//
// We use db.DefaultDBPath to keep the path centralized in the db package.
// If in the future we want to allow a custom path (via a flag), we just
// replace this constant with a configurable variable.
func openDB() (*db.DB, error) {
	path := db.ResolveDBPath()

	// filepath.Dir() extracts the parent directory from the full path.
	// Example: "/var/lib/kc9k/kc9k.db" → "/var/lib/kc9k"
	dir := filepath.Dir(path)

	// os.MkdirAll creates the directory and every required parent.
	// If the directory already exists, it does nothing (idempotent).
	// Permission 0755: owner can read/write/execute, others can read/execute.
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory '%s': %w", dir, err)
	}

	return db.OpenDB(path)
}

// ensureEditable refuses edits that would weaken a locked block (R-LOCK-1).
//
// A block is locked while any of its locks is on: a text, timer, password,
// restart or delay lock, or its schedule lock during its windows and for its
// lead time before each. An unlocked block is free to edit in any direction.
//
// Edits that can only make the block stricter (strengthens) are always
// allowed, locked or not: adding sites to a blacklist, removing exceptions,
// adding apps or patterns. Every other edit (removals, mode changes,
// deleting the block) passes false.
func ensureEditable(database *db.DB, name string, strengthens bool) error {
	if strengthens {
		return nil
	}
	if err := requireSettingsPassword(database); err != nil {
		return err
	}
	hold, err := blockHold(database, name, time.Now())
	if err != nil {
		return err
	}
	if hold.held() {
		if hold.scheduleFrozen && !hold.active {
			return refused(database, name, fmt.Errorf("block '%s' is locked by its schedule lock (a window is open or opens within %s); until then it can only be made stricter (%s)", name, time.Duration(hold.scheduleLead)*time.Minute, strengtheningEdits))
		}
		if hold.modeRun > hold.trusted && !hold.timeLocked() && !hold.charLocked && hold.passwordHash == "" && len(hold.layers) == 0 {
			m, _, _ := database.ModeOf(name)
			return refused(database, name, fmt.Errorf("block '%s' is locked while its mode '%s' runs (a Mode action), for %s more; until then it can only be made stricter (%s)",
				name, m.Name, humanDuration(time.Duration(hold.modeRun-hold.trusted)*time.Second), strengtheningEdits))
		}
		return refused(database, name, fmt.Errorf("block '%s' is locked; until its locks are lifted it can only be made stricter (%s)", name, strengtheningEdits))
	}
	return nil
}

// strengtheningEdits lists, for error messages, the edits a held block allows.
const strengtheningEdits = "add apps, window titles, blacklists or blacklist entries, tick more places or actions on a blacklist, lower its thresholds, remove exceptions, add locks with 'start', or extend its timer lock with 'extend'"

// blockEmpty reports whether a block has nothing to enforce (see
// db.BlockDetail.Empty).
func blockEmpty(d *db.BlockDetail) bool { return d.Empty() }

// --------------------------------------------------------------------------
// Parent command: block
// --------------------------------------------------------------------------

// blockCmd is the parent command of every block subcommand.
// It does nothing on its own — it only serves as a grouping.
// When the user types "kc9k block" without a subcommand,
// Cobra shows the help automatically.
var blockCmd = &cobra.Command{
	Use:   "block",
	Short: "Manage blocks of sites and applications",
}

// --------------------------------------------------------------------------
// Subcommand: block create
// --------------------------------------------------------------------------

// blockCreateCmd creates a new block with the given name, with an empty
// blacklist ("Blocked") and exception list ("Exceptions").
//
// Usage:
//
//	kc9k block create social-media
//	kc9k block create work --allowlist
var blockCreateCmd = &cobra.Command{
	Use:   "create [name]",
	Short: "Create a new block",
	Long: `Create a new block, with an empty blacklist ("Blocked") and exception list
("Exceptions") that look at addresses. See 'kc9k list' for more lists.

  --allowlist         Block every website (*.* in Blocked) except what you add
                      to Exceptions.
  --no-action         Its lists do nothing until an action is ticked (as the
                      GUI makes them).`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		allowlist, _ := cmd.Flags().GetBool("allowlist")
		var seeds []string
		if allowlist {
			seeds = []string{"*.*"}
		}

		database, err := openDB()
		if err != nil {
			return err
		}
		defer database.Close()

		if template, _ := cmd.Flags().GetString("preset"); template != "" {
			if allowlist {
				return fmt.Errorf("--preset and --allowlist don't go together")
			}
			return createFromTemplate(cmd, database, name, template) // §3.2
		}
		if err := database.CreateBlock(name); err != nil {
			return err
		}
		if none, _ := cmd.Flags().GetBool("no-action"); none {
			if err := dropListActions(database, name); err != nil {
				return err
			}
		}
		if len(seeds) > 0 {
			id, err := database.ListID(name, db.DefaultBlockedList)
			if err != nil {
				return err
			}
			if err := database.AddListEntries(id, seeds); err != nil {
				return err
			}
		}
		fmt.Printf("Block '%s' created successfully.\n", name)
		if allowlist {
			fmt.Printf("It blocks every website; add the ones to allow with 'kc9k block add-exception %s <sites>'.\n", name)
		}
		return nil
	},
}

// dropListActions unticks every action of a new block's blacklists (owner
// 2026-12-15: in the GUI no action is ticked by default).
func dropListActions(database *db.DB, block string) error {
	detail, err := database.GetBlock(block)
	if err != nil {
		return err
	}
	for _, l := range detail.Lists.Blacklists() {
		for _, a := range l.Actions {
			if err := database.SetListAction(l.ID, a.Name, false); err != nil {
				return err
			}
		}
	}
	return nil
}

// --------------------------------------------------------------------------
// Subcommand: block add-app
// --------------------------------------------------------------------------

// blockAddAppCmd adds one or more process names (apps) to an existing block.
// The first argument is the block name, and the rest are the process names.
//
// Usage: kc9k block add-app social-media discord telegram
var blockAddAppCmd = &cobra.Command{
	Use:   "add-app [block] [processes...]",
	Short: "Add applications to a block",
	// Same logic as add-site: needs the block name + at least 1 process.
	Args: cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		// The names of the processes to block (e.g. "discord", "telegram").
		processNames := args[1:]
		for _, p := range processNames {
			if err := blocker.ValidAppEntry(p); err != nil {
				return err
			}
		}

		database, err := openDB()
		if err != nil {
			return err
		}
		defer database.Close()

		// Blocked apps are killed in both modes, so adding one only
		// strengthens the block (ensureEditable lets it through).
		if err := ensureEditable(database, name, true); err != nil {
			return err
		}

		// A program given by its full path is also remembered by its
		// contents, so a renamed or moved copy of it is blocked too.
		for _, p := range args[1:] {
			if entry, ok := blocker.HashEntry(p); ok {
				processNames = append(processNames, entry)
			}
		}
		if err := database.AddApps(name, processNames); err != nil {
			return err
		}

		active, err := database.IsBlockActive(name)
		if err != nil {
			return err
		}
		if active {
			if err := enforce.ApplyFromDB(database); err != nil {
				return err
			}
		}

		fmt.Printf("Applications added to block '%s' successfully.\n", name)
		return nil
	},
}

// --------------------------------------------------------------------------
// Subcommand: block remove-app
// --------------------------------------------------------------------------

// blockRemoveAppCmd removes one or more process names (apps) from an existing block.
//
// Usage: kc9k block remove-app social-media discord telegram
var blockRemoveAppCmd = &cobra.Command{
	Use:   "remove-app [block] [processes...]",
	Short: "Remove applications from a block",
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		processNames := args[1:]

		database, err := openDB()
		if err != nil {
			return err
		}
		defer database.Close()

		detail, err := database.GetBlock(name)
		if err != nil {
			return err
		}
		if err := requireAll("app", name, detail.Apps, processNames); err != nil {
			return err
		}
		// A path's contents entry (see add-app) goes with it.
		for _, p := range args[1:] {
			for _, app := range detail.Apps {
				if blocker.HashEntryFor(app, p) {
					processNames = append(processNames, app)
				}
			}
		}
		proceed, err := gateEdit(cmd, database, name, false, db.Edit{Action: db.EditRemoveApps, Values: processNames})
		if err != nil {
			return err
		}
		if !proceed {
			return nil
		}

		if err := database.RemoveApps(name, processNames); err != nil {
			return err
		}

		active, err := database.IsBlockActive(name)
		if err != nil {
			return err
		}
		if active {
			detail, err := database.GetBlock(name)
			if err != nil {
				return err
			}

			if blockEmpty(detail) {
				if err := database.DeactivateBlock(name); err != nil {
					return err
				}
			}

			if err := enforce.ApplyFromDB(database); err != nil {
				return err
			}
		}

		fmt.Printf("Applications removed from block '%s' successfully.\n", name)
		return nil
	},
}

// --------------------------------------------------------------------------
// Subcommand: block list
// --------------------------------------------------------------------------

// blockListCmd lists every block registered in the database.
// Shows a formatted table with the block name, number of sites,
// number of apps and the creation date.
//
// Usage: kc9k block list
var blockListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all blocks",
	RunE: func(cmd *cobra.Command, args []string) error {
		database, err := openDB()
		if err != nil {
			return err
		}
		defer database.Close()

		// ListBlocks returns a slice (list) of blocks with counts.
		blocks, err := database.ListBlocks()
		if err != nil {
			return err
		}

		// If there are no registered blocks, show a friendly message.
		if len(blocks) == 0 {
			fmt.Println("No blocks registered.")
			return nil
		}

		// Print the table header.
		// %-20s = left-aligned string, 20 characters wide.
		// %-6s  = left-aligned string, 6 characters wide.
		// This format keeps the columns visually aligned.
		fmt.Printf("%-20s %-8s %-6s %s\n", "BLOCK", "ENTRIES", "APPS", "CREATED AT")

		// Iterate over each block and print a table row.
		for _, b := range blocks {
			// %-20s for the block name (left-aligned).
			// %-6d for the numbers (left-aligned, integer format).
			// %s for the creation date.
			fmt.Printf("%-20s %-8d %-6d %s\n", b.Name, b.EntryCount, b.AppCount, b.CreatedAt)
		}
		return nil
	},
}

// --------------------------------------------------------------------------
// Subcommand: block info
// --------------------------------------------------------------------------

// blockInfoCmd shows the full details of a specific block.
// Shows the name, creation date, activation status, and the lists
// of blocked sites and applications.
//
// Usage: kc9k block info social-media
var blockInfoCmd = &cobra.Command{
	Use:   "info [name]",
	Short: "Show details of a block",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		database, err := openDB()
		if err != nil {
			return err
		}
		defer database.Close()
		if err := revealBlock(database, name); err != nil { // §3.11
			return err
		}

		// GetBlock returns a pointer to a BlockDetail with all the information.
		block, err := database.GetBlock(name)
		if err != nil {
			return err
		}

		// Show the block's basic information.
		fmt.Printf("Block: %s\n", block.Name)
		fmt.Printf("Created at: %s\n", block.CreatedAt)

		// Status line: inactive, or active with any holds.
		if block.Active {
			status := "Active"
			if enforce.HasScheduleOrPlace(database, block.Name) {
				status += " (scheduled: enabled only in its windows or at its places)"
			}
			if block.Locked {
				status += fmt.Sprintf(" [Locked - %d characters]", block.LockChars)
			}
			trusted, err := database.TrustedNow(time.Now())
			if err != nil {
				return err
			}
			if block.LockedUntil > trusted {
				status += fmt.Sprintf(" [Timer-locked until %s]", time.Unix(block.LockedUntil, 0).Format("2006-01-02 15:04"))
			}
			fmt.Printf("Status: %s\n", status)
		} else {
			fmt.Printf("Status: Inactive\n")
		}

		// Show the website lists.
		for _, l := range block.Lists {
			fmt.Println()
			fmt.Println(describeList(l) + ":")
			if len(l.Entries) == 0 {
				fmt.Println("  (empty)")
			}
			for _, e := range l.Entries {
				fmt.Printf("  - %s\n", e)
			}
		}

		// Show the list of blocked applications.
		fmt.Println()
		if len(block.Apps) > 0 {
			fmt.Println("Blocked applications:")
			for _, app := range visibleApps(block.Apps) {
				fmt.Printf("  - %s\n", app)
			}
		} else {
			fmt.Println("Blocked applications: none")
		}

		// Show window-title keywords, if any.
		if len(block.Titles) > 0 {
			fmt.Println()
			fmt.Println("Window titles (apps showing them are closed):")
			for _, k := range block.Titles {
				fmt.Printf("  - %s\n", k)
			}
		}

		// Show schedules, if any.
		if schedules, err := database.ListSchedules(name); err == nil && len(schedules) > 0 {
			fmt.Println()
			fmt.Println("Schedules:")
			for _, s := range schedules {
				fmt.Printf("  [%d] %s\n", s.Num, s.Window())
			}
		}

		// Show queued changes, if any.
		if pending, err := database.ListPendingEdits(); err == nil {
			first := true
			for _, p := range pending {
				if p.BlockName != name {
					continue
				}
				if first {
					fmt.Println()
					fmt.Println("Pending changes (see 'kc9k pending'):")
					first = false
				}
				fmt.Printf("  [%d] %s (at %s)\n", p.Num, p.Edit, time.Unix(p.ApplyAt, 0).Format("2006-01-02 15:04"))
			}
		}
		return nil
	},
}

// --------------------------------------------------------------------------
// Subcommand: block remove
// --------------------------------------------------------------------------

// blockRemoveCmd removes a block by name.
// If the block is active, the database prevents the removal —
// the user must deactivate the block before removing it. Removal is also
// refused while a schedule window is open or about to open (see
// ensureEditable), since deleting the block deletes its schedules.
//
// Usage: kc9k block remove social-media
var blockRemoveCmd = &cobra.Command{
	Use:   "remove [name]",
	Short: "Remove a block",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		database, err := openDB()
		if err != nil {
			return err
		}
		defer database.Close()

		detail, err := database.GetBlock(name)
		if err != nil {
			return err
		}
		proceed, err := gateEdit(cmd, database, name, false, db.Edit{Action: db.EditRemoveBlock})
		if err != nil {
			return err
		}
		if !proceed {
			return nil
		}
		// An active block must be switched off first (R-LOCK-3; only the
		// user switches blocks on and off, §3.3).
		if detail.Active {
			return fmt.Errorf("block '%s' is on. Switch it off first ('kc9k stop %s')", name, name)
		}
		if err := database.RemoveBlock(name); err != nil {
			return err
		}
		// §4.3: a removed draft, or a removed block's draft, is forgotten.
		_ = database.SetSetting(settingDraftOf+name, "")
		if draftOf(database, draftName(name)) == name {
			_ = dropDraft(database, draftName(name))
		}
		if detail.Active {
			if err := enforce.ApplyFromDB(database); err != nil {
				return err
			}
		}

		fmt.Printf("Block '%s' removed successfully.\n", name)
		database.PartnerAlert(fmt.Sprintf("Block '%s' was deleted", name), "")
		return nil
	},
}

// --------------------------------------------------------------------------
// Command registration (init)
// --------------------------------------------------------------------------

// init() is a special Go function that runs automatically when the package
// is imported. We use it to register the subcommands in Cobra's command tree.
// Registration order doesn't matter — Cobra organizes everything internally.
//
// Resulting hierarchy:
//
//	kc9k (rootCmd)
//	└── block (blockCmd)
//	    ├── create   (blockCreateCmd)
//	    ├── add-site (blockAddSiteCmd)
//	    ├── remove-site (blockRemoveSiteCmd)
//	    ├── add-app  (blockAddAppCmd)
//	    ├── remove-app  (blockRemoveAppCmd)
//	    ├── list     (blockListCmd)
//	    ├── info     (blockInfoCmd)
//	    └── remove   (blockRemoveCmd)
func init() {
	// Add the "block" command as a child of the root command.
	rootCmd.AddCommand(blockCmd)

	// Flags for "block create".
	blockCreateCmd.Flags().Bool("allowlist", false, "Block every website except what you add to its Exceptions list")
	blockCreateCmd.Flags().String("preset", "", "Create it from a block preset (kc9k block-preset)")
	blockCreateCmd.Flags().Bool("no-action", false, "Its lists do nothing until an action is ticked")
	flagAliases(blockCreateCmd, map[string]string{"template": "preset"}) // §4.12

	// Add every subcommand as a child of "block".
	addNowFlag(blockRemoveAppCmd, blockRemoveCmd)

	blockCmd.AddCommand(blockCreateCmd)
	blockCmd.AddCommand(blockAddAppCmd)
	blockCmd.AddCommand(blockRemoveAppCmd)
	blockCmd.AddCommand(blockListCmd)
	blockCmd.AddCommand(blockInfoCmd)
	blockCmd.AddCommand(blockRemoveCmd)
}

// visibleApps leaves out the contents entries that go with full paths (see
// blocker.HashEntry): they are kept alongside, not shown.
func visibleApps(apps []string) []string {
	out := make([]string, 0, len(apps))
	for _, a := range apps {
		if !strings.HasPrefix(a, blocker.HashPrefix) {
			out = append(out, a)
		}
	}
	return out
}
