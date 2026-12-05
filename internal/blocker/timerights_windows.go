package blocker

// timerights_windows.go — tamper protection's "block time and date
// changes" on Windows while anything is locked (SPEC §6 2026-12-05,
// later; ROADMAP W60 (2)): people lose the user rights "Change the time
// zone" and "Change the system time", their running programs at once, so
// Windows refuses every way (Settings, the control panel, tzutil,
// PowerShell); Settings' Date & time page is hidden. Windows' time service
// (LOCAL SERVICE), SYSTEM and services keep the rights. What is taken is
// noted before it goes and put back when nothing is locked; programs that
// ran meanwhile get the rights back at the next sign-in. Taken back during
// a lock (an administrator gives a right again, shows the page) is undone
// and counted.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/smattermannen/kc9k/internal/platform"
	"github.com/smattermannen/kc9k/internal/winapi"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// timePrivileges are "Change the time zone" and "Change the system time".
var timePrivileges = []string{"SeTimeZonePrivilege", "SeSystemtimePrivilege"}

// timeRights is what was taken (timeRightsPath).
type timeRights struct {
	Rights     map[string][]string `json:"rights"`      // SID -> rights taken
	PageNoted  bool                `json:"page_noted"`  // SettingsPageVisibility changed
	PageBefore *string             `json:"page_before"` // its value before; nil: none
}

const (
	explorerPolicyKey = `SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\Explorer`
	pageVisibility    = "SettingsPageVisibility"
	timePage          = "dateandtime" // ms-settings:dateandtime
)

var (
	timeRightsPath = filepath.Join(platform.DataDir, "time-rights.json")
	timeRightsMu   sync.Mutex
	// timeTokens are people's processes whose tokens lost the rights: pid
	// -> start time.
	timeTokens = map[uint32]time.Time{}
)

// What it reads and changes; replaced in tests.
var (
	rightHolders = winapi.AccountsWithRight
	setRights    = func(sidText string, rights []string, add bool) error {
		sid, err := windows.StringToSid(sidText)
		if err != nil {
			return err
		}
		return winapi.SetAccountRights(sid, rights, add)
	}
	readPageVisibility = func() (string, bool, error) {
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, explorerPolicyKey, registry.QUERY_VALUE)
		if errors.Is(err, registry.ErrNotExist) {
			return "", false, nil
		}
		if err != nil {
			return "", false, err
		}
		defer k.Close()
		v, _, err := k.GetStringValue(pageVisibility)
		if errors.Is(err, registry.ErrNotExist) {
			return "", false, nil
		}
		return v, err == nil, err
	}
	writePageVisibility = func(v *string) error {
		k, _, err := registry.CreateKey(registry.LOCAL_MACHINE, explorerPolicyKey, registry.SET_VALUE)
		if err != nil {
			return err
		}
		defer k.Close()
		if v == nil {
			if err := k.DeleteValue(pageVisibility); err != nil && !errors.Is(err, registry.ErrNotExist) {
				return err
			}
			return nil
		}
		return k.SetStringValue(pageVisibility, *v)
	}
	stripTimeTokens = func() { stripPrivileges(timeTokens, timePrivileges) }
)

// keepsTimeRights reports whether sid keeps the rights: SYSTEM, LOCAL
// SERVICE (Windows' time service), NETWORK SERVICE and services.
func keepsTimeRights(sid string) bool {
	switch sid {
	case "S-1-5-18", "S-1-5-19", "S-1-5-20":
		return true
	}
	return strings.HasPrefix(sid, "S-1-5-80-")
}

