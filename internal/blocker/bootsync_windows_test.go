package blocker

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// fakeBoot stands in for reagentc, bcdedit and the BCD store (W60 (6)).
type fakeBoot struct {
	v        bootValues
	sets     []string
	failSet  string
	readFail bool
}

func useFakeBoot(t *testing.T, f *fakeBoot) {
	t.Helper()
	dir := t.TempDir()
	oldR, oldS := readBoot, setBoot
	oldP, oldL, oldG := bootStatePath, oldBootLockPath, oldRecoveryGuardPath
	t.Cleanup(func() {
		readBoot, setBoot = oldR, oldS
		bootStatePath, oldBootLockPath, oldRecoveryGuardPath = oldP, oldL, oldG
	})
	bootStatePath = filepath.Join(dir, "boot.json")
	oldBootLockPath = filepath.Join(dir, "bootlock.json")
	oldRecoveryGuardPath = filepath.Join(dir, "recovery-guard.json")
	readBoot = func() (bootValues, error) {
		if f.readFail {
			return nil, errors.New("BCD store unreadable")
		}
		out := bootValues{}
		for k, v := range f.v {
			if v != nil {
				out[k] = num(*v)
			} else {
				out[k] = nil
			}
		}
		return out, nil
	}
	setBoot = func(name string, value *uint64) error {
		if name == f.failSet {
			return errors.New("bcdedit failed")
		}
		f.sets = append(f.sets, name)
		if value == nil {
			f.v[name] = nil
		} else {
			f.v[name] = num(*value)
		}
		return nil
	}
}

// A computer as Windows ships: the recovery environment on, recoveryenabled
// and bootstatuspolicy not set, the boot menu standard and not shown
// (displaybootmenu not set).
func shippedBoot() bootValues {
	return bootValues{"recovery": num(1), "recoveryenabled": nil, "bootstatuspolicy": nil, "displaybootmenu": nil, "bootmenupolicy": num(1)}
}

func bootIs(t *testing.T, what string, got bootValues, want map[string]*uint64) {
	t.Helper()
	for k, w := range want {
		if !sameValue(got[k], w) {
			g, wv := "unset", "unset"
			if got[k] != nil {
				g = string(rune('0' + *got[k]))
			}
			if w != nil {
				wv = string(rune('0' + *w))
			}
			t.Errorf("%s: %s = %s, want %s", what, k, g, wv)
		}
	}
}

// TestWinBootSync: factory reset protection, then no-escape too, then each
// ending; a change by hand while either acts undone and counted; the
// originals noted once and put back exactly (unset values unset again).
func TestWinBootSync(t *testing.T) {
	f := &fakeBoot{v: shippedBoot()}
	useFakeBoot(t, f)

	fixed, err := syncBoot(bootWant{ResetGuard: true})
	if err != nil || len(fixed) != 0 {
		t.Fatalf("reset guard on: %v, %v", fixed, err)
	}
	bootIs(t, "reset guard", f.v, map[string]*uint64{"recovery": num(0), "bootmenupolicy": num(0), "recoveryenabled": nil, "displaybootmenu": nil})

	f.sets = nil
	if fixed, err := syncBoot(bootWant{ResetGuard: true}); err != nil || len(fixed) != 0 || len(f.sets) != 0 {
		t.Fatalf("again: fixed %v, set %v, %v", fixed, f.sets, err)
	}

	fixed, err = syncBoot(bootWant{ResetGuard: true, NoEscape: true})
	if err != nil || len(fixed) != 0 {
		t.Fatalf("no-escape on too: %v, %v", fixed, err)
	}
	bootIs(t, "both", f.v, map[string]*uint64{"recovery": num(0), "recoveryenabled": num(0), "bootstatuspolicy": num(1), "displaybootmenu": num(0), "bootmenupolicy": num(1)})

	f.v["recovery"] = num(1) // reagentc /enable by hand
	f.v["displaybootmenu"] = num(1)
	fixed, err = syncBoot(bootWant{ResetGuard: true, NoEscape: true})
	if err != nil || len(fixed) != 2 {
		t.Fatalf("by hand: %v, %v", fixed, err)
	}
	bootIs(t, "undone", f.v, map[string]*uint64{"recovery": num(0), "displaybootmenu": num(0)})

	if fixed, err := syncBoot(bootWant{ResetGuard: true}); err != nil || len(fixed) != 0 {
		t.Fatalf("no-escape off: %v, %v", fixed, err)
	}
	bootIs(t, "reset guard alone again", f.v, map[string]*uint64{"recovery": num(0), "recoveryenabled": nil, "bootstatuspolicy": nil, "displaybootmenu": nil, "bootmenupolicy": num(0)})

	if _, err := syncBoot(bootWant{}); err != nil {
		t.Fatal(err)
	}
	bootIs(t, "neither", f.v, shippedBoot())
	if _, err := os.Stat(bootStatePath); !os.IsNotExist(err) {
		t.Errorf("state left: %v", err)
	}
	f.sets = nil
	if _, err := syncBoot(bootWant{}); err != nil || len(f.sets) != 0 {
		t.Errorf("neither again: set %v, %v", f.sets, err)
	}
}

