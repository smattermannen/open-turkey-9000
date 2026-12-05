package enforce

// sys_windows.go — the clocks and the apply lock on Windows.

import (
	"log"
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"github.com/smattermannen/kc9k/internal/blocker"
	"github.com/smattermannen/kc9k/internal/db"
	"github.com/smattermannen/kc9k/internal/winagent"
	"golang.org/x/sys/windows"
)

var (
	modkernel32                    = windows.NewLazySystemDLL("kernel32.dll")
	procQueryUnbiasedInterruptTime = modkernel32.NewProc("QueryUnbiasedInterruptTime")
)

// unbiasedSinceBoot is the time since boot without sleep and hibernation.
func unbiasedSinceBoot() (time.Duration, bool) {
	var t uint64 // 100 ns units
	if r, _, _ := procQueryUnbiasedInterruptTime.Call(uintptr(unsafe.Pointer(&t))); r == 0 {
		return 0, false
	}
	return time.Duration(t) * 100, true
}

// sleptSeconds is how long the computer has slept since boot: the tick
// count counts sleep, the unbiased interrupt time doesn't. A variable for
// tests.
var sleptSeconds = func() int64 {
	awake, ok := unbiasedSinceBoot()
	if !ok {
		return 0
	}
	return int64((windows.DurationSinceBoot() - awake) / time.Second)
}

// bootClock is the time since boot, sleep included (GetTickCount64).
func bootClock() (time.Duration, bool) {
	return windows.DurationSinceBoot(), true
}

// applyLockPath is next to the database, in the service's own folder.
var applyLockPath = filepath.Join(os.Getenv("ProgramData"), "kc9k", "apply.lock")

// applyLock makes the service and the CLI take turns writing the layers
// (see the Linux one). Without access to the lock file, as in tests, there
// is nothing to coordinate with.
func applyLock() func() {
	file, err := os.OpenFile(applyLockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return func() {}
	}
	var ol windows.Overlapped
	if err := windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK, 0, 1, 0, &ol); err != nil {
		file.Close()
		return func() {}
	}
	return func() { file.Close() }
}

// platformTaskManagers are Windows' task managers (tamper protection
// "task-managers": closed while anything is locked). Task Manager and the
// Registry Editor are also refused by Windows' own policies
// (blocker.SyncTaskManagerPolicies, W60 (8)); the tools that stop
// services or change what keeps KC9K running (sc, bcdedit, schtasks,
// taskkill, reagentc, msconfig, mmc) are harmless without an
// administrator (strict mode, W60 (1)).
var platformTaskManagers = []string{"taskmgr", "procexp", "procexp64", "procexp64a", "processhacker",
	"systeminformer", "procmon", "procmon64", "resmon", "perfmon", "autoruns", "autoruns64", "pskill", "pskill64"}

func init() {
	// Windows' USB image writers (factory reset protection).
	ResetGuardApps = append(ResetGuardApps, "rufus", "balenaetcher", "ventoy2disk", "mediacreationtool",
		"mediacreationtoolw1022h2", "win32diskimager", "rpi-imager", "unetbootin", "universal-usb-installer")
	circadianForgetBacklights = blocker.ForgetBacklights
}

// taskManagersOn reports whether task managers are blocked now: tamper
// protection's task managers setting on and anything locked.
func taskManagersOn(d *db.DB, trusted int64) (bool, error) {
	v, err := d.GetSetting(SettingTaskManagers)
	if err != nil || v != "on" {
		return false, err
	}
	return AnyLock(d, time.Now(), trusted)
}

// timeRightsOn reports whether time and date changes are blocked now:
// tamper protection's clock setting on and anything locked.
func timeRightsOn(d *db.DB, trusted int64) (bool, error) {
	v, err := d.GetSetting(db.SettingTamperClock)
	if err != nil || v != "on" {
		return false, err
	}
	return AnyLock(d, time.Now(), trusted)
}

// bootSyncAt is when the boot settings last failed to sync: they wait a
// minute (each try may start reagentc or bcdedit).
var bootSyncAt time.Time

func bootSyncHeld() bool { return time.Since(bootSyncAt) < time.Minute }
func holdBootSync()      { bootSyncAt = time.Now() }

// agentRestarts is the session agents started again so far, counted.
var agentRestarts int64

// guardPlatform puts back the service's protection and counts each thing
// found changed as a bypass (§3.10); factory reset protection turns the
// recovery environment off while it acts.
func guardPlatform(d *db.DB, trusted int64) {
	var fixed []string
	fixed = append(fixed, blocker.GuardService()...)
	blocker.StrictRepairs.Lock()
	fixed = append(fixed, blocker.StrictRepairs.What...)
	blocker.StrictRepairs.What = nil
	blocker.StrictRepairs.Unlock()
	if m := winagent.Default; m != nil {
		if n := m.Restarts.Load(); n > agentRestarts {
			agentRestarts = n
			fixed = append(fixed, "a session agent was ended")
		}
	}
	// The recovery environment and boot menu, for factory reset protection
	// and no-escape (W60 (6)); a failed read changes nothing, a failure
	// waits a minute (W50).
	if noEscape, err := d.GetSetting(SettingNoEscape); err != nil {
		log.Printf("tamper: boot settings: %v", err)
	} else if !bootSyncHeld() {
		again, err := blocker.SyncBoot(resetGuardActive(d, trusted), noEscape == "on")
		if err != nil {
			log.Printf("tamper: boot settings: %v", err)
			holdBootSync()
		}
		fixed = append(fixed, again...)
	}
	// Block time and date changes, while anything is locked: people lose
	// the time rights, Settings its Date & time page (W60 (2)). A failed
	// read changes nothing.
	if on, err := timeRightsOn(d, trusted); err != nil {
		log.Printf("tamper: time rights: %v", err)
	} else {
		again, err := blocker.SyncTimeRights(on)
		if err != nil {
			log.Printf("tamper: time rights: %v", err)
		}
		fixed = append(fixed, again...)
	}
	// Block task managers, while anything is locked: Windows' own Task
	// Manager and Registry Editor policies for each person (W60 (8)).
	if on, err := taskManagersOn(d, trusted); err != nil {
		log.Printf("tamper: task manager policies: %v", err)
	} else {
		again, err := blocker.SyncTaskManagerPolicies(on)
		if err != nil {
			log.Printf("tamper: task manager policies: %v", err)
		}
		fixed = append(fixed, again...)
	}
	for _, what := range fixed {
		log.Printf("tamper: put back %s", what)
		logEventFor(d, db.EventTamper, activeNames(d), what+" (put back)")
	}
}
