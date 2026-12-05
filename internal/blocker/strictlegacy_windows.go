package blocker

// strictlegacy_windows.go — taking out what strict mode's earlier build
// put in place (ROADMAP W60 (1); SPEC §6 2026-12-05, later): deny entries
// for people's logons on KC9K's files and keys, the service manager, every
// service, Task Scheduler's root folder and WMI's subscriptions, Windows
// Installer off, Administrators' and Backup Operators' user rights, and
// accounts turned off. No administrators replaced them; a computer
// upgraded while they were on gets them all taken out, whether strict
// mode acts or not, and never put on again.

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/smattermannen/kc9k/internal/platform"
	"github.com/smattermannen/kc9k/internal/winapi"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"golang.org/x/sys/windows/svc/mgr"
)

// The earlier build's state files.
var (
	lockdownPath    = filepath.Join(platform.DataDir, "lockdown.json")      // deny entries: targets and old security
	strictStatePath = filepath.Join(platform.DataDir, "strict-extras.json") // MSI, rights, accounts
	strictHeavyPath = filepath.Join(platform.DataDir, "strict-heavy")       // services, Task Scheduler, WMI
)

var (
	legacyMu    sync.Mutex
	undoRunning atomic.Bool
)

// lockdownTarget is one object the earlier build denied people's logons.
type lockdownTarget struct {
	Path string `json:"path"`
	Key  bool   `json:"key"`
	SDDL string `json:"sddl"` // its security before
}

// legacyStrictState is strict-extras.json.
type legacyStrictState struct {
	MSIBefore *uint64             `json:"msi_before,omitempty"` // DisableMSI before; nil: none
	TurnedOff []string            `json:"turned_off"`           // accounts made meanwhile and turned off
	Rights    map[string][]string `json:"rights"`               // SID -> user rights removed
}

// denyWho were the logons denied: Interactive, Network, Batch.
var denyWho = []string{"IU", "NU", "S-1-5-3"}

// denyACEs were the deny entries for one kind of object: "dir", "file" or
// "key".
func denyACEs(kind string) []string {
	flags, mask := "OICI", "0xd0156"
	switch kind {
	case "file":
		flags = ""
	case "key":
		flags, mask = "CI", "0xd0006"
	}
	return strictDenies(mask, flags)
}

func strictDenies(mask, flags string) []string {
	var out []string
	for _, who := range denyWho {
		out = append(out, "(D;"+flags+";"+mask+";;;"+who+")")
	}
	return out
}

// The masks the earlier build denied.
const (
	scmDenyMask         = "0xc0022" // create services, boot config, WRITE_DAC, WRITE_OWNER
	serviceDenyMask     = "0xd0002" // change config, DELETE, WRITE_DAC, WRITE_OWNER
	serviceDenyStopMask = "0xd0062" // ... and stop, pause
	taskFolderDenyMask  = "0xd0116"
	wmiDenyMask         = "0xc001c"
)

// msiPolicyKey is Windows Installer's policy.
const msiPolicyKey = `SOFTWARE\Policies\Microsoft\Windows\Installer`

// legacyDeniesLeft reports whether the deny entries are still on (KC9K's
// folders keep them until they are out).
func legacyDeniesLeft() bool {
	_, err := os.Stat(lockdownPath)
	return err == nil
}

