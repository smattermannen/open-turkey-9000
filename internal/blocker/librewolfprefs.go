// librewolfprefs.go — settings in LibreWolf that would switch the extension
// off while it keeps checking in, locked.
//
// LibreWolf reads its configuration from librewolf.cfg, then the person's
// overrides from ~/.librewolf/librewolf.overrides.cfg, which it loads after
// its own file through autoadmin.global_config_url. An unlockPref line
// there could undo locks KC9K adds to librewolf.cfg, so while they are on
// (SPEC §6 2026-12-05, later; ROADMAP W60 (10)) KC9K appends its locks to
// the end of librewolf.cfg and locks autoadmin.global_config_url empty:
// no overrides file is loaded. Settings changed in LibreWolf itself
// (about:config, its settings page) still apply.
package blocker

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// protectedPrefs are LibreWolf settings that would stop the extension from
// working while it still checks in, each locked to its safe value:
// restricted and quarantined domains are sites extensions may not touch,
// the two devtools switches open a console that runs privileged code, and
// autoadmin.global_config_url would load the overrides file.
var protectedPrefs = []struct {
	name  string
	value string // as JavaScript
}{
	{"extensions.webextensions.restrictedDomains", `""`},
	{"extensions.quarantinedDomains.enabled", "false"},
	{"extensions.quarantinedDomains.list", `""`},
	{"devtools.chrome.enabled", "false"},
	{"devtools.debugger.remote-enabled", "false"},
	{"autoadmin.global_config_url", `""`},
}

const (
	locksBegin = "// BEGIN kc9k locks: settings that would switch the Killer Chicken extension off"
	locksEnd   = "// END kc9k locks"
)

// LibreWolfLocksVersion identifies the locks KC9K applies, so the daemon can
// tell when they changed and LibreWolf has to restart to pick them up.
func LibreWolfLocksVersion() string {
	sum := sha256.Sum256([]byte(locksSection()))
	return hex.EncodeToString(sum[:6])
}

// locksSection renders KC9K's part of librewolf.cfg.
func locksSection() string {
	lines := []string{locksBegin,
		"// librewolf.overrides.cfg is not loaded while these are on: it could unlock them."}
	for _, p := range protectedPrefs {
		lines = append(lines, fmt.Sprintf("lockPref(%q, %s);", p.name, p.value))
	}
	lines = append(lines, locksEnd)
	return strings.Join(lines, "\n")
}

// withLocks returns librewolf.cfg content with KC9K's section at the end,
// or without it.
func withLocks(config string, on bool) string {
	// Leave the file alone when the current section is already there,
	// wherever it is, so this and withSigningPref never take turns
	// rewriting the file.
	if on && strings.Contains(config, locksSection()+"\n") {
		return config
	}
	var kept []string
	inside := false
	for _, line := range strings.Split(strings.TrimRight(config, "\n"), "\n") {
		switch {
		case line == locksBegin:
			inside = true
		case line == locksEnd:
			inside = false
		case !inside:
			kept = append(kept, line)
		}
	}
	out := strings.TrimRight(strings.Join(kept, "\n"), "\n")
	if on {
		out += "\n\n" + locksSection()
	}
	return out + "\n"
}

// SyncLibreWolfLocks keeps KC9K's locks at the end of LibreWolf's config,
// or removes them. Without LibreWolf installed there is nothing to do. The
// cleaned copies of the overrides an earlier build kept go either way.
func SyncLibreWolfLocks(on bool) error {
	installed := false
	for _, path := range librewolfConfigs {
		if _, err := os.Stat(path); err == nil {
			installed = true
		}
	}
	if !installed && on {
		return removeOldCleanedOverrides()
	}
	for _, path := range librewolfConfigs {
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if want := withLocks(string(data), on); want != string(data) {
			if err := atomicWriteFile(path, []byte(want), 0644); err != nil {
				return err
			}
		}
	}
	if !on {
		// Off is uninstalling: the dark pages section goes too.
		if err := SyncLibreWolfDarkPages(false); err != nil {
			return err
		}
	}
	return removeOldCleanedOverrides()
}

// removeOldCleanedOverrides removes the folder of cleaned overrides copies
// an earlier build kept (one .cfg per person) and its files.
func removeOldCleanedOverrides() error {
	files, _ := filepath.Glob(filepath.Join(oldOverridesDir, "*.cfg"))
	for _, f := range files {
		if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if err := os.Remove(oldOverridesDir); err != nil && !os.IsNotExist(err) && !strings.Contains(err.Error(), "not empty") {
		return err
	}
	return nil
}

// darkPrefs let sites see dark mode while the circadian rhythm's switch
// "Show dark web pages while dark mode is on" is on (§4.10). LibreWolf's
// resistFingerprinting tells every site the colour scheme is light, whatever
// the browser and the desktop use; KC9K swaps it for Firefox's own
// fingerprinting protection with its default set, which leaves the colour
// scheme alone. Not LibreWolf FAQ's "+AllTargets": that broke the YouTube
// player ("Something went wrong", 2026-12-18). Defaults only: a value set by hand (LibreWolf's settings,
// about:config) still wins. LibreWolf reads them when it starts; KC9K
// never closes it for them.
var darkPrefs = []struct {
	name  string
	value string // as JavaScript
}{
	{"privacy.resistFingerprinting", "false"},
	{"privacy.fingerprintingProtection", "true"},
}

const (
	darkBegin = "// BEGIN kc9k dark pages: sites see dark mode (Show dark web pages while dark mode is on)"
	darkEnd   = "// END kc9k dark pages"
)

// darkSection renders KC9K's dark pages part of librewolf.cfg.
func darkSection() string {
	lines := []string{darkBegin}
	for _, p := range darkPrefs {
		lines = append(lines, fmt.Sprintf("defaultPref(%q, %s);", p.name, p.value))
	}
	return strings.Join(append(lines, darkEnd), "\n")
}

// withDarkPrefs returns librewolf.cfg content with the dark pages section,
// or without it. A section already there stays where it is, so this, the
// locks and the signing setting never take turns rewriting the file.
func withDarkPrefs(config string, on bool) string {
	if on && strings.Contains(config, darkSection()+"\n") {
		return config
	}
	var kept []string
	inside := false
	for _, line := range strings.Split(strings.TrimRight(config, "\n"), "\n") {
		switch {
		case line == darkBegin:
			inside = true
		case line == darkEnd:
			inside = false
		case !inside:
			kept = append(kept, line)
		}
	}
	out := strings.TrimRight(strings.Join(kept, "\n"), "\n")
	if on {
		out += "\n\n" + darkSection()
	}
	return out + "\n"
}

// SyncLibreWolfDarkPages adds the dark pages section to LibreWolf's config
// while on, and removes it otherwise.
func SyncLibreWolfDarkPages(on bool) error {
	for _, path := range librewolfConfigs {
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if want := withDarkPrefs(string(data), on); want != string(data) {
			if err := atomicWriteFile(path, []byte(want), 0644); err != nil {
				return err
			}
		}
	}
	return nil
}
