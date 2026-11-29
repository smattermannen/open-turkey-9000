//go:build devmaster

// escapehatch.go — the escape hatch: testing builds only (TAGS=devmaster), so
// a release build has no such command at all (escapehatch_release_test.go).
// One click in the GUI runs it: every lock lifted, every block inactive.
package cli

import (
	"fmt"
	"os"

	"github.com/smattermannen/kc9k/internal/blocker"
	"github.com/smattermannen/kc9k/internal/db"
	"github.com/smattermannen/kc9k/internal/enforce"
	"github.com/spf13/cobra"
)

var escapeHatchCmd = &cobra.Command{
	Use:   "escape-hatch",
	Short: "Testing builds only: lift every lock and make every block inactive",
	Args:  cobra.NoArgs,
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		if err := liftEverything(database); err != nil {
			return err
		}
		fmt.Println("Escape hatch: every block is inactive and every lock is lifted.")
		return nil
	}),
}

// liftDevice undoes strict mode's, no-escape's and the program rules'
// changes to the computer; tests replace it.
var liftDevice = func(database *db.DB) error {
	if err := blocker.RemoveLockdown(); err != nil {
		return err
	}
	if err := blocker.RemoveNoexec(enforce.ExemptFolders(database)...); err != nil {
		return err
	}
	if err := blocker.RemoveBootLock(); err != nil {
		fmt.Fprintf(os.Stderr, "warning: boot lock: %v\n", err)
	}
	return nil
}

// liftEverything makes every block inactive (their locks go with them) and
// lifts every other lock: allowances, setting locks, Frozen Chicken and its
// schedules, monk mode, strict mode, no-escape. The settings password stays.
func liftEverything(database *db.DB) error {
	quotas, err := database.QuotaBlocks()
	if err != nil {
		return err
	}
	for _, name := range quotas {
		if err := database.DeleteQuota(name); err != nil {
			return err
		}
	}
	active, err := database.GetActiveBlocks()
	if err != nil {
		return err
	}
	for _, b := range active {
		if err := database.DeactivateBlock(b.BlockName); err != nil {
			return err
		}
	}
	locks, err := database.SettingLocks()
	if err != nil {
		return err
	}
	for _, l := range locks {
		if err := database.ClearSettingLock(l.Name); err != nil {
			return err
		}
	}
	freezeSchedules, err := database.ListFreezeSchedules()
	if err != nil {
		return err
	}
	for _, s := range freezeSchedules {
		if err := database.RemoveFreezeSchedule(s.ID); err != nil {
			return err
		}
	}
	if err := database.SetFreeze(0, "lock"); err != nil {
		return err
	}
	// Monk mode too; the daemon's next cycle restores the network.
	if err := database.SetMonkUntil(0); err != nil {
		return err
	}
	if err := database.SetSetting(enforce.SettingStrict, "off"); err != nil {
		return err
	}
	if err := database.SetSetting(enforce.SettingNoEscape, "off"); err != nil {
		return err
	}
	if os.Getenv("KC9K_DB") == "" {
		if err := liftDevice(database); err != nil {
			return err
		}
	}
	return enforce.ApplyFromDB(database)
}

func init() {
	escapeHatchBuilt = true
	rootCmd.AddCommand(escapeHatchCmd)
}