// legacyStrictLeft reports whether any of the earlier build's strict mode
// is still to be taken out.
func legacyStrictLeft() bool {
	for _, p := range []string{lockdownPath, strictStatePath, strictHeavyPath} {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}

// removeLegacyStrict takes out the earlier build's strict mode: the quick
// parts at once, the services, Task Scheduler and WMI (PowerShell, slow)
// beside the cycle. Each part's state file goes once it is out; what
// fails is tried again next cycle.
func removeLegacyStrict() error {
	if !platform.Privileged() || !legacyStrictLeft() {
		return nil
	}
	legacyMu.Lock()
	defer legacyMu.Unlock()
	startHeavyUndo()
	var firstErr error
	keep := func(err error) {
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	keep(removeLegacyDenies())
	keep(removeLegacyExtras())
	if firstErr != nil {
		log.Printf("strict: taking out the earlier strict mode: %v (tried again next cycle)", firstErr)
	}
	return firstErr
}

// removeLegacyDenies takes the deny entries out of the security as it is
// now (an install or Windows may have changed the rest meanwhile).
func removeLegacyDenies() error {
	data, err := os.ReadFile(lockdownPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var list []lockdownTarget
	_ = json.Unmarshal(data, &list)
	var firstErr error
	for _, t := range list {
		cur, err := pathSecurity(t.Path, t.Key)
		if err != nil {
			continue // gone
		}
		next := cur
		for _, kind := range []string{"dir", "file", "key"} {
			for _, ace := range denyACEs(kind) {
				next = withoutACE(next, ace)
			}
		}
		// The first build's entries (for Administrators).
		for _, ace := range []string{"(D;OICI;0xd0156;;;BA)", "(D;;0xd0156;;;BA)", "(D;CI;0xd0006;;;BA)"} {
			next = withoutACE(next, ace)
		}
		if next == cur {
			continue
		}
		if err := setSecurity(t.Path, t.Key, next); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("restore %s: %w", t.Path, err)
		}
	}
	if firstErr != nil {
		return firstErr
	}
	return os.Remove(lockdownPath)
}

// removeLegacyExtras puts back the service manager's security, Windows
// Installer, the user rights and the accounts turned off.
func removeLegacyExtras() error {
	data, err := os.ReadFile(strictStatePath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var s legacyStrictState
	_ = json.Unmarshal(data, &s)
	var firstErr error
	keep := func(err error) {
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	keep(undenySCM())
	keep(restoreMSI(s.MSIBefore))
	for sidText, rights := range s.Rights {
		if sid, err := windows.StringToSid(sidText); err == nil {
			keep(winapi.SetAccountRights(sid, rights, true))
		}
	}
	for _, name := range s.TurnedOff {
		keep(winapi.SetAccountDisabled(name, false))
	}
	if firstErr != nil {
		return firstErr
	}
	return os.Remove(strictStatePath)
}

// startHeavyUndo takes the slow part out beside the cycle, unless that
// runs already.
func startHeavyUndo() {
	if _, err := os.Stat(strictHeavyPath); err != nil || !undoRunning.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer undoRunning.Store(false)
		if err := undoHeavy(); err != nil {
			log.Printf("strict: putting back services, Task Scheduler, WMI: %v (tried again next cycle)", err)
		}
	}()
}

func undoHeavy() error {
	if _, err := os.Stat(strictHeavyPath); err != nil {
		return nil
	}
	if err := undenyServices(); err != nil {
		return err
	}
	if err := undenyBy(taskFolderGet, taskFolderSet, strictDenies(taskFolderDenyMask, "OICI")); err != nil {
		return err
	}
	// The first build denied WMI's namespace too.
	if data, _ := os.ReadFile(strictHeavyPath); !strings.Contains(string(data), "v2") {
		_ = undenyBy(wmiGet, wmiSet, strictDenies(wmiDenyMask, "CI"))
	}
	return os.Remove(strictHeavyPath)
}

// WaitStrictUndone takes out everything strict mode changed before
// returning (uninstall), or says what is left.
func WaitStrictUndone() error {
	if err := removeNoAdmins(); err != nil {
		return err
	}
	if err := removeLegacyStrict(); err != nil {
		return err
	}
	for undoRunning.Load() {
		time.Sleep(time.Second)
	}
	return undoHeavy()
}

// withoutACE removes ace from sddl's DACL, and the inherited entries
// (they come back by themselves).
func withoutACE(sddl, ace string) string {
	canon := canonACE(ace)
	if !strings.Contains(sddl, ace) && !strings.Contains(sddl, canon) {
		return sddl
	}
	i := strings.Index(sddl, "D:")
	rest := sddl[i+2:]
	flags := ""
	for len(rest) > 0 && rest[0] != '(' && rest[0] != 'S' {
		flags += rest[:1]
		rest = rest[1:]
	}
	end := strings.Index(rest, "S:")
	dacl, sacl := rest, ""
	if end >= 0 {
		dacl, sacl = rest[:end], rest[end:]
	}
	var kept []string
	for _, a := range splitACEs(dacl) {
		if !strings.EqualFold(a, ace) && a != canon && !strings.Contains(strings.SplitN(a, ";", 3)[1], "ID") {
			kept = append(kept, a)
		}
	}
	return sddl[:i] + "D:" + flags + strings.Join(kept, "") + sacl
}

// canonACE is ace as Windows prints it back (rights in letters where they
// have them: 0xd0156 reads DCLCRPDTCRSDWDWO), so entries compare.
func canonACE(ace string) string {
	sd, err := windows.SecurityDescriptorFromString("D:" + ace)
	if err != nil {
		return ace
	}
	out := sd.String()
	if i := strings.Index(out, "D:"); i >= 0 {
		out = out[i+2:]
	}
	if i := strings.IndexByte(out, '('); i >= 0 {
		out = out[i:]
	}
	return out
}

func removeDenies(sddl string, aces []string) string {
	for _, ace := range aces {
		sddl = withoutACE(sddl, ace)
	}
	return sddl
}

// undenyHandle takes the deny entries out of a handle's DACL.
func undenyHandle(h windows.Handle, kind windows.SE_OBJECT_TYPE, aces []string) error {
	sd, err := windows.GetSecurityInfo(h, kind, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	cur := sd.String()
	next := removeDenies(cur, aces)
	if next == cur {
		return nil
	}
	nsd, err := windows.SecurityDescriptorFromString(next)
	if err != nil {
		return err
	}
	dacl, _, err := nsd.DACL()
	if err != nil {
		return err
	}
	return windows.SetSecurityInfo(h, kind, windows.DACL_SECURITY_INFORMATION, nil, nil, dacl, nil)
}

func undenySCM() error {
	h, err := windows.OpenSCManager(nil, nil, windows.READ_CONTROL|windows.WRITE_DAC)
	if err != nil {
		return err
	}
	defer windows.CloseServiceHandle(h)
	return undenyHandle(h, windows.SE_SERVICE, strictDenies(scmDenyMask, ""))
}

func undenyServices() error {
	m, err := mgr.Connect()
	if err != nil {
		return err
	}
	defer m.Disconnect()
	names, err := m.ListServices()
	if err != nil {
		return err
	}
	aces := append(strictDenies(serviceDenyMask, ""), strictDenies(serviceDenyStopMask, "")...)
	for _, name := range names {
		p, err := windows.UTF16PtrFromString(name)
		if err != nil {
			continue
		}
		h, err := windows.OpenService(m.Handle, p, windows.READ_CONTROL|windows.WRITE_DAC)
		if err != nil {
			continue
		}
		_ = undenyHandle(h, windows.SE_SERVICE, aces)
		windows.CloseServiceHandle(h)
	}
	return nil
}

// Task Scheduler's root folder and WMI's subscriptions, read and written
// as SDDL through PowerShell.
const (
	taskFolderGet = `$s = New-Object -ComObject Schedule.Service; $s.Connect(); $s.GetFolder('\').GetSecurityDescriptor(4)`
	taskFolderSet = `$sddl = [Console]::In.ReadToEnd().Trim(); $s = New-Object -ComObject Schedule.Service; $s.Connect(); $s.GetFolder('\').SetSecurityDescriptor($sddl, 0)`
	wmiGet        = `$b = (Invoke-CimMethod -Namespace root/subscription -ClassName __SystemSecurity -MethodName GetSD).SD; ([wmiclass]'root/cimv2:Win32_SecurityDescriptorHelper').BinarySDToSDDL($b).SDDL`
	wmiSet        = `$sddl = [Console]::In.ReadToEnd().Trim(); $b = ([wmiclass]'root/cimv2:Win32_SecurityDescriptorHelper').SDDLToBinarySD($sddl).BinarySD; $r = Invoke-CimMethod -Namespace root/subscription -ClassName __SystemSecurity -MethodName SetSD -Arguments @{ SD = [byte[]]$b }; if ($r.ReturnValue -ne 0) { throw "SetSD $($r.ReturnValue)" }`
)

// undenyBy reads an SDDL with get, takes the deny entries out, and writes
// it back with set (the SDDL on stdin) when it changed.
func undenyBy(get, set string, aces []string) error {
	out, err := powershellIn(get, "")
	if err != nil {
		return err
	}
	cur := strings.TrimSpace(string(out))
	if !strings.Contains(cur, "D:") {
		return fmt.Errorf("no DACL read: %q", cur)
	}
	next := removeDenies(cur, aces)
	if next == cur {
		return nil
	}
	_, err = powershellIn(set, next)
	return err
}

// powershellIn runs a PowerShell script with stdin; a variable for tests.
var powershellIn = func(script string, stdin string) ([]byte, error) {
	ps := filepath.Join(systemRoot(), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, ps, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return out, fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return out, nil
}

func restoreMSI(before *uint64) error {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, msiPolicyKey, registry.SET_VALUE)
	if err != nil {
		return nil
	}
	defer k.Close()
	if before == nil {
		if err := k.DeleteValue("DisableMSI"); err != nil && err != registry.ErrNotExist {
			return err
		}
		return nil
	}
	return k.SetDWordValue("DisableMSI", uint32(*before))
}
