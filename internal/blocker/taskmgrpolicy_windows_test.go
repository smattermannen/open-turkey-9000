package blocker

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakePolicies stands in for people's hives (W60 (8)): SID -> value.
type fakePolicies struct {
	values   map[string]map[string]*uint32
	signedIn []string
	loaded   []string
	failLoad bool
}

func (f *fakePolicies) sid(hive string) string { return strings.TrimPrefix(hive, "kc9k-") }

func useFakePolicies(t *testing.T, f *fakePolicies) {
	t.Helper()
	oldPath, oldP, oldR, oldW, oldL, oldName := taskMgrPath, signedInPeople, readUserPolicy, writeUserPolicy, loadPersonHive, sidName
	t.Cleanup(func() {
		taskMgrPath, signedInPeople, readUserPolicy, writeUserPolicy, loadPersonHive, sidName = oldPath, oldP, oldR, oldW, oldL, oldName
	})
	taskMgrPath = filepath.Join(t.TempDir(), "task-manager-policies.json")
	signedInPeople = func() ([]string, error) { return append([]string(nil), f.signedIn...), nil }
	readUserPolicy = func(hive, name string) (*uint32, error) {
		if v := f.values[f.sid(hive)][name]; v != nil {
			c := *v
			return &c, nil
		}
		return nil, nil
	}
	writeUserPolicy = func(hive, name string, v *uint32) error {
		sid := f.sid(hive)
		if f.values[sid] == nil {
			f.values[sid] = map[string]*uint32{}
		}
		if v == nil {
			delete(f.values[sid], name)
		} else {
			c := *v
			f.values[sid][name] = &c
		}
		return nil
	}
	loadPersonHive = func(sid string) (string, func(), error) {
		if f.failLoad {
			return "", nil, errors.New("in use")
		}
		f.loaded = append(f.loaded, sid)
		return "kc9k-" + sid, func() {}, nil
	}
	sidName = func(sid string) string { return sid }
}

func u32(v uint32) *uint32 { return &v }

func (f *fakePolicies) get(sid, name string) string {
	if v := f.values[sid][name]; v != nil {
		return string(rune('0' + *v))
	}
	return "none"
}

const (
	annSID = "S-1-5-21-1-2-3-1001"
	bobSID = "S-1-5-21-1-2-3-1002"
)

// TestWinTaskManagerPolicies: while on, each signed-in person gets both
// policies; one taken out is set again and counted; one already set (by
// an administrator) is left and kept after; off puts back exactly what was
// there; a person who signed out meanwhile gets theirs at the next sign-in.
func TestWinTaskManagerPolicies(t *testing.T) {
	f := &fakePolicies{values: map[string]map[string]*uint32{
		annSID: {"DisableRegistryTools": u32(1)},
		bobSID: {"DisableTaskMgr": u32(0)},
	}, signedIn: []string{annSID, bobSID}}
	useFakePolicies(t, f)

	fixed, err := syncTaskMgr(true)
	if err != nil || len(fixed) != 0 {
		t.Fatalf("first pass: fixed %v, err %v", fixed, err)
	}
	for _, sid := range []string{annSID, bobSID} {
		for _, name := range taskMgrPolicies {
			if got := f.get(sid, name); got != "1" {
				t.Errorf("%s %s = %s, want 1", sid, name, got)
			}
		}
	}
	if fixed, err := syncTaskMgr(true); err != nil || len(fixed) != 0 {
		t.Fatalf("nothing changed: fixed %v, err %v", fixed, err)
	}

	delete(f.values[annSID], "DisableTaskMgr")
	f.values[bobSID]["DisableRegistryTools"] = u32(0)
	fixed, err = syncTaskMgr(true)
	if err != nil || len(fixed) != 2 {
		t.Fatalf("taken out during a lock: fixed %v, err %v", fixed, err)
	}
	if f.get(annSID, "DisableTaskMgr") != "1" || f.get(bobSID, "DisableRegistryTools") != "1" {
		t.Errorf("not set again: %v", f.values)
	}

	f.signedIn = []string{annSID} // Bob signed out
	if _, err := syncTaskMgr(false); err != nil {
		t.Fatal(err)
	}
	if f.get(annSID, "DisableTaskMgr") != "none" || f.get(annSID, "DisableRegistryTools") != "1" {
		t.Errorf("Ann after: %v", f.values[annSID])
	}
	if f.get(bobSID, "DisableTaskMgr") != "1" {
		t.Errorf("Bob's hive changed while signed out")
	}
	if _, err := os.Stat(taskMgrPath); err != nil {
		t.Fatalf("Bob's values forgotten: %v", err)
	}

	f.signedIn = []string{annSID, bobSID}
	if _, err := syncTaskMgr(false); err != nil {
		t.Fatal(err)
	}
	if f.get(bobSID, "DisableTaskMgr") != "0" || f.get(bobSID, "DisableRegistryTools") != "none" {
		t.Errorf("Bob after: %v", f.values[bobSID])
	}
	if _, err := os.Stat(taskMgrPath); !os.IsNotExist(err) {
		t.Errorf("state left: %v", err)
	}
	if fixed, err := syncTaskMgr(false); err != nil || len(fixed) != 0 {
		t.Errorf("off again: %v, %v", fixed, err)
	}
}

// TestWinTaskManagerPoliciesUninstall: uninstall puts back a signed-out
// person's values in their hive file; one that can't be loaded is kept for
// a later try and reported.
func TestWinTaskManagerPoliciesUninstall(t *testing.T) {
	f := &fakePolicies{values: map[string]map[string]*uint32{}, signedIn: []string{annSID, bobSID}}
	useFakePolicies(t, f)
	if _, err := syncTaskMgr(true); err != nil {
		t.Fatal(err)
	}
	f.signedIn = []string{annSID}

	f.failLoad = true
	if err := removeTaskMgr(); err == nil {
		t.Fatal("a hive that can't be loaded must be reported")
	}
	if f.get(annSID, "DisableTaskMgr") != "none" {
		t.Errorf("Ann's not put back: %v", f.values[annSID])
	}
	f.failLoad = false
	if err := removeTaskMgr(); err != nil {
		t.Fatal(err)
	}
	if len(f.loaded) != 1 || f.loaded[0] != bobSID {
		t.Errorf("hive files loaded: %v", f.loaded)
	}
	for _, name := range taskMgrPolicies {
		if f.get(bobSID, name) != "none" {
			t.Errorf("Bob's %s = %s after uninstall", name, f.get(bobSID, name))
		}
	}
	if _, err := os.Stat(taskMgrPath); !os.IsNotExist(err) {
		t.Errorf("state left: %v", err)
	}
}

// TestWinSignedInPeople reads HKEY_USERS for real: the test's own account
// is a person only if it is S-1-5-21-*; none is a _Classes key.
func TestWinSignedInPeople(t *testing.T) {
	sids, err := signedInPeople()
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range sids {
		if !strings.HasPrefix(s, "S-1-5-21-") || strings.HasSuffix(s, "_Classes") {
			t.Errorf("not a person's hive: %s", s)
		}
	}
	t.Logf("signed in: %v", sids)
}
