//go:build devmaster

package cli

import (
	"testing"
	"time"
)

// The escape hatch makes every block inactive, a locked one too, and lifts
// the device locks, without asking anything.
func TestEscapeHatchLiftsEverything(t *testing.T) {
	notTerminal(t)
	d := testDB(t)
	mustRun(t, "block", "create", "a")
	mustRun(t, "block", "create", "b")
	if err := d.ActivateBlock("a", true, 0, 0, false); err != nil { // text-locked
		t.Fatal(err)
	}
	if err := d.ActivateBlock("b", false, 0, time.Now().Add(time.Hour).Unix(), false); err != nil { // timer-locked
		t.Fatal(err)
	}
	if err := d.SetFreeze(time.Now().Add(time.Hour).Unix(), "lock"); err != nil {
		t.Fatal(err)
	}
	if err := d.SetSetting("strict", "on"); err != nil {
		t.Fatal(err)
	}
	mustRun(t, "escape-hatch")
	active, err := d.GetActiveBlocks()
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 0 {
		t.Errorf("%d blocks still active", len(active))
	}
	if until, _ := d.FreezeUntil(); until > time.Now().Unix() {
		t.Error("Frozen Chicken still on")
	}
	if v, _ := d.GetSetting("strict"); v == "on" {
		t.Error("strict mode still on")
	}
	if !escapeHatchBuilt {
		t.Error("a devmaster build doesn't say it has the escape hatch")
	}
}