// hideTimePage is SettingsPageVisibility's value with the Date & time page
// hidden: added to a hide: list, taken from a showonly: list; any other
// value is replaced. A showonly: list of that page alone becomes hide:.
func hideTimePage(v string) string {
	low := strings.ToLower(strings.TrimSpace(v))
	pages := func(list string) []string {
		var out []string
		for _, p := range strings.Split(list, ";") {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
		return out
	}
	has := func(list []string) bool {
		return slices.ContainsFunc(list, func(p string) bool { return strings.EqualFold(p, timePage) })
	}
	switch {
	case strings.HasPrefix(low, "hide:"):
		list := pages(strings.TrimSpace(v)[len("hide:"):])
		if has(list) {
			return v
		}
		return "hide:" + strings.Join(append(list, timePage), ";")
	case strings.HasPrefix(low, "showonly:"):
		list := pages(strings.TrimSpace(v)[len("showonly:"):])
		if !has(list) {
			return v
		}
		list = slices.DeleteFunc(list, func(p string) bool { return strings.EqualFold(p, timePage) })
		if len(list) == 0 {
			return "hide:" + timePage
		}
		return "showonly:" + strings.Join(list, ";")
	}
	return "hide:" + timePage
}

func loadTimeRights() (timeRights, bool) {
	var s timeRights
	data, err := os.ReadFile(timeRightsPath)
	if err != nil {
		return s, false
	}
	_ = json.Unmarshal(data, &s)
	return s, true
}

func saveTimeRights(s timeRights) error {
	data, _ := json.Marshal(s)
	return atomicWriteFile(timeRightsPath, data, 0o600)
}

// SyncTimeRights takes the time rights and the Date & time page while on
// (tamper protection's clock setting and anything locked) and puts them
// back once off. It returns what it took again that someone had put back
// during a lock (none on its first pass).
func SyncTimeRights(on bool) ([]string, error) {
	if !platform.Privileged() {
		return nil, nil
	}
	return syncTimeRights(on)
}

func syncTimeRights(on bool) ([]string, error) {
	timeRightsMu.Lock()
	defer timeRightsMu.Unlock()
	s, had := loadTimeRights()
	if !on {
		if !had {
			return nil, nil
		}
		return nil, putTimeRightsBack(s)
	}
	if s.Rights == nil {
		s.Rights = map[string][]string{}
	}
	var firstErr error
	keep := func(err error) {
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if !had {
		if err := saveTimeRights(s); err != nil {
			return nil, err
		}
	}
	var fixed []string
	for _, right := range timePrivileges {
		holders, err := rightHolders(right)
		keep(err)
		for _, sid := range holders {
			if keepsTimeRights(sid) {
				continue
			}
			taken := slices.Contains(s.Rights[sid], right)
			if !taken {
				s.Rights[sid] = append(s.Rights[sid], right)
				if err := saveTimeRights(s); err != nil {
					keep(err)
					continue
				}
			}
			if err := setRights(sid, []string{right}, false); err != nil {
				keep(fmt.Errorf("taking %s from %s: %w", right, sidName(sid), err))
				continue
			}
			if had && taken {
				fixed = append(fixed, fmt.Sprintf("the right %s given back to %s during a lock (taken again)", right, sidName(sid)))
			}
		}
	}
	if cur, exists, err := readPageVisibility(); err != nil {
		keep(err)
	} else if want := hideTimePage(cur); want != cur {
		noted := s.PageNoted
		if !noted {
			s.PageNoted = true
			if exists {
				s.PageBefore = &cur
			}
			if err := saveTimeRights(s); err != nil {
				return fixed, err
			}
		}
		if err := writePageVisibility(&want); err != nil {
			keep(err)
		} else if had && noted {
			fixed = append(fixed, "Settings' Date & time page shown during a lock (hidden again)")
		}
	}
	stripTimeTokens()
	return fixed, firstErr
}

// putTimeRightsBack gives the rights back and the page its value; the
// state goes once all is back, else what is left is tried next cycle.
func putTimeRightsBack(s timeRights) error {
	var firstErr error
	for sid, rights := range s.Rights {
		if err := setRights(sid, rights, true); err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("giving %s back its time rights: %w", sidName(sid), err)
			}
			continue
		}
		delete(s.Rights, sid)
	}
	if s.PageNoted {
		if err := writePageVisibility(s.PageBefore); err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("showing Settings' Date & time page again: %w", err)
			}
		} else {
			s.PageNoted, s.PageBefore = false, nil
		}
	}
	clear(timeTokens)
	if firstErr != nil {
		_ = saveTimeRights(s)
		return firstErr
	}
	return os.Remove(timeRightsPath)
}

// RemoveTimeRights puts back what SyncTimeRights took (uninstall).
func RemoveTimeRights() error {
	_, err := SyncTimeRights(false)
	return err
}

// stripPrivileges removes privileges from every person's running
// process's token, once per process (done: pid -> start time).
func stripPrivileges(done map[uint32]time.Time, privileges []string) {
	procs := processSnapshot()
	for pid, at := range done {
		if p := procs[pid]; p == nil || !p.Started.Equal(at) {
			delete(done, pid)
		}
	}
	luids := privilegeLUIDs(privileges)
	for _, p := range procs {
		if !p.person() {
			continue
		}
		if at, ok := done[p.PID]; ok && at.Equal(p.Started) {
			continue
		}
		if err := stripToken(p.PID, luids); err == nil {
			done[p.PID] = p.Started
		}
	}
}

// privilegeLUIDs are the privileges' local IDs.
func privilegeLUIDs(names []string) map[windows.LUID]bool {
	out := map[windows.LUID]bool{}
	for _, name := range names {
		var luid windows.LUID
		p, _ := windows.UTF16PtrFromString(name)
		if windows.LookupPrivilegeValue(nil, p, &luid) == nil {
			out[luid] = true
		}
	}
	return out
}

// stripToken removes the privileges (SE_PRIVILEGE_REMOVED: for good) from
// a process's token.
func stripToken(pid uint32, luids map[windows.LUID]bool) error {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	var tok windows.Token
	if err := windows.OpenProcessToken(h, windows.TOKEN_QUERY|windows.TOKEN_ADJUST_PRIVILEGES, &tok); err != nil {
		return err
	}
	defer tok.Close()
	var n uint32
	_ = windows.GetTokenInformation(tok, windows.TokenPrivileges, nil, 0, &n)
	if n == 0 {
		return fmt.Errorf("no privileges read")
	}
	buf := make([]byte, n)
	if err := windows.GetTokenInformation(tok, windows.TokenPrivileges, &buf[0], n, &n); err != nil {
		return err
	}
	privs := (*windows.Tokenprivileges)(unsafe.Pointer(&buf[0]))
	for _, la := range privs.AllPrivileges() {
		if !luids[la.Luid] {
			continue
		}
		state := windows.Tokenprivileges{PrivilegeCount: 1}
		state.Privileges[0] = windows.LUIDAndAttributes{Luid: la.Luid, Attributes: windows.SE_PRIVILEGE_REMOVED}
		if err := windows.AdjustTokenPrivileges(tok, false, &state, 0, nil, nil); err != nil {
			return err
		}
	}
	return nil
}
