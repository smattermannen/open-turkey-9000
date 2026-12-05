package blocker

// strict_windows.go — strict mode on Windows = no administrators (SPEC §6
// 2026-12-05, later; ROADMAP W60 (1)). Linux's strict mode takes root
// away; here, while strict mode acts, every account leaves Administrators
// (the built-in Administrator, which can't, is turned off), and the
// people signed in at its start are signed out once, told 60 s ahead:
// Windows gives a sign-in its groups. Windows itself then refuses what
// an administrator would stop KC9K with (its service, files and keys,
// services, tasks and WMI as SYSTEM, installers, privileges, accounts).
// KC9K's pipe still takes the commands of those taken out (winsvc), as
// Linux's lockdown keeps `sudo kc9k`. All is put back when strict mode
// ends (from the next sign-in). An account put in Administrators
// meanwhile is taken out and counted, and so is the built-in
// Administrator turned on. Noexec (noexec_windows.go) and closing
// virtual machines (below) stay; the earlier build's deny entries and
// extras are taken out (strictlegacy_windows.go).

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/smattermannen/kc9k/internal/platform"
	"github.com/smattermannen/kc9k/internal/winapi"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

// noAdmins is strict mode's state (platform.StrictAdminsPath).
type noAdmins struct {
	platform.StrictAdmins           // Taken: SIDs taken out of Administrators, put back after
	Since                 int64     `json:"since"`
	AdminOff              string    `json:"admin_off,omitempty"` // the built-in Administrator, on at the start
	SignOutAt             int64     `json:"sign_out_at"`
	Sessions              []session `json:"sessions"` // signed in at the start
	SignedOut             bool      `json:"signed_out"`
}

// session is one signed-in person.
type session struct {
	ID   uint32 `json:"id"`
	User string `json:"user"`
}

// signOutNotice is how long people are told ahead of their sign-out.
const signOutNotice = 60 * time.Second

