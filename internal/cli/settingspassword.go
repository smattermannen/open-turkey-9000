// settingspassword.go — a password that guards KC9K's settings.
//
// kc9k runs as root without a password through sudo, so anything running as
// you could use it: loosen a block, or lock you out for a year with no-escape.
// With a settings password set, these ask for it:
//
//   - every loosening edit (anything gateEdit or ensureEditable sees as not
//     strengthening), stop and unlock;
//   - if the user chose so (kc9k password locks on), anything that creates a
//     lock: start with a lock, browser settings with a lock, schedules,
//     quotas, Frozen Chicken, monk mode (requireLockPassword, R-WEAK-1);
//   - browser options turned off or unlocked, strict mode, no-escape, and
//     uninstalling;
//   - changing or removing the password itself.
//
// Everything else stays free: reading the state, starting a block without a
// lock, adding sites and apps, opening a quota session.
//
//	kc9k password set       # asks for the current one first, if set
//	kc9k password remove
package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/smattermannen/kc9k/internal/db"
	"github.com/spf13/cobra"
)

// SettingSettingsPassword holds the password's salted hash.
const SettingSettingsPassword = db.SettingsPasswordSetting

// SettingPasswordForLocks is "on" when the user chose to need the settings
// password for setting a lock too (§3.11, R-WEAK-1). Off by default.
const SettingPasswordForLocks = "settings.password.locks"

// settingsPasswordChecked remembers, within one command, that the password
// was given, so a command with several protected steps asks only once.
var settingsPasswordChecked bool

func settingsPasswordSet(database *db.DB) (bool, error) {
	hash, err := database.GetSetting(SettingSettingsPassword)
	return hash != "", err
}

// requireSettingsPassword asks for the settings password, if one is set,
// and fails unless it is given correctly. It reads one line from standard
// input (hidden on a terminal), before any other password the command reads.
func requireSettingsPassword(database *db.DB) error {
	if settingsPasswordChecked {
		return nil
	}
	hash, err := database.GetSetting(SettingSettingsPassword)
	if err != nil || hash == "" {
		return err
	}
	password := givenSettingsPassword
	if password == "" {
		if password, err = readPasswordStdin("Settings password"); err != nil {
			return fmt.Errorf("this change needs the settings password")
		}
	}
	if !db.CheckPassword(hash, password) {
		time.Sleep(time.Second) // slow down guessing
		return fmt.Errorf("wrong settings password")
	}
	settingsPasswordChecked = true
	return nil
}

// givenSettingsPassword is the settings password the GUI gave ahead of the
// other passwords (--settings-line), read whether the command needs it or
// not: otherwise a command that doesn't need it would take it for the next
// password it reads (a password lock's, say).
var givenSettingsPassword string

// readSettingsLine reads the line --settings-line announces, after the
// access passwords.
func readSettingsLine(cmd *cobra.Command) {
	if on, _ := cmd.Root().PersistentFlags().GetBool("settings-line"); !on || givenSettingsPassword != "" {
		return
	}
	readAccessLines(cmd)
	line, _ := stdinLines.ReadString('\n')
	givenSettingsPassword = strings.TrimRight(line, "\r\n")
}

// requireLockPassword asks for the settings password before a lock is set,
// only when the user chose that (kc9k password locks on): a lock is a
// strengthening, which is otherwise free (R-WEAK-1).
func requireLockPassword(database *db.DB) error {
	v, err := database.GetSetting(SettingPasswordForLocks)
	if err != nil || v != "on" {
		return err
	}
	return requireSettingsPassword(database)
}

var passwordCmd = &cobra.Command{
	Use:   "password",
	Short: "Set or remove the settings password",
	Long: `A settings password guards KC9K against anything running as you: weakening a
block, stopping or unlocking it, turning browser settings off, strict mode,
no-escape and uninstalling all ask for it. Starting a block without a lock,
adding sites or apps, and reading the state don't.

Setting a lock asks for it only if you choose so ('kc9k password locks on'),
so that nobody else can lock you out.

Give it to someone else to keep, and they decide when your blocks may weaken.
Passwords are read from standard input (hidden on a terminal), the current
one first.

If it's lost: boot the recovery entry of the boot menu and run, as root,
'kc9k-bin recover' (not while no-escape is on).`,
}

var passwordSetCmd = &cobra.Command{
	Use:   "set",
	Short: "Set or change the settings password",
	Args:  cobra.NoArgs,
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		if err := requireSettingsPassword(database); err != nil {
			return err
		}
		held, _ := cmd.Flags().GetBool("partner-holds")
		var password string
		var err error
		if held { // §4.15: made up here, only the partners get it
			password, err = partnerHeldPassword(database, "settings")
		} else {
			password, err = readPasswordStdin("New settings password")
		}
		if err != nil {
			return err
		}
		if len(password) < 4 {
			return fmt.Errorf("use at least 4 characters")
		}
		if isTerminalInput() && !held {
			again, err := readPasswordStdin("Repeat it")
			if err != nil {
				return err
			}
			if again != password {
				return fmt.Errorf("the two passwords differ; nothing changed")
			}
		}
		hash, err := db.HashPassword(password)
		if err != nil {
			return err
		}
		if err := database.SetSetting(SettingSettingsPassword, hash); err != nil {
			return err
		}
		fmt.Println("Settings password set.")
		return nil
	}),
}

var passwordRemoveCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove the settings password",
	Args:  cobra.NoArgs,
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		set, err := settingsPasswordSet(database)
		if err != nil {
			return err
		}
		if !set {
			return fmt.Errorf("no settings password is set")
		}
		if err := requireSettingsPassword(database); err != nil {
			return err
		}
		if err := refuseSettingWeakening(database, "the settings password"); err != nil {
			return err
		}
		if err := database.SetSetting(SettingSettingsPassword, ""); err != nil {
			return err
		}
		fmt.Println("Settings password removed.")
		return nil
	}),
}

var passwordLocksCmd = &cobra.Command{
	Use:       "locks [on|off]",
	Short:     "Choose whether setting a lock needs the settings password",
	ValidArgs: []string{"on", "off"},
	Args:      cobra.MaximumNArgs(1),
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		cur, err := database.GetSetting(SettingPasswordForLocks)
		if err != nil {
			return err
		}
		if len(args) == 0 {
			if cur != "on" {
				cur = "off"
			}
			fmt.Printf("Setting a lock needs the settings password: %s\n", cur)
			return nil
		}
		switch args[0] {
		case "on":
			set, err := settingsPasswordSet(database)
			if err != nil {
				return err
			}
			if !set {
				return fmt.Errorf("set a settings password first: kc9k password set")
			}
		case "off":
			if cur == "on" {
				if err := requireSettingsPassword(database); err != nil {
					return err
				}
				if err := refuseSettingWeakening(database, "the settings password for locks"); err != nil {
					return err
				}
			}
		default:
			return fmt.Errorf("use 'on' or 'off'")
		}
		if err := database.SetSetting(SettingPasswordForLocks, args[0]); err != nil {
			return err
		}
		fmt.Printf("Setting a lock needs the settings password: %s\n", args[0])
		return nil
	}),
}

func init() {
	passwordSetCmd.Flags().Bool("partner-holds", false, "KC9K makes the password up and sends it only to your accountability partners (§4.15); you never see it")
	passwordCmd.AddCommand(passwordSetCmd, passwordRemoveCmd, passwordLocksCmd)
	rootCmd.AddCommand(passwordCmd)
}
