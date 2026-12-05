package blocker

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/smattermannen/kc9k/internal/platform"
	"github.com/smattermannen/kc9k/internal/winapi"
)

// fakeAdmins stands in for the Administrators group, the built-in
// Administrator and the sessions (W60 (1)).
type fakeAdmins struct {
	members   []string
	adminOff  bool
	readFails bool
	sessions  []session
	signedOut []uint32
	told      int
	now       time.Time
}

const builtinSID = "S-1-5-21-1-2-3-500"

func useFakeAdmins(t *testing.T, f *fakeAdmins) {
	t.Helper()
	oldPath := platform.StrictAdminsPath
	oldM, oldSet, oldB, oldDis := adminMembers, setAdminMember, builtinAdmin, setAccountDisabled
	oldS, oldOut, oldTell, oldNow, oldName := strictSessions, signOutSession, announceSignOut, strictNow, sidName
	t.Cleanup(func() {
		platform.StrictAdminsPath = oldPath
		adminMembers, setAdminMember, builtinAdmin, setAccountDisabled = oldM, oldSet, oldB, oldDis
		strictSessions, signOutSession, announceSignOut, strictNow, sidName = oldS, oldOut, oldTell, oldNow, oldName
	})
	platform.StrictAdminsPath = filepath.Join(t.TempDir(), "strict-admins.json")
	adminMembers = func() ([]string, error) {
		if f.readFails {
			return nil, errors.New("NetLocalGroupGetMembers: access denied")
		}
		return append([]string(nil), f.members...), nil
	}
	setAdminMember = func(sid string, add bool) error {
		i := slices.Index(f.members, sid)
		if add && i < 0 {
			f.members = append(f.members, sid)
		}
		if !add && i >= 0 {
			f.members = slices.Delete(f.members, i, i+1)
		}
		return nil
	}
	builtinAdmin = func() (winapi.Account, string, error) {
		return winapi.Account{Name: "Administrator", RID: 500, Disabled: f.adminOff}, builtinSID, nil
	}
	setAccountDisabled = func(name string, disabled bool) error {
		if name != "Administrator" {
			t.Errorf("account %s turned on/off", name)
		}
		f.adminOff = disabled
		return nil
	}
	strictSessions = func() []session { return append([]session(nil), f.sessions...) }
	signOutSession = func(id uint32) error { f.signedOut = append(f.signedOut, id); return nil }
	announceSignOut = func(string) { f.told++ }
	strictNow = func() time.Time { return f.now }
	sidName = func(sid string) string { return sid }
}

// W60 (1): everyone leaves Administrators, the built-in Administrator goes
// off, those signed in at the start are signed out once, 60 s after being
// told; all is put back after.
func TestWinStrictNoAdministrators(t *testing.T) {
	me, you := "S-1-5-21-1-2-3-1001", "S-1-5-21-1-2-3-1002"
	f := &fakeAdmins{members: []string{builtinSID, me, you}, sessions: []session{{1, "me"}, {2, "you"}}, now: time.Unix(1000, 0)}
	useFakeAdmins(t, f)
	fixed, err := applyNoAdmins()
	if err != nil || len(fixed) != 0 {
		t.Fatalf("first pass: %v %v", fixed, err)
	}
	if !slices.Equal(f.members, []string{builtinSID}) || !f.adminOff {
		t.Fatalf("members %v, built-in off %v", f.members, f.adminOff)
	}
	if f.told != 1 || len(f.signedOut) != 0 {
		t.Fatalf("told %d, signed out %v before the 60 s", f.told, f.signedOut)
	}
	// 59 s on: nobody signed out yet. 60 s on: those still there.
	f.now = time.Unix(1059, 0)
	applyNoAdmins()
	if len(f.signedOut) != 0 {
		t.Fatalf("signed out early: %v", f.signedOut)
	}
	f.sessions = []session{{1, "me"}, {3, "late"}} // you left; late signed in without the group
	f.now = time.Unix(1060, 0)
	applyNoAdmins()
	f.now = time.Unix(2000, 0)
	applyNoAdmins()
	if !slices.Equal(f.signedOut, []uint32{1}) || f.told != 1 {
		t.Fatalf("signed out %v (want once, session 1), told %d", f.signedOut, f.told)
	}
	// Put back by hand meanwhile: taken out again, counted.
	f.members = append(f.members, you)
	f.adminOff = false
	fixed, _ = applyNoAdmins()
	if len(fixed) != 2 || slices.Contains(f.members, you) || !f.adminOff {
		t.Fatalf("repairs %v, members %v, built-in off %v", fixed, f.members, f.adminOff)
	}
	if err := removeNoAdmins(); err != nil {
		t.Fatal(err)
	}
	slices.Sort(f.members)
	want := []string{builtinSID, me, you}
	slices.Sort(want)
	if !slices.Equal(f.members, want) || f.adminOff {
		t.Fatalf("after: members %v, built-in off %v", f.members, f.adminOff)
	}
	if LockdownInstalled() && !legacyStrictLeft() {
		t.Error("state left after strict mode ended")
	}
}

// W60 (1), W58: a failed read of the group changes nothing; a built-in
// Administrator off at the start stays off after.
func TestWinStrictNoAdministratorsReadFails(t *testing.T) {
	f := &fakeAdmins{members: []string{builtinSID, "S-1-5-21-1-2-3-1001"}, readFails: true, adminOff: true, now: time.Unix(1000, 0)}
	useFakeAdmins(t, f)
	if _, err := applyNoAdmins(); err == nil || !strings.Contains(err.Error(), "access denied") {
		t.Fatalf("a failed read: %v", err)
	}
	if len(f.members) != 2 {
		t.Fatalf("members changed on a failed read: %v", f.members)
	}
	f.readFails = false
	applyNoAdmins()
	if err := removeNoAdmins(); err != nil {
		t.Fatal(err)
	}
	if !f.adminOff || len(f.members) != 2 {
		t.Fatalf("after: built-in off %v (want still off), members %v", f.adminOff, f.members)
	}
}
