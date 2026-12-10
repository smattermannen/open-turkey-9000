package blocker

// bootsync_windows.go — the recovery environment and the boot menu, one
// sync for factory reset protection and no-escape (R-ESCAPE-1; ROADMAP
// W60 (6)). From what acts, work out what each setting should be; each
// cycle set what differs, counting a change made by hand while either
// acts; note the originals once, in one file, before the first change; put
// them back when neither acts (a failure is tried again next cycle):
//   - factory reset protection: the recovery environment off (Reset this
//     PC, its command prompt), the legacy boot menu on so F8 still reaches
//     Safe Mode, the recovery path (KC9K's service runs there too);
//   - no-escape: the recovery environment off, automatic recovery off,
//     boot failures ignored, the boot menu hidden and standard.
// Read without starting a process: the recovery environment from
// ReAgent.xml's InstallState (W58: winreinstalled is no element of it), the
// boot settings from the BCD store in the registry; bcdedit names
// {current} once per service run.

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/smattermannen/kc9k/internal/platform"
	"golang.org/x/sys/windows/registry"
)

// bootValues are the settings' values, nil where not set: "recovery" (1:
// the recovery environment on), "recoveryenabled", "bootstatuspolicy",
// "bootmenupolicy" ({current}), "displaybootmenu" ({bootmgr}), as BCD
// numbers them (booleans 0 and 1).
type bootValues map[string]*uint64

// bootSettings are the settings in the order they are set.
var bootSettings = []string{"recovery", "recoveryenabled", "bootstatuspolicy", "displaybootmenu", "bootmenupolicy"}

// bootWant is what acts.
type bootWant struct {
	ResetGuard bool `json:"reset_guard"`
	NoEscape   bool `json:"no_escape"`
}

// bootState is boot.json.
type bootState struct {
	Original bootValues `json:"original"`
	Applied  bootValues `json:"applied,omitempty"` // set fully last time
	Want     bootWant   `json:"want"`
}

var (
	bootStatePath = filepath.Join(platform.DataDir, "boot.json")
	bootMu        sync.Mutex
	// The earlier build's files (W58: each noted RecoveryWasOn itself).
	oldBootLockPath      = filepath.Join(platform.DataDir, "bootlock.json")
	oldRecoveryGuardPath = filepath.Join(platform.DataDir, "recovery-guard.json")
)

func num(n uint64) *uint64 { return &n }

// wantedBoot is what the settings should be.
func wantedBoot(orig bootValues, w bootWant) bootValues {
	v := maps.Clone(orig)
	if w.ResetGuard || w.NoEscape {
		v["recovery"] = num(0)
	}
	switch {
	case w.NoEscape:
		v["recoveryenabled"] = num(0)
		v["bootstatuspolicy"] = num(1) // IgnoreAllFailures
		v["displaybootmenu"] = num(0)
		v["bootmenupolicy"] = num(1) // Standard
	case w.ResetGuard:
		v["bootmenupolicy"] = num(0) // Legacy: F8 reaches Safe Mode
	}
	return v
}

func sameValue(a, b *uint64) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

// What it reads and sets; replaced in tests.
var (
	readBoot = func() (bootValues, error) {
		v := bootValues{"recovery": num(0)}
		if data, err := os.ReadFile(filepath.Join(systemRoot(), "System32", "Recovery", "ReAgent.xml")); err == nil && recoveryEnabledIn(data) {
			v["recovery"] = num(1)
		}
		current, err := currentBootEntry()
		if err != nil {
			return nil, err
		}
		for name, e := range bcdElements {
			obj := current
			if e.bootmgr {
				obj = bootmgrGUID
			}
			n, err := bcdElement(obj, e.code)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			v[name] = n
		}
		return v, nil
	}
	setBoot = func(name string, value *uint64) error {
		if name == "recovery" {
			arg := "/disable"
			if value != nil && *value == 1 {
				arg = "/enable"
			}
			_, err := reagentc(arg)
			return err
		}
		e := bcdElements[name]
		obj := "{current}"
		if e.bootmgr {
			obj = "{bootmgr}"
		}
		if value == nil {
			_, err := bcdedit("/deletevalue", obj, name)
			return err
		}
		word, err := e.word(*value)
		if err != nil {
			return err
		}
		_, err = bcdedit("/set", obj, name, word)
		return err
	}
)

