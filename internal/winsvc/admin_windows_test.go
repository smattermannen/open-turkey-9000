package winsvc

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/smattermannen/kc9k/internal/platform"
)

// TestWinPipeAdminSIDs: Administrators in a token makes its caller an
// administrator; so does an account or group strict mode took out of it
// (W60 (1)), read from its state file.
func TestWinPipeAdminSIDs(t *testing.T) {
	old := platform.StrictAdminsPath
	t.Cleanup(func() { platform.StrictAdminsPath = old })
	platform.StrictAdminsPath = filepath.Join(t.TempDir(), "strict-admins.json")
	you, group, other := "S-1-5-21-1-2-3-1001", "S-1-5-21-1-2-3-1010", "S-1-5-21-1-2-3-1002"

	if len(platform.ReadStrictAdmins().Taken) != 0 {
		t.Fatal("no state file must take no one")
	}
	if !adminSIDs([]string{you, "S-1-5-32-545", administratorsSID}, nil) {
		t.Error("a token with Administrators is an administrator's")
	}
	if adminSIDs([]string{you, "S-1-5-32-545"}, nil) {
		t.Error("a token without Administrators, strict mode off, is not")
	}

	if err := os.WriteFile(platform.StrictAdminsPath, []byte(`{"taken":["`+you+`","`+group+`"]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	taken := platform.ReadStrictAdmins().Taken
	if len(taken) != 2 {
		t.Fatalf("taken = %v", taken)
	}
	if !adminSIDs([]string{you, "S-1-5-32-545"}, taken) {
		t.Error("an account strict mode took out must still run kc9k")
	}
	if !adminSIDs([]string{other, group}, taken) {
		t.Error("a member of a group strict mode took out must still run kc9k")
	}
	if adminSIDs([]string{other, "S-1-5-32-545"}, taken) {
		t.Error("an account strict mode never took must not run kc9k")
	}
}
