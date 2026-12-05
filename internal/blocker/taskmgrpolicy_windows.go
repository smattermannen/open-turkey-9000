package blocker

// taskmgrpolicy_windows.go — tamper protection's "block task managers" on
// Windows (§4.10; ROADMAP W60 (8)): while anything is locked, Windows' own
// policies DisableTaskMgr and DisableRegistryTools in each signed-in
// person's Software\Microsoft\Windows\CurrentVersion\Policies\System (their
// hive under HKEY_USERS): Task Manager and the Registry Editor (reg.exe
// too) refuse to open. Each value is noted before its first change and put
// back when off; a person not signed in then gets theirs back at their next
// sign-in, or at uninstall from their hive file. Taken out during a lock:
// set again and counted. Other task managers are still closed
// (enforce.platformTaskManagers).

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"unsafe"

	"github.com/smattermannen/kc9k/internal/platform"
	"github.com/smattermannen/kc9k/internal/winapi"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// taskMgrPolicies are the values set to 1 while locked.
var taskMgrPolicies = []string{"DisableTaskMgr", "DisableRegistryTools"}

const userPolicyKey = `Software\Microsoft\Windows\CurrentVersion\Policies\System`

// taskMgrState is what was changed (taskMgrPath): SID -> value -> its
// value before (nil: none).
type taskMgrState struct {
	Original map[string]map[string]*uint32 `json:"original"`
}

var (
	taskMgrPath = filepath.Join(platform.DataDir, "task-manager-policies.json")
	taskMgrMu   sync.Mutex
)