// bcdElementInfo is one BCD element: its code, its object, how bcdedit
// writes its values.
type bcdElementInfo struct {
	code    string
	bootmgr bool
	words   []string // by value; nil: a boolean (No, Yes)
}

func (e bcdElementInfo) word(v uint64) (string, error) {
	words := e.words
	if words == nil {
		words = []string{"No", "Yes"}
	}
	if v >= uint64(len(words)) {
		return "", fmt.Errorf("value %d unknown", v)
	}
	return words[v], nil
}

var bcdElements = map[string]bcdElementInfo{
	"recoveryenabled": {code: "16000009"},
	"bootstatuspolicy": {code: "250000e0", words: []string{"DisplayAllFailures", "IgnoreAllFailures", "IgnoreShutdownFailures",
		"IgnoreBootFailures", "IgnoreCheckpointFailures", "DisplayShutdownFailures", "DisplayBootFailures", "DisplayCheckpointFailures"}},
	"displaybootmenu": {code: "26000020", bootmgr: true},
	"bootmenupolicy":  {code: "250000c2", words: []string{"Legacy", "Standard"}},
}

const bootmgrGUID = "{9dea862c-5cdd-4e70-acc1-f32b344d4795}"

var guidPattern = regexp.MustCompile(`\{[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}\}`)

var currentEntry struct {
	sync.Mutex
	guid string
}

// currentBootEntry is {current}'s identifier: the first GUID bcdedit /v
// prints for it (no word of its output is read: they are translated).
func currentBootEntry() (string, error) {
	currentEntry.Lock()
	defer currentEntry.Unlock()
	if currentEntry.guid != "" {
		return currentEntry.guid, nil
	}
	out, err := bcdedit("/v", "/enum", "{current}")
	if err != nil {
		return "", err
	}
	g := guidPattern.FindString(out)
	if g == "" {
		return "", errors.New("bcdedit named no {current}")
	}
	currentEntry.guid = strings.ToLower(g)
	return currentEntry.guid, nil
}

// bcdElement reads an element of a BCD object from the registry's view of
// the store; nil when not set.
func bcdElement(object, code string) (*uint64, error) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `BCD00000000\Objects\`+object+`\Elements\`+code, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer k.Close()
	data, _, err := k.GetBinaryValue("Element")
	if err != nil {
		return nil, err
	}
	var buf [8]byte
	copy(buf[:], data)
	return num(binary.LittleEndian.Uint64(buf[:])), nil
}

// recoveryEnabledIn reports whether ReAgent.xml says the recovery
// environment is on: <InstallState state="1"/>.
func recoveryEnabledIn(data []byte) bool {
	text := strings.ToLower(string(data))
	i := strings.Index(text, "<installstate")
	if i < 0 {
		return false
	}
	end := strings.Index(text[i:], ">")
	if end < 0 {
		return false
	}
	return strings.Contains(strings.ReplaceAll(text[i:i+end], "'", `"`), `state="1"`)
}

func loadBootState() (bootState, bool) {
	var s bootState
	data, err := os.ReadFile(bootStatePath)
	if err != nil {
		return s, false
	}
	_ = json.Unmarshal(data, &s)
	return s, true
}

func saveBootState(s bootState) error {
	data, _ := json.Marshal(s)
	return atomicWriteFile(bootStatePath, data, 0o600)
}

// bootChange says what a by-hand change to a setting was.
var bootChange = map[string]string{
	"recovery":         "the recovery environment turned on",
	"recoveryenabled":  "automatic recovery (recoveryenabled) changed",
	"bootstatuspolicy": "the boot failure policy (bootstatuspolicy) changed",
	"displaybootmenu":  "the boot menu (displaybootmenu) changed",
	"bootmenupolicy":   "the boot menu policy (bootmenupolicy) changed",
}

// SyncBoot brings the recovery environment and boot menu to what factory
// reset protection (resetGuard) and no-escape need, or back to how they
// were when neither acts. It returns the changes made by hand it undid.
// A failed read changes nothing.
func SyncBoot(resetGuard, noEscape bool) ([]string, error) {
	if !platform.Privileged() {
		return nil, nil
	}
	return syncBoot(bootWant{ResetGuard: resetGuard, NoEscape: noEscape})
}

