//go:build linux

package blocker

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A stand-in for LibreWolf's librewolf.cfg: the same shape at the end.
const sampleConfig = `// LibreWolf settings
defaultPref("extensions.webextensions.restrictedDomains", "");
defaultPref("extensions.quarantinedDomains.enabled", false);
pref("devtools.debugger.remote-enabled", false);

let profile_directory;
if (profile_directory = getenv('USERPROFILE') || getenv('HOME')) {
  defaultPref('autoadmin.global_config_url', ` + "`file://${profile_directory}/.librewolf/librewolf.overrides.cfg`" + `);
}
`

func TestWithLocksStable(t *testing.T) {
	on := withLocks(sampleConfig, true)
	if !strings.Contains(on, locksSection()) {
		t.Fatal("section not added")
	}
	// Both of KC9K's parts at the end of the file must settle, not take
	// turns moving to the end.
	both := withSigningPref(on, true)
	for i := 0; i < 3; i++ {
		next := withSigningPref(withLocks(both, true), true)
		if next != both {
			t.Fatalf("round %d rewrote the file:\n%s", i, next)
		}
	}
	off := withLocks(withSigningPref(both, false), false)
	if off != sampleConfig {
		t.Fatalf("not restored:\n%q\nwant\n%q", off, sampleConfig)
	}
}

// §4.10 dark pages: the section joins the locks and the signing setting
// without the three taking turns, and leaves the file as it was when off.
func TestWithDarkPrefsStable(t *testing.T) {
	all := withSigningPref(withLocks(withDarkPrefs(sampleConfig, true), true), true)
	for _, want := range []string{darkSection(), locksSection(), signingPref} {
		if !strings.Contains(all, want) {
			t.Fatalf("missing %q:\n%s", want, all)
		}
	}
	for i := 0; i < 3; i++ {
		next := withDarkPrefs(withSigningPref(withLocks(all, true), true), true)
		if next != all {
			t.Fatalf("round %d rewrote the file:\n%s", i, next)
		}
	}
	// The locks changing (a new version of KC9K) keeps the dark pages.
	if moved := withDarkPrefs(withLocks(withLocks(all, false), true), true); !strings.Contains(moved, darkSection()) {
		t.Fatalf("dark pages lost:\n%s", moved)
	}
	if off := withLocks(withSigningPref(withDarkPrefs(all, false), false), false); off != sampleConfig {
		t.Fatalf("not restored:\n%q\nwant\n%q", off, sampleConfig)
	}
}

// The prefs are Firefox's fingerprinting protection, default set (it leaves
// the colour scheme alone; ci/dark_browser_test.py sets the same two),
// as defaults, so a value set by hand wins.
func TestDarkPrefsAreDefaults(t *testing.T) {
	want := `defaultPref("privacy.resistFingerprinting", false);
defaultPref("privacy.fingerprintingProtection", true);`
	if !strings.Contains(darkSection(), want) {
		t.Fatalf("dark pages section:\n%s", darkSection())
	}
	if strings.Contains(darkSection(), "AllTargets") {
		t.Fatal("+AllTargets broke the YouTube player")
	}
	if strings.Contains(darkSection(), "lockPref") || strings.Contains(darkSection(), "\npref(") {
		t.Fatal("dark pages must not lock or set user values")
	}
}

func TestSyncLibreWolfDarkPages(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "librewolf.cfg")
	if err := os.WriteFile(cfg, []byte(sampleConfig), 0644); err != nil {
		t.Fatal(err)
	}
	saved := librewolfConfigs
	librewolfConfigs = []string{cfg, filepath.Join(dir, "missing", "librewolf.cfg")}
	defer func() { librewolfConfigs = saved }()
	read := func() string {
		data, err := os.ReadFile(cfg)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if err := SyncLibreWolfDarkPages(true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read(), darkSection()) {
		t.Fatalf("not added:\n%s", read())
	}
	if err := SyncLibreWolfDarkPages(false); err != nil {
		t.Fatal(err)
	}
	if read() != sampleConfig {
		t.Fatalf("not removed:\n%s", read())
	}
	// Uninstalling (locks off) takes the dark pages away too.
	if err := SyncLibreWolfDarkPages(true); err != nil {
		t.Fatal(err)
	}
	savedDir := oldOverridesDir
	oldOverridesDir = filepath.Join(dir, "overrides")
	defer func() { oldOverridesDir = savedDir }()
	if err := SyncLibreWolfLocks(false); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(read(), darkBegin) {
		t.Fatalf("uninstall left the dark pages:\n%s", read())
	}
}

