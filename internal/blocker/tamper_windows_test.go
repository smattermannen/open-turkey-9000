package blocker

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func TestWithDeny(t *testing.T) {
	denyFileACE := denyACEs("dir")[0]
	cases := []struct{ in, want string }{
		{"O:SYG:SYD:PAI(A;;FA;;;SY)(A;;0x1200a9;;;BU)", "O:SYG:SYD:PAI" + denyFileACE + "(A;;FA;;;SY)(A;;0x1200a9;;;BU)"},
		// Inherited entries come back by themselves: not written as explicit.
		{"O:BAD:AI(A;ID;FA;;;SY)(A;;FR;;;BU)", "O:BAD:AI" + denyFileACE + "(A;;FR;;;BU)"},
		// Already there: once only, first.
		{"D:(A;;FA;;;SY)" + denyFileACE, "D:" + denyFileACE + "(A;;FA;;;SY)"},
		// A SACL stays after the DACL.
		{"D:(A;;FA;;;SY)S:(AU;FA;FA;;;WD)", "D:" + denyFileACE + "(A;;FA;;;SY)S:(AU;FA;FA;;;WD)"},
	}
	for _, c := range cases {
		if got := withDeny(c.in, denyFileACE); got != c.want {
			t.Errorf("withDeny(%q) = %q; want %q", c.in, got, c.want)
		}
	}
}

func TestAccelToVK(t *testing.T) {
	for accel, want := range map[string][2]uint32{
		"<Primary><Alt>s": {0x3, 'S'}, "<Super>F9": {0x8, 0x78}, "<Shift>7": {0x4, '7'},
		// W59: the named keys, also as saved before in other spellings.
		"<Primary>Up": {0x2, 0x26}, "<Primary>comma": {0x2, 0xBC}, "<Alt>return": {0x1, 0x0D},
		"<Primary>Space": {0x2, 0x20}, "<Primary>KP_5": {0x2, 0x65}, "<Primary>Menu": {0x2, 0x5D},
	} {
		mods, vk, err := accelToVK(accel)
		if err != nil || mods != want[0] || vk != want[1] {
			t.Errorf("accelToVK(%q) = %x %x %v; want %x %x", accel, mods, vk, err, want[0], want[1])
		}
	}
	if _, _, err := accelToVK("<Primary>XF86Calculator"); err == nil {
		t.Error("an unknown key was taken")
	}
}

func TestUserProgram(t *testing.T) {
	drive := filepath.VolumeName(systemRoot())
	old := profileFolders
	defer func() { profileFolders = old }()
	profileFolders = func() []profileFolder {
		return []profileFolder{{Path: drive + `\Users\me`}, {Path: drive + `\Users\Public`, Public: true},
			{Path: `D:\Profiles\you`}} // W58: a profile moved elsewhere
	}
	scope := newNoexecScope([]string{drive + `\Users\me\Downloads\allowed`})
	for path, want := range map[string]bool{
		drive + `\Users\me\Downloads\portable-browser\browser.exe`:            true,
		drive + `\Users\me\Desktop\game.exe`:                                  true,
		drive + `\Users\me\game.exe`:                                          true,
		drive + `\Users\me\AppData\Local\Temp\setup\x.exe`:                    true,
		drive + `\Users\me\AppData\Local\Programs\Microsoft VS Code\Code.exe`: false,
		drive + `\Users\me\AppData\Local\Microsoft\OneDrive\OneDrive.exe`:     false,
		drive + `\Users\Public\AppData\x.exe`:                                 true,
		drive + `\Program Files\App\app.exe`:                                  false,
		drive + `\Users\me\Downloads\allowed\tool.exe`:                        false,
		`D:\Profiles\you\Downloads\tool.exe`:                                  true,
		`D:\Profiles\you\AppData\Roaming\app\app.exe`:                         false,
	} {
		if got := scope.userProgram(&winProc{Exe: path}); got != want {
			t.Errorf("userProgram(%s) = %v; want %v", path, got, want)
		}
	}
}

// W58: an exempt folder typed with its short name (RUNNER~1) was compared
// as typed, while SRP had its long form: its programs started, then were
// closed. Both forms of the folder and the program now match.
func TestWinNoexecShortNames(t *testing.T) {
	base := t.TempDir()
	long := filepath.Join(base, "A long profile name", "Downloads", "An exempt folder")
	if err := os.MkdirAll(long, 0o755); err != nil {
		t.Fatal(err)
	}
	short := shortPathOf(long)
	if short == "" || !strings.Contains(short, "~") {
		t.Skip("no 8.3 names on this volume")
	}
	long = longPath(long)
	profile := longPath(filepath.Join(base, "A long profile name"))
	old := profileFolders
	defer func() { profileFolders = old }()
	profileFolders = func() []profileFolder { return []profileFolder{{Path: profile}} }
	for _, c := range []struct{ exempt, exe string }{
		{short, long + `\tool.exe`},
		{long, short + `\tool.exe`},
		{short, short + `\tool.exe`},
	} {
		if newNoexecScope([]string{c.exempt}).userProgram(&winProc{Exe: c.exe}) {
			t.Errorf("exempt %s: %s taken as a user program", c.exempt, c.exe)
		}
	}
	if !newNoexecScope(nil).userProgram(&winProc{Exe: short + `\tool.exe`}) {
		t.Errorf("not exempt: %s not taken as a user program", short)
	}
}

