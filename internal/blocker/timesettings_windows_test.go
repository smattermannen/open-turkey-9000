package blocker

import (
	"reflect"
	"testing"

	"github.com/smattermannen/kc9k/internal/winagent"
)

// The Date and Time control panel, however it is started; other applets
// and programs are left alone.
func TestWinGuardTimeDateApplet(t *testing.T) {
	for _, c := range []struct {
		args []string
		want bool
	}{
		{[]string{`C:\Windows\system32\rundll32.exe`, `shell32.dll,Control_RunDLL`, `C:\Windows\system32\timedate.cpl`}, true},
		{[]string{`rundll32.exe`, `shell32.dll,Control_RunDLL`, `"C:\WINDOWS\System32\TIMEDATE.CPL",,0`}, true},
		{[]string{`control`, `timedate.cpl`}, true},
		{[]string{`rundll32.exe`, `shell32.dll,Control_RunDLL`, `C:\Windows\system32\intl.cpl`}, false},
		{nil, false},
	} {
		if got := timeDateApplet(c.args); got != c.want {
			t.Errorf("%q: %v, want %v", c.args, got, c.want)
		}
	}
	for _, name := range []string{"rundll32", "control"} {
		if !timeDateHosts[name] {
			t.Errorf("%s shows control panels", name)
		}
	}
}

// Only windows whose page is SystemSettings' own, in the agent's session,
// are closed: an agent can't name another program's window.
func TestWinGuardTimeSettingsHWNDs(t *testing.T) {
	procs := map[uint32]*winProc{
		10: {PID: 10, Name: "systemsettings", Session: 1},
		11: {PID: 11, Name: "systemsettings", Session: 2},
		12: {PID: 12, Name: "notepad", Session: 1},
	}
	wins := []winagent.Window{{HWND: 100, PID: 10}, {HWND: 101, PID: 11}, {HWND: 102, PID: 12}, {HWND: 103, PID: 99}}
	if got := timeSettingsHWNDs(wins, procs, 1); !reflect.DeepEqual(got, []uintptr{100}) {
		t.Fatalf("got %v, want [100]", got)
	}
}