// What no administrators reads and changes; replaced in tests (fakes for
// the group, the account, the sessions).
var (
	adminMembers       = winapi.AdministratorSIDs
	setAdminMember     = winapi.SetAdministratorsMember
	builtinAdmin       = winapi.BuiltinAdministrator
	setAccountDisabled = winapi.SetAccountDisabled
	strictSessions     = func() []session {
		var out []session
		for _, s := range deskSessions() {
			out = append(out, session{ID: s.ID, User: s.User})
		}
		return out
	}
	signOutSession = func(id uint32) error {
		if r, _, err := procWTSLogoffSession.Call(0, uintptr(id), 0); r == 0 {
			return err
		}
		return nil
	}
	announceSignOut = func(text string) { NotifyDesktop("Killer Chicken 9000: strict mode", text) }
	strictNow       = time.Now
	sidName         = func(sidText string) string {
		if sid, err := windows.StringToSid(sidText); err == nil {
			if name, domain, _, err := sid.LookupAccount(""); err == nil {
				if domain != "" {
					return domain + `\` + name
				}
				return name
			}
		}
		return sidText
	}
)

var noAdminsMu sync.Mutex

func loadNoAdmins() (noAdmins, bool) {
	var s noAdmins
	data, err := os.ReadFile(platform.StrictAdminsPath)
	if err != nil {
		return s, false
	}
	_ = json.Unmarshal(data, &s)
	return s, true
}

func saveNoAdmins(s noAdmins) error {
	data, _ := json.Marshal(s)
	return atomicWriteFile(platform.StrictAdminsPath, data, 0o600)
}

// StrictRepairs is what strict mode put back (an account put in
// Administrators, the built-in Administrator turned on); enforce counts
// each as a bypass, then resets it.
var StrictRepairs struct {
	sync.Mutex
	What []string
}

// ApplyLockdown makes strict mode act (user is Linux's; unused here).
func ApplyLockdown(user string) error {
	if !platform.Privileged() {
		return nil
	}
	_ = removeLegacyStrict()
	fixed, err := applyNoAdmins()
	if len(fixed) > 0 {
		StrictRepairs.Lock()
		StrictRepairs.What = append(StrictRepairs.What, fixed...)
		StrictRepairs.Unlock()
	}
	closeVirtualMachines()
	return err
}

// RemoveLockdown ends it: Software Restriction Policies, then the
// accounts back in Administrators. What fails is tried again next cycle.
func RemoveLockdown() error {
	if !platform.Privileged() {
		return nil
	}
	if err := removeSRP(); err != nil {
		log.Printf("strict: software restriction policies: %v", err)
	}
	_ = removeLegacyStrict()
	return removeNoAdmins()
}

// LockdownInstalled reports whether any of strict mode is in place.
func LockdownInstalled() bool {
	_, err := os.Stat(platform.StrictAdminsPath)
	return err == nil || legacyStrictLeft()
}

// applyNoAdmins takes everyone out of Administrators and the built-in
// Administrator off, and signs out once those signed in at the start; it
// returns what it put back (none on strict mode's first pass). What it is
// about to change is noted first, so a crash in between still puts it
// back (W58: rights were noted done before they went).
func applyNoAdmins() ([]string, error) {
	noAdminsMu.Lock()
	defer noAdminsMu.Unlock()
	s, ok := loadNoAdmins()
	fresh := !ok
	now := strictNow()
	if fresh {
		s = noAdmins{Since: now.Unix(), SignOutAt: now.Add(signOutNotice).Unix(), Sessions: strictSessions()}
		if err := saveNoAdmins(s); err != nil {
			return nil, err
		}
		if len(s.Sessions) > 0 {
			announceSignOut("Strict mode takes administrators' rights away. You will be signed out in 60 seconds: save your work.")
		}
	}
	var fixed []string
	var firstErr error
	keep := func(err error) {
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	admin, adminSID, adminErr := builtinAdmin()
	if adminErr != nil {
		log.Printf("strict: the built-in Administrator: %v", adminErr)
	}
	// A failed read changes nothing (W58: every account was turned off
	// when the list could not be read).
	members, err := adminMembers()
	keep(err)
	for _, sid := range members {
		if adminErr == nil && sid == adminSID {
			continue
		}
		if !slices.Contains(s.Taken, sid) {
			s.Taken = append(s.Taken, sid)
			if err := saveNoAdmins(s); err != nil {
				keep(err)
				continue
			}
		}
		if err := setAdminMember(sid, false); err != nil {
			keep(err)
			continue
		}
		if !fresh {
			fixed = append(fixed, "the account "+sidName(sid)+" put in Administrators during strict mode (taken out)")
		}
	}
	if adminErr == nil && !admin.Disabled {
		if fresh {
			s.AdminOff = admin.Name // on at the start: on again after
			keep(saveNoAdmins(s))
		}
		if err := setAccountDisabled(admin.Name, true); err != nil {
			keep(err)
		} else if !fresh {
			fixed = append(fixed, "the built-in Administrator turned on during strict mode (turned off)")
		}
	}
	if !s.SignedOut && now.Unix() >= s.SignOutAt {
		current := strictSessions()
		for _, was := range s.Sessions {
			if slices.Contains(current, was) {
				if err := signOutSession(was.ID); err != nil {
					log.Printf("strict: signing out %s (session %d): %v", was.User, was.ID, err)
				} else {
					log.Printf("strict: signed out %s (session %d): administrators' rights end at sign-in", was.User, was.ID)
				}
			}
		}
		s.SignedOut = true
		keep(saveNoAdmins(s))
	}
	return fixed, firstErr
}

// removeNoAdmins puts every account back in Administrators and the
// built-in Administrator on if it was; the state goes once all is back.
func removeNoAdmins() error {
	noAdminsMu.Lock()
	defer noAdminsMu.Unlock()
	s, ok := loadNoAdmins()
	if !ok {
		return nil
	}
	var firstErr error
	for _, sid := range s.Taken {
		if err := setAdminMember(sid, true); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("putting %s back in Administrators: %w", sidName(sid), err)
		}
	}
	if s.AdminOff != "" {
		if err := setAccountDisabled(s.AdminOff, false); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("turning the built-in Administrator on again: %w", err)
		}
	}
	if firstErr != nil {
		return firstErr
	}
	return os.Remove(platform.StrictAdminsPath)
}

// vmPrograms are people's virtual machine, WSL, Sandbox and container
// programs (W24).
var vmPrograms = map[string]bool{
	"wsl": true, "wslhost": true, "wslg": true, "wslrelay": true, "ubuntu": true, "ubuntu2204": true,
	"ubuntu2404": true, "debian": true, "kali": true, "opensuse-leap-15.6": true, "archlinux": true,
	"windowssandbox": true, "windowssandboxclient": true, "windowssandboxremotesession": true,
	"vmconnect": true, "virtualbox": true, "virtualboxvm": true, "vboxheadless": true, "vboxmanage": true,
	"vboxsvc": true, "vboxsds": true, "vmware": true, "vmware-vmx": true, "vmplayer": true, "vmrun": true,
	"docker desktop": true, "com.docker.backend": true, "com.docker.build": true, "docker": true,
	"dockerd": true, "podman": true, "podman desktop": true, "multipass": true, "multipassd": true,
	"vagrant": true, "qemu": true,
}

// vmServices run them; strict mode keeps them stopped.
const (
	windowsSvcStopped = svc.Stopped
	windowsSvcStop    = svc.Stop
)

var vmServices = []string{"LxssManager", "WSLService", "vmcompute", "vmms", "CmService", "docker",
	"com.docker.service", "VBoxSDS", "VMAuthdService", "Multipass"}

// isVMProcess reports whether p is a VM program to close: a person's VM
// program, WSL's bash (System32's, not Git's), any QEMU, or a Hyper-V VM's
// worker (which runs under the VM's own account).
func isVMProcess(p *winProc) bool {
	switch {
	case p.Name == "vmwp":
		return underSystemRoot(p.Exe)
	case !p.person():
		return false
	case vmPrograms[p.Name], strings.HasPrefix(p.Name, "qemu-system"):
		return true
	case p.Name == "bash":
		return underSystemRoot(p.Exe)
	}
	return false
}

// closeVirtualMachines closes them and stops their services.
func closeVirtualMachines() {
	procs := processSnapshot()
	children := childrenOf(procs)
	protected := protectedPIDs(procs)
	for _, p := range procs {
		if protected[p.PID] || !isVMProcess(p) {
			continue
		}
		tree := treeOf(p.PID, children)
		for i := len(tree) - 1; i >= 0; i-- {
			if tree[i] == p.PID {
				_ = killNamedProcess(p) // vmwp, WSL's bash: in System32
			} else {
				_ = killProcess(procs[tree[i]])
			}
		}
		log.Printf("strict: closed %s (pid %d): no virtual machines or containers during strict mode", p.Name, p.PID)
	}
	m, err := mgr.Connect()
	if err != nil {
		return
	}
	defer m.Disconnect()
	for _, name := range vmServices {
		svc, err := m.OpenService(name)
		if err != nil {
			continue
		}
		if st, err := svc.Query(); err == nil && st.State != windowsSvcStopped {
			if _, err := svc.Control(windowsSvcStop); err == nil {
				log.Printf("strict: stopped the %s service", name)
			}
		}
		svc.Close()
	}
}