// What it reads and changes; replaced in tests. A hive is its key's name
// under HKEY_USERS: a signed-in person's SID, or a hive file loaded for
// uninstall.
var (
	signedInPeople = func() ([]string, error) {
		names, err := registry.USERS.ReadSubKeyNames(-1)
		if err != nil {
			return nil, err
		}
		var out []string
		for _, n := range names {
			if strings.HasPrefix(n, "S-1-5-21-") && !strings.HasSuffix(n, "_Classes") {
				out = append(out, n)
			}
		}
		return out, nil
	}
	readUserPolicy = func(hive, name string) (*uint32, error) {
		k, err := registry.OpenKey(registry.USERS, hive+`\`+userPolicyKey, registry.QUERY_VALUE)
		if errors.Is(err, registry.ErrNotExist) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		defer k.Close()
		v, _, err := k.GetIntegerValue(name)
		if errors.Is(err, registry.ErrNotExist) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		n := uint32(v)
		return &n, nil
	}
	writeUserPolicy = func(hive, name string, v *uint32) error {
		k, _, err := registry.CreateKey(registry.USERS, hive+`\`+userPolicyKey, registry.SET_VALUE)
		if err != nil {
			return err
		}
		defer k.Close()
		if v == nil {
			if err := k.DeleteValue(name); err != nil && !errors.Is(err, registry.ErrNotExist) {
				return err
			}
			return nil
		}
		return k.SetDWordValue(name, *v)
	}
	// loadPersonHive loads a person's hive file (not signed in) and returns
	// its name under HKEY_USERS and the unload.
	loadPersonHive = loadHiveFile
)

func loadTaskMgr() (taskMgrState, bool) {
	var s taskMgrState
	data, err := os.ReadFile(taskMgrPath)
	if err != nil {
		return s, false
	}
	_ = json.Unmarshal(data, &s)
	return s, true
}

func saveTaskMgr(s taskMgrState) error {
	data, _ := json.Marshal(s)
	return atomicWriteFile(taskMgrPath, data, 0o600)
}

// SyncTaskManagerPolicies sets the policies while on (tamper protection's
// task managers setting and anything locked) and puts them back once off.
// It returns what it set again that someone had taken out during a lock.
func SyncTaskManagerPolicies(on bool) ([]string, error) {
	if !platform.Privileged() {
		return nil, nil
	}
	return syncTaskMgr(on)
}

func syncTaskMgr(on bool) ([]string, error) {
	taskMgrMu.Lock()
	defer taskMgrMu.Unlock()
	s, had := loadTaskMgr()
	if !on && !had {
		return nil, nil
	}
	if s.Original == nil {
		s.Original = map[string]map[string]*uint32{}
	}
	people, err := signedInPeople()
	if err != nil {
		return nil, err
	}
	var firstErr error
	keep := func(err error) {
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if !on {
		for _, sid := range people {
			keep(putTaskMgrBack(s, sid, sid))
		}
		return nil, finishTaskMgr(s, firstErr)
	}
	one := uint32(1)
	var fixed []string
	for _, sid := range people {
		for _, name := range taskMgrPolicies {
			cur, err := readUserPolicy(sid, name)
			if err != nil {
				keep(fmt.Errorf("%s of %s: %w", name, sidName(sid), err))
				continue
			}
			if cur != nil && *cur == 1 {
				continue
			}
			_, noted := s.Original[sid][name]
			if !noted {
				if s.Original[sid] == nil {
					s.Original[sid] = map[string]*uint32{}
				}
				s.Original[sid][name] = cur
				if err := saveTaskMgr(s); err != nil {
					keep(err)
					delete(s.Original[sid], name)
					continue
				}
			}
			if err := writeUserPolicy(sid, name, &one); err != nil {
				keep(fmt.Errorf("%s of %s: %w", name, sidName(sid), err))
				continue
			}
			if noted {
				fixed = append(fixed, fmt.Sprintf("%s's %s policy taken out during a lock (set again)", sidName(sid), name))
			}
		}
	}
	return fixed, firstErr
}

// putTaskMgrBack gives sid's values (in hive) back, dropping each from s.
func putTaskMgrBack(s taskMgrState, sid, hive string) error {
	var firstErr error
	for name, v := range s.Original[sid] {
		if err := writeUserPolicy(hive, name, v); err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("putting back %s of %s: %w", name, sidName(sid), err)
			}
			continue
		}
		delete(s.Original[sid], name)
	}
	if len(s.Original[sid]) == 0 {
		delete(s.Original, sid)
	}
	return firstErr
}

// finishTaskMgr removes the state once all is back, else saves what's left.
func finishTaskMgr(s taskMgrState, err error) error {
	if len(s.Original) == 0 {
		if rmErr := os.Remove(taskMgrPath); rmErr != nil && !os.IsNotExist(rmErr) {
			return rmErr
		}
		return err
	}
	if saveErr := saveTaskMgr(s); err == nil {
		err = saveErr
	}
	return err
}

// RemoveTaskManagerPolicies puts back every person's values (uninstall):
// signed-in people's in their hive, the others' in their hive file.
func RemoveTaskManagerPolicies() error {
	if !platform.Privileged() {
		return nil
	}
	return removeTaskMgr()
}

func removeTaskMgr() error {
	if _, err := syncTaskMgr(false); err != nil {
		return err
	}
	taskMgrMu.Lock()
	defer taskMgrMu.Unlock()
	s, had := loadTaskMgr()
	if !had {
		return nil
	}
	var firstErr error
	sids := make([]string, 0, len(s.Original))
	for sid := range s.Original {
		sids = append(sids, sid)
	}
	slices.Sort(sids)
	for _, sid := range sids {
		hive, unload, err := loadPersonHive(sid)
		if err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("%s's settings: %w", sidName(sid), err)
			}
			continue
		}
		err = putTaskMgrBack(s, sid, hive)
		unload()
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return finishTaskMgr(s, firstErr)
}

var (
	procRegLoadKeyW   = windows.NewLazySystemDLL("advapi32.dll").NewProc("RegLoadKeyW")
	procRegUnLoadKeyW = windows.NewLazySystemDLL("advapi32.dll").NewProc("RegUnLoadKeyW")
)

// loadHiveFile loads sid's NTUSER.DAT (its profile in ProfileList) under
// HKEY_USERS\kc9k-<sid>, for a person not signed in.
func loadHiveFile(sid string) (string, func(), error) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, profileListKey+`\`+sid, registry.QUERY_VALUE)
	if err != nil {
		return "", nil, err
	}
	dir := regExpandPath(k, "ProfileImagePath")
	k.Close()
	if dir == "" {
		return "", nil, errors.New("no profile folder")
	}
	_ = winapi.EnablePrivilege("SeRestorePrivilege")
	_ = winapi.EnablePrivilege("SeBackupPrivilege")
	hive := "kc9k-" + sid
	name, _ := windows.UTF16PtrFromString(hive)
	file, _ := windows.UTF16PtrFromString(filepath.Join(dir, "NTUSER.DAT"))
	if r, _, _ := procRegLoadKeyW.Call(uintptr(registry.USERS), uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(file))); r != 0 {
		return "", nil, fmt.Errorf("loading %s: %w", filepath.Join(dir, "NTUSER.DAT"), windows.Errno(r))
	}
	return hive, func() { procRegUnLoadKeyW.Call(uintptr(registry.USERS), uintptr(unsafe.Pointer(name))) }, nil
}