// W60 (10): the locks keep LibreWolf from loading the overrides file, and
// an earlier build's cleaned copies go (with LibreWolf or without).
func TestSyncLibreWolfLocksDropsCleanedCopies(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "librewolf.cfg")
	if err := os.WriteFile(cfg, []byte(sampleConfig), 0644); err != nil {
		t.Fatal(err)
	}
	savedCfgs, savedDir := librewolfConfigs, oldOverridesDir
	defer func() { librewolfConfigs, oldOverridesDir = savedCfgs, savedDir }()
	oldOverridesDir = filepath.Join(dir, "cleaned")
	copies := func() {
		t.Helper()
		if err := os.MkdirAll(oldOverridesDir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(oldOverridesDir, "alice.cfg"), []byte(`pref("a", 1);`), 0644); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		name  string
		cfgs  []string
		on    bool
		locks bool
	}{
		{"on", []string{cfg}, true, true},
		{"on, no LibreWolf", []string{filepath.Join(dir, "missing.cfg")}, true, false},
		{"off", []string{cfg}, false, false},
	} {
		copies()
		librewolfConfigs = c.cfgs
		if err := SyncLibreWolfLocks(c.on); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if _, err := os.Stat(oldOverridesDir); !os.IsNotExist(err) {
			t.Errorf("%s: cleaned copies left: %v", c.name, err)
		}
		if c.cfgs[0] != cfg {
			continue
		}
		data, _ := os.ReadFile(cfg)
		if got := strings.Contains(string(data), `lockPref("autoadmin.global_config_url", "");`); got != c.locks {
			t.Errorf("%s: overrides URL locked empty = %v:\n%s", c.name, got, data)
		}
	}
}

// Runs the config with stand-ins for LibreWolf's autoconfig functions and
// checks the outcome: it must parse, lock the protected settings, and load
// no overrides file for any user (W60 (10)).
func TestLockedConfigRuns(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	script := `
const fs = require("fs");
const prefs = {}, locked = {};
const pref = (n, v) => { if (!locked[n]) prefs[n] = v; };
const defaultPref = pref;
const lockPref = (n, v) => { prefs[n] = v; locked[n] = true; };
const unlockPref = (n) => { delete locked[n]; };
const getenv = (n) => ({HOME: "/home/u", USER: process.argv[3]})[n];
eval(fs.readFileSync(process.argv[2], "utf8"));
console.log(JSON.stringify({prefs, locked}));
`
	dir := t.TempDir()
	harness := filepath.Join(dir, "harness.js")
	cfg := filepath.Join(dir, "librewolf.cfg")
	if err := os.WriteFile(harness, []byte(script), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg, []byte(withSigningPref(withLocks(sampleConfig, true), true)), 0644); err != nil {
		t.Fatal(err)
	}
	for _, user := range []string{"tjena", "../../evil", "", "Robert'); x"} {
		out, err := exec.Command(node, harness, cfg, user).CombinedOutput()
		if err != nil {
			t.Fatalf("config failed to run for user %q: %v\n%s", user, err, out)
		}
		text := string(out)
		if !strings.Contains(text, `"autoadmin.global_config_url":""`) {
			t.Errorf("user %q: an overrides file is loaded:\n%s", user, text)
		}
		for _, p := range protectedPrefs {
			if !strings.Contains(text, `"`+p.name+`":true`) {
				t.Errorf("user %q: %s not locked:\n%s", user, p.name, text)
			}
		}
	}
}
