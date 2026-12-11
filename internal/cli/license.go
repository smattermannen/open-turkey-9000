// license.go — `kc9k license`: the license key (SPEC §4.17). Windows only
// for now; Linux needs none.
//
//	kc9k license              # what this computer's license gives
//	kc9k license activate     # reads a key on standard input
//	kc9k license activate KEY
//
// A key only ever lets extras be switched on; a missing or ended one never
// switches anything off or weakens it (§4.17, principle 2). The key is
// device-specific: never in a project or synced (§4.14).
package cli

import (
	"errors"
	"fmt"
	"runtime"
	"strings"

	"github.com/smattermannen/kc9k/internal/db"
	"github.com/smattermannen/kc9k/internal/license"
	"github.com/spf13/cobra"
)

// settingLicenseKey holds the key as entered; it is checked again each
// time it is read, so a key a newer build withdraws stops counting.
const settingLicenseKey = "license_key"

// licenseApplies: Windows needs a license key for the paid extras; Linux
// none for now (§4.17). A variable so tests on Linux can try Windows'.
var licenseApplies = runtime.GOOS == "windows"

const (
	wordsLinuxFree = "Linux needs no license key: everything here is free."
	wordsNoKey     = "No license key: the free core. A license key adds the paid extras."
)

// licenseState says what this computer's license gives: the key when one
// counts, and in words.
func licenseState(database *db.DB) (*license.Key, string) {
	if !licenseApplies {
		return nil, wordsLinuxFree
	}
	text, _ := database.GetSetting(settingLicenseKey)
	if text == "" {
		return nil, wordsNoKey
	}
	key, err := license.Check(text)
	if err != nil {
		return nil, "The license key entered doesn't count: " + err.Error() + "."
	}
	return &key, key.Words()
}

var licenseCmd = &cobra.Command{
	Use:   "license",
	Short: "Show this computer's license key",
	Long: `Killer Chicken 9000's core is free. A license key adds the paid extras on
Windows; Linux needs none. The key is checked on this computer: nothing is
sent anywhere. A missing or ended key never switches anything off.`,
	Args: cobra.NoArgs,
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		_, words := licenseState(database)
		fmt.Println(words)
		return nil
	}),
}

var licenseActivateCmd = &cobra.Command{
	Use:   "activate [KEY]",
	Short: "Enter a license key (read from standard input without KEY)",
	Long: `Enters a license key, replacing any key entered before. Without KEY the key
is read from standard input (one line), so it doesn't show among the
computer's running programs.`,
	Args: cobra.MaximumNArgs(1),
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		if !licenseApplies {
			return errors.New(wordsLinuxFree)
		}
		var text string
		if len(args) == 1 {
			text = args[0]
		} else {
			line, err := stdinLines.ReadString('\n')
			if err != nil && line == "" {
				return errors.New("no license key given: give it as KEY or on standard input")
			}
			text = line
		}
		text = strings.TrimSpace(text)
		key, err := license.Check(text)
		if err != nil {
			return err
		}
		if err := database.SetSetting(settingLicenseKey, text); err != nil {
			return err
		}
		fmt.Println("License key entered. " + key.Words())
		return nil
	}),
}

func init() {
	licenseCmd.AddCommand(licenseActivateCmd)
	rootCmd.AddCommand(licenseCmd)
	// Reading or entering the key decides nothing about blocks (§4.17).
	accessExempt = append(accessExempt, "license")
}