func shortPathOf(path string) string {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return ""
	}
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n, err := windows.GetShortPathName(p, &buf[0], uint32(len(buf)))
	if err != nil || n == 0 || int(n) > len(buf) {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

// W58: profiles are read where Windows keeps them (ProfileList), this
// account's among them, Public marked.
func TestWinProfileFolders(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	home = longPath(home)
	var mine, public bool
	for _, p := range profileFolders() {
		if strings.EqualFold(p.Path, home) {
			mine = !p.Public
		}
		if p.Public {
			public = true
		}
		if strings.HasPrefix(strings.ToLower(p.Path), strings.ToLower(systemRoot())) {
			t.Errorf("a profile in Windows' folder: %s", p.Path)
		}
	}
	if !mine || !public {
		t.Errorf("profiles %v: this account's (%s) %v, Public %v", profileFolders(), home, mine, public)
	}
}

func TestWithoutACE(t *testing.T) {
	denyFileACE := denyACEs("dir")[0]
	in := "O:SYD:AI" + denyFileACE + "(A;;FA;;;SY)(A;ID;FR;;;BU)"
	if got, want := withoutACE(in, denyFileACE), "O:SYD:AI(A;;FA;;;SY)"; got != want {
		t.Errorf("withoutACE = %q; want %q", got, want)
	}
	if got := withoutACE("O:SYD:(A;;FA;;;SY)", denyFileACE); got != "O:SYD:(A;;FA;;;SY)" {
		t.Errorf("without the entry: %q", got)
	}
}

// Windows prints the deny entries in letters; both forms are found.
func TestCanonDeny(t *testing.T) {
	denyFileACE := denyACEs("dir")[0]
	c := canonACE(denyFileACE)
	if c == "" || c[0] != '(' {
		t.Fatalf("canonACE = %q", c)
	}
	in := "O:SYD:" + c + "(A;;FA;;;SY)"
	if got := withoutACE(in, denyFileACE); got != "O:SYD:(A;;FA;;;SY)" {
		t.Errorf("withoutACE(canonical) = %q", got)
	}
	if got := withDeny(in, denyFileACE); got != "O:SYD:"+denyFileACE+"(A;;FA;;;SY)" {
		t.Errorf("withDeny(canonical) = %q", got)
	}
	t.Logf("%s prints as %s", denyFileACE, c)
}

func TestDenyNotForServices(t *testing.T) {
	for _, kind := range []string{"dir", "file", "key"} {
		for _, ace := range denyACEs(kind) {
			if strings.Contains(ace, ";BA)") || strings.Contains(ace, ";SY)") || strings.Contains(ace, ";SU)") {
				t.Errorf("%s denies the service itself", ace)
			}
		}
	}
}

// W13: a normal boot is no recovery boot; Safe Mode's marker is what makes
// one (the runner never boots in Safe Mode: win-vm checks that).
func TestRecoveryBootWin(t *testing.T) {
	if SafeModeBoot() {
		t.Skip("this computer runs in Safe Mode")
	}
	if KernelCmdline() != "" {
		t.Errorf("KernelCmdline outside Safe Mode = %q", KernelCmdline())
	}
	old := SafeModeBoot
	SafeModeBoot = func() bool { return true }
	defer func() { SafeModeBoot = old }()
	if KernelCmdline() != "kc9k.nofreeze" {
		t.Errorf("KernelCmdline in Safe Mode = %q", KernelCmdline())
	}
}

// W19: the firmware WMI read script runs; a computer without a vendor's
// interface (the runner, a VM) has none, without an error.
func TestWinFirmwareStatusForReal(t *testing.T) {
	s, err := FirmwareLockStatus()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("firmware: drivers %v, password %v, %d settings", s.Drivers, s.Password, len(s.Settings))
}

// W5: a protected folder's security, as Windows prints it back (AI flag,
// inherited entries below), is the same as what was set.
func TestSameSecurity(t *testing.T) {
	if !sameSecurity("O:SYG:SYD:PAI(A;OICI;FA;;;SY)", dataSDDL) {
		t.Error("the data folder's own security counts as changed")
	}
	if !sameSecurity("O:SYG:SYD:PAI(A;OICI;0x1200a9;;;BU)(A;OICI;FA;;;SY)(A;OICI;0x1200a9;;;BA)", programSDDL) {
		t.Error("the program folder's security, entries in another order, counts as changed")
	}
	if sameSecurity("O:BAG:SYD:PAI(A;OICI;FA;;;SY)", dataSDDL) {
		t.Error("another owner counts as the same")
	}
	if sameSecurity("O:SYG:SYD:AI(A;OICI;FA;;;SY)", dataSDDL) {
		t.Error("an unprotected DACL counts as the same")
	}
	if sameSecurity("O:SYG:SYD:PAI(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)", dataSDDL) {
		t.Error("an added entry counts as the same")
	}
}

// W59: ParseAccel refuses at add a key Windows can't register; every
// named key it takes maps to a virtual key; one bad key saved before is
// left out of the sync, not the end of it.
func TestWinHotkeysParseAndSync(t *testing.T) {
	if _, err := ParseAccel("ctrl+alt+XF86Calculator"); err == nil {
		t.Error("a key Windows can't have was taken")
	}
	for lower, name := range namedKeys {
		accel, err := ParseAccel("ctrl+" + lower)
		if err != nil {
			t.Errorf("ParseAccel(ctrl+%s): %v", lower, err)
			continue
		}
		if accel != "<Primary>"+name {
			t.Errorf("ParseAccel(ctrl+%s) = %q", lower, accel)
		}
	}
	list, skipped := windowsHotkeys([]DesktopHotkey{
		{ID: 1, Accel: "<Primary><Alt>s"}, {ID: 2, Accel: "<Primary>XF86Calculator"}, {ID: 3, Accel: "<Primary>comma"},
	})
	if len(list) != 2 || list[0].ID != 1 || list[1].ID != 3 || len(skipped) != 1 {
		t.Errorf("synced %+v, left out %v; want 1 and 3, 2 left out", list, skipped)
	}
}
