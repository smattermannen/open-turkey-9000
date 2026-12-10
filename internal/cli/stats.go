// stats.go — statistics: time spent on websites and apps.
package cli

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/smattermannen/kc9k/internal/db"
	"github.com/smattermannen/kc9k/internal/enforce"
	"github.com/spf13/cobra"
)

type statsOutput struct {
	Enabled bool          `json:"enabled"`
	Since   string        `json:"since"`
	Until   string        `json:"until"` // the last day included
	Rows    []db.UsageRow `json:"rows"`
	Users   []string      `json:"users"` // §4.9: users with statistics
	// The words both GUIs show (W60 (12), statswords.go), --top long.
	statsWords
}

var statsCmd = &cobra.Command{
	Use:   "stats [on|off|clear|private skip|count]",
	Short: "Show time spent on websites and apps, or turn statistics on or off",
	Long: `Statistics count the time each app is in the foreground and, in browsers
with the bundled extension, the time on each website. Time behind a locked
screen or after two minutes without input isn't counted. Everything stays on
this computer and is kept for a year.

  kc9k stats            totals for the last 7 days
  kc9k stats --days 30  totals for the last 30 days
  kc9k stats --from 2026-03-01 --to 2026-03-31   totals for March
  kc9k stats off        stop recording (on starts again)
  kc9k stats clear      delete all statistics
  kc9k stats private skip   leave private windows out (count: back in)`,
	ValidArgs: []string{"on", "off", "clear", "private"},
	Args:      cobra.MaximumNArgs(2),
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		if len(args) == 2 || (len(args) == 1 && args[0] == "private") {
			if args[0] != "private" {
				return fmt.Errorf("use on, off, clear or private skip|count")
			}
			if len(args) == 2 {
				if args[1] != "skip" && args[1] != "count" {
					return fmt.Errorf("use 'stats private skip' or 'stats private count'")
				}
				if err := database.SetSetting(enforce.SettingStatsPrivate, args[1]); err != nil {
					return err
				}
			}
			if v, _ := database.GetSetting(enforce.SettingStatsPrivate); v == "skip" {
				fmt.Println("Private windows are left out of statistics.")
			} else {
				fmt.Println("Private windows count in statistics.")
			}
			return nil
		}
		if len(args) == 1 {
			switch args[0] {
			case "on", "off":
				if err := database.SetSetting(enforce.SettingStats, args[0]); err != nil {
					return err
				}
				fmt.Printf("Statistics turned %s.\n", args[0])
				return nil
			case "clear":
				if err := database.ClearUsage(); err != nil {
					return err
				}
				fmt.Println("Statistics deleted.")
				return nil
			default:
				return fmt.Errorf("use on, off or clear")
			}
		}

		since, until, err := statsRange(cmd, time.Now())
		if err != nil {
			return err
		}
		var rows []db.UsageRow
		if who, _ := cmd.Flags().GetString("user"); who != "" {
			rows, err = database.UserUsageSince(since, who) // §4.9: one user's time
		} else {
			rows, err = database.UsageSince(since)
		}
		if err != nil {
			return err
		}
		if users, _ := cmd.Flags().GetBool("users"); users {
			list, err := database.UsageUsers()
			if err != nil {
				return err
			}
			if asJSON, _ := cmd.Flags().GetBool("json"); asJSON {
				data, _ := json.Marshal(list)
				fmt.Println(string(data))
				return nil
			}
			for _, u := range list {
				fmt.Println(u)
			}
			return nil
		}
		// §4.9: only names containing --search, only a block's sites and
		// apps (its contents: behind its block password, §3.11).
		search, _ := cmd.Flags().GetString("search")
		var keep func(kind, name string) bool
		if b, _ := cmd.Flags().GetString("block"); b != "" {
			if err := revealBlock(database, b); err != nil {
				return fmt.Errorf("the sites and apps of '%s' are behind its block password: %w", b, err)
			}
			if keep, err = statsBlockFilter(database, b); err != nil {
				return err
			}
		}
		kept := rows[:0:0]
		for _, r := range rows {
			if r.Day > until {
				continue
			}
			if search != "" && !strings.Contains(strings.ToLower(r.Name), strings.ToLower(search)) {
				continue
			}
			if keep != nil && !keep(r.Kind, r.Name) {
				continue
			}
			kept = append(kept, r)
		}
		rows = kept
		out := statsOutput{Enabled: enforce.StatsOn(database), Since: since, Until: until, Rows: rows}
		if out.Users, err = database.UsageUsers(); err != nil {
			return err
		}
		if asJSON, _ := cmd.Flags().GetBool("json"); asJSON {
			top, _ := cmd.Flags().GetInt("top")
			out.statsWords = wordStats(rows, since, until, top, enforce.Day(time.Now()))
			data, err := json.Marshal(out)
			if err != nil {
				return err
			}
			fmt.Println(string(data))
			return nil
		}

		if !out.Enabled {
			fmt.Println("Statistics are off ('kc9k stats on' to record).")
		}
		top, _ := cmd.Flags().GetInt("top")
		if until == enforce.Day(time.Now()) {
			fmt.Printf("Since %s:\n", since)
		} else {
			fmt.Printf("From %s to %s:\n", since, until)
		}
		for _, kind := range []struct{ key, title string }{{db.UsageSite, "Websites"}, {db.UsageApp, "Apps"},
			{db.UsageBlocked, "Times blocked (sites)"}, {db.UsageBlockedBlock, "Times blocked (blocks)"}} {
			totals := map[string]int64{}
			for _, r := range rows {
				if r.Kind != kind.key {
					continue
				}
				totals[r.Name] += r.Seconds
			}
			names := make([]string, 0, len(totals))
			for name := range totals {
				names = append(names, name)
			}
			sort.Slice(names, func(i, j int) bool {
				if totals[names[i]] != totals[names[j]] {
					return totals[names[i]] > totals[names[j]]
				}
				return names[i] < names[j]
			})
			fmt.Printf("\n%s:\n", kind.title)
			if len(names) == 0 {
				fmt.Println("  (nothing recorded)")
			}
			for i, name := range names {
				if i == top {
					fmt.Printf("  … and %d more\n", len(names)-top)
					break
				}
				if kind.key == db.UsageBlocked || kind.key == db.UsageBlockedBlock {
					fmt.Printf("  %-32s %d×\n", name, totals[name])
				} else {
					fmt.Printf("  %-32s %s\n", name, formatSpent(totals[name]))
				}
			}
		}
		return nil
	}),
}