func syncBoot(w bootWant) ([]string, error) {
	bootMu.Lock()
	defer bootMu.Unlock()
	s, had := loadBootState()
	// Neither acts and nothing was ever changed: nothing is read (no
	// bcdedit, which the MSI's uninstall as SYSTEM may not run).
	if !w.ResetGuard && !w.NoEscape && !had && !oldBootFiles() {
		return nil, nil
	}
	cur, err := readBoot()
	if err != nil {
		return nil, err
	}
	if !w.ResetGuard && !w.NoEscape {
		if !had {
			s.Original = originalFromOld(cur)
		}
		if err := applyBoot(cur, s.Original); err != nil {
			s.Applied = nil
			_ = saveBootState(s)
			return nil, err
		}
		removeOldBootFiles()
		if err := os.Remove(bootStatePath); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		return nil, nil
	}
	if !had {
		s = bootState{Original: originalFromOld(cur)}
		if err := saveBootState(s); err != nil {
			return nil, err
		}
		removeOldBootFiles()
	}
	want := wantedBoot(s.Original, w)
	var fixed []string
	for _, name := range bootSettings {
		applied, ok := s.Applied[name]
		if ok && sameValue(applied, want[name]) && !sameValue(cur[name], applied) {
			fixed = append(fixed, bootChange[name])
		}
	}
	s.Want = w
	err = applyBoot(cur, want)
	if err != nil {
		s.Applied = nil
	} else {
		s.Applied = want
	}
	if serr := saveBootState(s); err == nil {
		err = serr
	}
	return fixed, err
}

// applyBoot sets what differs from want, in bootSettings' order.
func applyBoot(cur, want bootValues) error {
	for _, name := range bootSettings {
		if sameValue(cur[name], want[name]) {
			continue
		}
		if err := setBoot(name, want[name]); err != nil {
			return err
		}
	}
	return nil
}

func oldBootFiles() bool {
	for _, p := range []string{oldBootLockPath, oldRecoveryGuardPath} {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}

func removeOldBootFiles() {
	_ = os.Remove(oldBootLockPath)
	_ = os.Remove(oldRecoveryGuardPath)
}

// originalFromOld is cur, or, where the earlier build acted, what it
// found: the recovery environment as either file noted it, automatic
// recovery on, no boot failure policy, the boot menu as Windows has it
// (standard, not shown).
func originalFromOld(cur bootValues) bootValues {
	orig := maps.Clone(cur)
	type oldState struct {
		RecoveryWasOn bool `json:"recovery_was_on"`
	}
	acted, wasOn := false, false
	for _, p := range []string{oldBootLockPath, oldRecoveryGuardPath} {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		acted = true
		var o oldState
		_ = json.Unmarshal(data, &o)
		wasOn = wasOn || o.RecoveryWasOn
	}
	if !acted {
		return orig
	}
	if wasOn {
		orig["recovery"] = num(1)
	}
	if _, err := os.Stat(oldBootLockPath); err == nil {
		orig["recoveryenabled"] = num(1)
		orig["bootstatuspolicy"] = nil
		orig["displaybootmenu"] = nil
	}
	orig["bootmenupolicy"] = num(1)
	return orig
}

// ApplyBootLock turns no-escape on now (the cycle keeps it): the CLI's
// "no-escape on". Factory reset protection stays as the cycle last set it.
func ApplyBootLock() error {
	s, _ := loadBootState()
	_, err := syncBoot(bootWant{ResetGuard: s.Want.ResetGuard, NoEscape: true})
	return err
}

// RemoveBootLock turns no-escape off now.
func RemoveBootLock() error {
	s, had := loadBootState()
	if !had && !oldBootFiles() {
		return nil
	}
	_, err := syncBoot(bootWant{ResetGuard: s.Want.ResetGuard})
	return err
}

// BootLockInstalled reports whether no-escape's boot settings are on.
func BootLockInstalled() bool {
	s, had := loadBootState()
	return had && s.Want.NoEscape || oldBootFiles()
}

// PutBootBack puts every boot setting back (uninstall).
func PutBootBack() error {
	_, err := syncBoot(bootWant{})
	return err
}
