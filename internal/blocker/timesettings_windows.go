package blocker

// timesettings_windows.go — tamper protection's "block time and date
// changes" on Windows while anything is locked (SPEC §6 2026-12-05):
// Windows' time settings are closed when they open. The Settings app on its
// Date & time page (found by the session agent) is asked to close (Settings
// is Windows' own: never ended); the Date and Time control panel
// (timedate.cpl, run by rundll32 or control) is ended. Logged, not
// counted: opening them changes nothing. Locks already run on trusted
// time, which ignores the clock.

import (
	"log"
	"strings"
	"sync"

	"github.com/smattermannen/kc9k/internal/winagent"
)

// timeDateHosts are the programs that show the Date and Time control panel.
var timeDateHosts = map[string]bool{"rundll32": true, "control": true}

// timeDateApplet reports whether a host's command line opens the Date and
// Time control panel.
func timeDateApplet(args []string) bool {
	for _, a := range args {
		if strings.Contains(strings.ToLower(a), "timedate.cpl") {
			return true
		}
	}
	return false
}

// timeSettingsHWNDs are the windows session's agent reported that are
// Settings' own: the page's process is SystemSettings, in that session.
func timeSettingsHWNDs(wins []winagent.Window, procs map[uint32]*winProc, session uint32) []uintptr {
	var out []uintptr
	for _, w := range wins {
		if p := procs[w.PID]; p != nil && p.Name == "systemsettings" && p.Session == session {
			out = append(out, w.HWND)
		}
	}
	return out
}

// timeSettingsErrs is each session's last agent error, logged once.
var timeSettingsErrs = struct {
	sync.Mutex
	m map[uint32]string
}{m: map[uint32]string{}}

func noteTimeSettingsErr(session uint32, err error) {
	timeSettingsErrs.Lock()
	defer timeSettingsErrs.Unlock()
	if err == nil {
		delete(timeSettingsErrs.m, session)
		return
	}
	if timeSettingsErrs.m[session] != err.Error() {
		timeSettingsErrs.m[session] = err.Error()
		log.Printf("tamper: time settings in session %d: %v", session, err)
	}
}

// CloseTimeSettings closes Windows' time settings wherever they are open
// and says what it closed.
func CloseTimeSettings() []string {
	procs := processSnapshot()
	var closed []string
	for _, p := range procs {
		if !timeDateHosts[p.Name] || !timeDateApplet(commandLine(p.PID)) {
			continue
		}
		if err := killNamedProcess(p); err != nil {
			log.Printf("tamper: Date and Time control panel (pid %d): %v", p.PID, err)
			continue
		}
		closed = append(closed, "the Date and Time control panel")
	}
	for _, s := range deskSessions() {
		var wins []winagent.Window
		err := winagent.Call(s.ID, winagent.OpTimeSettings, nil, &wins)
		noteTimeSettingsErr(s.ID, err)
		if err != nil {
			continue
		}
		hwnds := timeSettingsHWNDs(wins, procs, s.ID)
		if len(hwnds) == 0 {
			continue
		}
		if err := winagent.Call(s.ID, winagent.OpClose, winagent.CloseArgs{HWNDs: hwnds}, nil); err != nil {
			log.Printf("tamper: closing Settings in session %d: %v", s.ID, err)
			continue
		}
		closed = append(closed, "Settings' Date & time page")
	}
	return closed
}