// statsRange reads the time frame (§4.9 presets and custom): --days N back
// from today, or --from a date to --to (default today). Both days count.
func statsRange(cmd *cobra.Command, now time.Time) (since, until string, err error) {
	from, _ := cmd.Flags().GetString("from")
	to, _ := cmd.Flags().GetString("to")
	today := enforce.Day(now)
	if from == "" {
		if to != "" {
			return "", "", fmt.Errorf("--to goes with --from")
		}
		days, _ := cmd.Flags().GetInt("days")
		if days < 1 || days > enforce.StatsKeepDays {
			return "", "", fmt.Errorf("--days must be between 1 and %d", enforce.StatsKeepDays)
		}
		return enforce.Day(now.AddDate(0, 0, -(days - 1))), today, nil
	}
	if cmd.Flags().Changed("days") {
		return "", "", fmt.Errorf("give --days or --from, not both")
	}
	if to == "" {
		to = today
	}
	for _, day := range []string{from, to} {
		if _, err := time.ParseInLocation("2006-01-02", day, time.Local); err != nil {
			return "", "", fmt.Errorf("%q isn't a date like 2026-03-01", day)
		}
	}
	if from > to {
		return "", "", fmt.Errorf("--from %s is after --to %s", from, to)
	}
	return from, to, nil
}

func formatSpent(seconds int64) string {
	d := time.Duration(seconds) * time.Second
	if d < time.Minute {
		return fmt.Sprintf("%ds", seconds)
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm", int(d.Minutes()))
	}
	return fmt.Sprintf("%dh %02dm", int(d.Hours()), int(d.Minutes())%60)
}

func init() {
	statsCmd.Flags().Int("days", 7, "How many days back to include, today counted")
	statsCmd.Flags().String("from", "", "First day to include (YYYY-MM-DD; statistics are kept a year)")
	statsCmd.Flags().String("to", "", "Last day to include, with --from (YYYY-MM-DD; default today)")
	statsCmd.Flags().Bool("json", false, "Print the rows as JSON (for the graphical interface)")
	statsCmd.Flags().String("user", "", "Only this user's time on websites and apps (times blocked are counted for all)")
	statsCmd.Flags().Bool("users", false, "List the users with statistics")
	statsCmd.Flags().Int("top", 15, "Show this many of each (e.g. 5 or 10; with --json, the top lists' length)")
	statsCmd.Flags().String("search", "", "Only names containing this text")
	statsCmd.Flags().String("block", "", "Only the sites and apps of this block")
	rootCmd.AddCommand(statsCmd)
}

// statsBlockFilter keeps the rows that belong to a block: its apps, the
// sites its lists name (and their subdomains), and its own blocked count.
func statsBlockFilter(database *db.DB, name string) (func(kind, row string) bool, error) {
	detail, err := database.GetBlock(name)
	if err != nil {
		return nil, err
	}
	apps := map[string]bool{}
	for _, a := range detail.Apps {
		apps[a] = true
	}
	var sites []string
	for _, l := range detail.Lists.Blacklists() {
		for _, e := range l.Addresses() {
			e = strings.TrimPrefix(strings.TrimPrefix(strings.ToLower(e), "*."), "www.")
			if i := strings.IndexAny(e, "/*"); i >= 0 {
				e = e[:i]
			}
			if e != "" {
				sites = append(sites, e)
			}
		}
	}
	return func(kind, row string) bool {
		switch kind {
		case db.UsageApp:
			return apps[row]
		case db.UsageBlockedBlock:
			return row == name
		}
		for _, s := range sites {
			if row == s || strings.HasSuffix(row, "."+s) {
				return true
			}
		}
		return false
	}, nil
}
