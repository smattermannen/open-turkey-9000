// blockwhy.go — kc9k block why B [on|off]: whether the block page may say
// why a page of this block was taken away (§4.10 Blocked page): the block,
// its list, the kind of entry and what was found. It shows or hides
// information only: never a weakening.
package cli

import (
	"fmt"

	"github.com/smattermannen/kc9k/internal/db"
	"github.com/smattermannen/kc9k/internal/enforce"
	"github.com/spf13/cobra"
)

var blockWhyCmd = &cobra.Command{
	Use:   "why [block] [on|off]",
	Short: "Whether the block page may say why this block took a page away",
	Args:  cobra.RangeArgs(1, 2),
	RunE: withDB(func(cmd *cobra.Command, database *db.DB, args []string) error {
		name := args[0]
		if len(args) == 1 {
			on, err := database.SeeWhy(name)
			if err != nil {
				return err
			}
			fmt.Printf("See why on the block page of '%s': %s\n", name, onOff(on))
			return nil
		}
		on := args[1] == "on"
		if !on && args[1] != "off" {
			return fmt.Errorf("use on or off")
		}
		if err := database.SetSeeWhy(name, on); err != nil {
			return err
		}
		if err := enforce.ApplyFromDB(database); err != nil {
			return err
		}
		fmt.Printf("See why on the block page of '%s': %s\n", name, onOff(on))
		return nil
	}),
}

func init() {
	blockCmd.AddCommand(blockWhyCmd)
}