// TestWinBootSyncOriginalsOnce: the originals are noted once, whichever
// starts first (W58: each noted the recovery environment itself, so the
// second saw it off and it never came back).
func TestWinBootSyncOriginalsOnce(t *testing.T) {
	f := &fakeBoot{v: shippedBoot()}
	useFakeBoot(t, f)
	if _, err := syncBoot(bootWant{NoEscape: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := syncBoot(bootWant{NoEscape: true, ResetGuard: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := syncBoot(bootWant{ResetGuard: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := syncBoot(bootWant{}); err != nil {
		t.Fatal(err)
	}
	bootIs(t, "back", f.v, shippedBoot())
}

// TestWinBootSyncFailure: a failing step is tried again next cycle with
// nothing counted, and the end still puts everything back (W58: no
// rollback); a failed read changes nothing.
func TestWinBootSyncFailure(t *testing.T) {
	f := &fakeBoot{v: shippedBoot(), failSet: "displaybootmenu"}
	useFakeBoot(t, f)
	if _, err := syncBoot(bootWant{NoEscape: true}); err == nil {
		t.Fatal("a failing bcdedit must be reported")
	}
	f.failSet = ""
	fixed, err := syncBoot(bootWant{NoEscape: true})
	if err != nil || len(fixed) != 0 {
		t.Fatalf("retry: %v, %v", fixed, err)
	}
	bootIs(t, "retried", f.v, map[string]*uint64{"displaybootmenu": num(0), "bootmenupolicy": num(1)})
	f.readFail = true
	f.sets = nil
	if _, err := syncBoot(bootWant{}); err == nil || len(f.sets) != 0 {
		t.Fatalf("a failed read: set %v, %v", f.sets, err)
	}
	f.readFail = false
	f.failSet = "recovery"
	if _, err := syncBoot(bootWant{}); err == nil {
		t.Fatal("a failing reagentc must be reported")
	}
	if _, err := os.Stat(bootStatePath); err != nil {
		t.Fatalf("state gone before all was back: %v", err)
	}
	f.failSet = ""
	if _, err := syncBoot(bootWant{}); err != nil {
		t.Fatal(err)
	}
	bootIs(t, "back", f.v, shippedBoot())
}

// TestWinBootSyncNothingToPutBack: neither acting and nothing ever changed,
// the boot settings aren't even read (uninstall from the MSI as SYSTEM:
// bcdedit /v refused "a required privilege is not held", exit 1603), and
// no file is made; PutBootBack and RemoveBootLock likewise.
func TestWinBootSyncNothingToPutBack(t *testing.T) {
	f := &fakeBoot{v: shippedBoot(), readFail: true}
	useFakeBoot(t, f)
	if _, err := syncBoot(bootWant{}); err != nil {
		t.Fatalf("sync with nothing to put back read the boot settings: %v", err)
	}
	if err := PutBootBack(); err != nil {
		t.Fatalf("PutBootBack with nothing to put back: %v", err)
	}
	if err := RemoveBootLock(); err != nil {
		t.Fatalf("RemoveBootLock with nothing on: %v", err)
	}
	if len(f.sets) != 0 {
		t.Fatalf("set %v", f.sets)
	}
	if _, err := os.Stat(bootStatePath); !os.IsNotExist(err) {
		t.Fatalf("boot.json made: %v", err)
	}
	// Once something acted, a read is needed again and its failure reported.
	f.readFail = false
	if _, err := syncBoot(bootWant{ResetGuard: true}); err != nil {
		t.Fatal(err)
	}
	f.readFail = true
	if err := PutBootBack(); err == nil {
		t.Fatal("PutBootBack after a change must read, and report the failed read")
	}
}

// TestWinBootSyncFromEarlierBuild: the earlier build's files give the
// originals it found (the recovery environment was on), then go.
func TestWinBootSyncFromEarlierBuild(t *testing.T) {
	f := &fakeBoot{v: bootValues{"recovery": num(0), "recoveryenabled": num(0), "bootstatuspolicy": num(1), "displaybootmenu": num(0), "bootmenupolicy": num(1)}}
	useFakeBoot(t, f)
	if err := os.WriteFile(oldBootLockPath, []byte(`{"recovery_was_on":false}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(oldRecoveryGuardPath, []byte(`{"recovery_was_on":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if !BootLockInstalled() {
		t.Error("the earlier build's no-escape not seen")
	}
	if _, err := syncBoot(bootWant{}); err != nil {
		t.Fatal(err)
	}
	bootIs(t, "back", f.v, map[string]*uint64{"recovery": num(1), "recoveryenabled": num(1), "bootstatuspolicy": nil, "displaybootmenu": nil, "bootmenupolicy": num(1)})
	if oldBootFiles() {
		t.Error("the earlier build's files left")
	}
}

// TestRecoveryEnabledIn: ReAgent.xml's InstallState (W58: the element
// looked for was none of the file's).
func TestRecoveryEnabledIn(t *testing.T) {
	file := func(state string) []byte {
		return []byte(`<?xml version='1.0' encoding='utf-8' standalone='yes'?>
<WindowsRE version="2.0">
<WinreBCD id="{c4a5f5e5-0b0b-11ee-9a5c-c8b29b8e0a1d}"/>
<WinreLocation path="\Recovery\WindowsRE" id="0" offset="1048576" guid="{00000000-0000-0000-0000-000000000000}"/>
<ImageLocation path="" id="0" offset="0" guid="{00000000-0000-0000-0000-000000000000}"/>
<ScheduledOperation state="5"/>
<InstallState state="` + state + `"/>
<OsInstallAvailable state="0"/>
</WindowsRE>`)
	}
	if !recoveryEnabledIn(file("1")) {
		t.Error("InstallState 1 read as off")
	}
	if recoveryEnabledIn(file("0")) {
		t.Error("InstallState 0 read as on")
	}
	if recoveryEnabledIn([]byte(`<WindowsRE><ScheduledOperation state="1"/></WindowsRE>`)) {
		t.Error("no InstallState read as on")
	}
}

// TestWinBootValuesForReal reads the real settings without changing any:
// {current} found, the BCD store readable, ReAgent.xml as reagentc says.
func TestWinBootValuesForReal(t *testing.T) {
	v, err := readBoot()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range bootSettings {
		if v[name] == nil {
			t.Logf("%s: not set", name)
		} else {
			t.Logf("%s: %d", name, *v[name])
		}
	}
	if v["recovery"] == nil {
		t.Fatal("the recovery environment not read")
	}
	out, err := reagentc("/info")
	t.Logf("reagentc /info: %v\n%s", err, out)
	if m := regexp.MustCompile(`(?i)Windows RE status:\s*(\w+)`).FindStringSubmatch(out); m != nil {
		if on := strings.EqualFold(m[1], "Enabled"); on != (*v["recovery"] == 1) {
			t.Errorf("reagentc says %s, ReAgent.xml read as %d", m[1], *v["recovery"])
		}
	}
}
