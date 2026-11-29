//go:build !devmaster

package cli

import "testing"

// A release build has no escape hatch and no master password: not hidden,
// not there at all.
func TestReleaseBuildHasNoEscapeHatch(t *testing.T) {
	if escapeHatchBuilt {
		t.Fatal("a release build says it has the escape hatch")
	}
	for _, c := range rootCmd.Commands() {
		switch c.Name() {
		case "escape-hatch", "master", "master-set":
			t.Errorf("a release build has the %q command", c.Name())
		}
	}
}
