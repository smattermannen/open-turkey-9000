package blocker

// circadian_windows.go — the circadian rhythm's devices on Windows
// (ROADMAP W6): gamma ramps, wallpapers, dark mode and external screens
// through each session's agent (they belong to the person's desktop);
// a laptop panel's backlight through \\.\LCD (WMI if it refuses); the
// sleep hook through the service's power events. Night light is read, not
// switched: Windows has no interface for it, and its settings blob is not
// KC9K's to rewrite.

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/smattermannen/kc9k/internal/platform"
	"github.com/smattermannen/kc9k/internal/winagent"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// enableGammaRange lets ramps go as far as a warm night needs: Windows
// otherwise refuses ramps far from plain (the setting f.lux and others
// use).
var enableGammaRange sync.Once

func gammaRange() {
	enableGammaRange.Do(func() {
		k, _, err := registry.CreateKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion\ICM`, registry.QUERY_VALUE|registry.SET_VALUE)
		if err != nil {
			return
		}
		defer k.Close()
		if v, _, err := k.GetIntegerValue("GdiIcmGammaRange"); err != nil || v != 256 {
			_ = k.SetDWordValue("GdiIcmGammaRange", 256)
		}
	})
}

// ReadGamma reads the ramps of every screen of every session (Other
// outranks Identity, which outranks Ours).
func ReadGamma(want RampFunc) GammaReading {
	result := GammaUnknown
	for _, s := range deskSessions() {
		if !s.Active {
			continue
		}
		var ramps []winagent.Ramp
		if winagent.Call(s.ID, winagent.OpGetGamma, nil, &ramps) != nil {
			continue
		}
		for _, r := range ramps {
			var this GammaReading
			switch {
			case want != nil && rampsMatch(want, r.Red, r.Green, r.Blue):
				this = GammaOurs
			case rampsMatch(identityRamp, r.Red, r.Green, r.Blue) || allZero(r.Red, r.Green, r.Blue):
				this = GammaIdentity
			default:
				this = GammaOther
			}
			if result == GammaUnknown || this > result {
				result = this
			}
		}
	}
	return result
}

// SetGamma sets ramp on every screen of every session at the screen and
// returns how many screens took it.
func SetGamma(ramp RampFunc) (int, error) {
	if ramp == nil {
		ramp = identityRamp
	}
	gammaRange()
	red, green, blue := ramp(256)
	total := 0
	var firstErr error
	for _, s := range deskSessions() {
		if !s.Active {
			continue
		}
		var n int
		if err := winagent.Call(s.ID, winagent.OpSetGamma, winagent.Ramp{Red: red, Green: green, Blue: blue}, &n); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		total += n
	}
	return total, firstErr
}

// reachSessions are the sessions r reaches (signed-out people can't be
// reached on Windows: their settings aren't loaded).
func reachSessions(r Reach) []deskSession {
	skip := map[string]bool{}
	for _, uid := range r.Skip {
		skip[uid] = true
	}
	var out []deskSession
	for _, s := range deskSessions() {
		if !skip[strconv.FormatInt(s.UID, 10)] {
			out = append(out, s)
		}
	}
	return out
}

// wallpaperShare is where wallpapers are put for people's desktops to
// read (the data folder is SYSTEM's alone).
var wallpaperShare = filepath.Join(platform.ShareDir, "wallpapers")

// shareWallpaper copies path where desktops can read it.
func shareWallpaper(path string) (string, error) {
	if err := os.MkdirAll(wallpaperShare, 0o755); err != nil {
		return "", err
	}
	target := filepath.Join(wallpaperShare, filepath.Base(path))
	src, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return "", err
	}
	if t, err := os.Stat(target); err == nil && t.Size() == info.Size() && !t.ModTime().Before(info.ModTime()) {
		return target, nil
	}
	tmp := target + ".tmp"
	dst, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		return "", err
	}
	dst.Close()
	return target, os.Rename(tmp, target)
}

// SetWallpaper puts the image at path on the desktops r reaches and
// returns their account IDs.
func SetWallpaper(path string, r Reach) ([]string, error) {
	shared, err := shareWallpaper(path)
	if err != nil {
		return nil, err
	}
	var reached []string
	var firstErr error
	for _, s := range reachSessions(r) {
		if err := winagent.Call(s.ID, winagent.OpSetWallpaper, shared, nil); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		reached = append(reached, strconv.FormatInt(s.UID, 10))
	}
	return reached, firstErr
}

// SetDarkMode switches the desktops r reaches to dark or light.
func SetDarkMode(dark bool, r Reach) ([]string, error) {
	var reached []string
	var firstErr error
	for _, s := range reachSessions(r) {
		if err := winagent.Call(s.ID, winagent.OpSetDark, dark, nil); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		reached = append(reached, strconv.FormatInt(s.UID, 10))
	}
	return reached, firstErr
}

// Keys of a DesktopLook on Windows.
const (
	lookWallpaper   = "wallpaper"
	lookAppsLight   = "apps-light"
	lookSystemLight = "system-light"
)

// ReadDesktopLook is each signed-in person's wallpaper and theme.
func ReadDesktopLook() DesktopLook {
	look := DesktopLook{}
	for _, s := range deskSessions() {
		var l winagent.Look
		if winagent.Call(s.ID, winagent.OpGetLook, nil, &l) != nil {
			continue
		}
		look[s.User] = map[string]string{lookWallpaper: l.Wallpaper,
			lookAppsLight: strconv.Itoa(l.AppsLight), lookSystemLight: strconv.Itoa(l.SystemLight)}
	}
	return look
}

// RestoreDesktopLook puts back what ReadDesktopLook read.
func RestoreDesktopLook(look DesktopLook) error {
	var firstErr error
	for _, s := range deskSessions() {
		values, ok := look[s.User]
		if !ok {
			continue
		}
		if w := values[lookWallpaper]; w != "" {
			if err := winagent.Call(s.ID, winagent.OpSetWallpaper, w, nil); err != nil && firstErr == nil {
				firstErr = err
			}
		}
		if v := values[lookAppsLight]; v == "0" || v == "1" {
			if err := winagent.Call(s.ID, winagent.OpSetDark, v == "0", nil); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

// NightLightOn reports whether Windows' Night light is on for someone at
// the screen.
func NightLightOn() bool {
	for _, s := range deskSessions() {
		var on bool
		if s.Active && winagent.Call(s.ID, winagent.OpNightLightOn, nil, &on) == nil && on {
			return true
		}
	}
	return false
}

// TurnOffNightLight: Windows offers no way to; the person does it.
func TurnOffNightLight() error {
	return fmt.Errorf("turn Night light off in Settings > System > Display: Windows lets no program switch it")
}

// Backlight is a laptop panel's backlight: \\.\LCD's brightness IOCTLs,
// or WMI's WmiMonitorBrightness for a panel that refuses them.
type Backlight struct {
	Name string
	Max  int
	wmi  bool
}

// \\.\LCD's IOCTLs (ntddvdeo.h: CTL_CODE(FILE_DEVICE_VIDEO, 0x125–0x127,
// METHOD_BUFFERED, FILE_ANY_ACCESS)) and DISPLAY_BRIGHTNESS's policies.
const (
	ioctlQuerySupportedBrightness = 0x230494
	ioctlQueryDisplayBrightness   = 0x230498
	ioctlSetDisplayBrightness     = 0x23049C
	displayPolicyAC               = 1
	displayPolicyDC               = 2
	displayPolicyBoth             = 3
)

// lcdIoctl sends one IOCTL to \\.\LCD (opened per call: nothing to keep
// across a wake or a display change).
func lcdIoctl(code uint32, in []byte, out []byte) (int, error) {
	name, _ := windows.UTF16PtrFromString(`\\.\LCD`)
	h, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return 0, fmt.Errorf(`\\.\LCD: %w`, err)
	}
	defer windows.CloseHandle(h)
	var inPtr, outPtr *byte
	if len(in) > 0 {
		inPtr = &in[0]
	}
	if len(out) > 0 {
		outPtr = &out[0]
	}
	var n uint32
	if err := windows.DeviceIoControl(h, code, inPtr, uint32(len(in)), outPtr, uint32(len(out)), &n, nil); err != nil {
		return 0, fmt.Errorf(`\\.\LCD: %w`, err)
	}
	return int(n), nil
}

// lcdLevel is the brightness in effect in a DISPLAY_BRIGHTNESS: DC's on
// battery, else AC's.
func lcdLevel(b [3]byte) int {
	if b[0]&displayPolicyDC != 0 && b[0]&displayPolicyAC == 0 {
		return int(b[2])
	}
	return int(b[1])
}

// nearestLevel is the supported level closest to level (all of 0–100
// when the panel names none).
func nearestLevel(supported []byte, level int) int {
	best, dist := level, 101
	for _, s := range supported {
		if s > 100 {
			continue
		}
		if d := max(int(s)-level, level-int(s)); d < dist {
			best, dist = int(s), d
		}
	}
	return best
}

// Seams for tests.
var (
	lcdRead = func() (int, error) {
		var b [3]byte
		n, err := lcdIoctl(ioctlQueryDisplayBrightness, nil, b[:])
		if err != nil {
			return 0, err
		}
		if n < 3 {
			return 0, fmt.Errorf(`\\.\LCD: %d bytes of brightness`, n)
		}
		return lcdLevel(b), nil
	}
	lcdWrite = func(level int) error {
		supported := make([]byte, 256)
		if n, err := lcdIoctl(ioctlQuerySupportedBrightness, nil, supported); err == nil {
			level = nearestLevel(supported[:n], level)
		}
		b := []byte{displayPolicyBoth, byte(level), byte(level)}
		_, err := lcdIoctl(ioctlSetDisplayBrightness, b, nil)
		return err
	}
	wmiRead = func() (int, error) {
		out, err := powershell(`(Get-CimInstance -Namespace root/wmi -ClassName WmiMonitorBrightness -ErrorAction Stop | Select-Object -First 1).CurrentBrightness`)
		if err != nil {
			return 0, err
		}
		s := strings.TrimSpace(string(out))
		if s == "" {
			return 0, fmt.Errorf("no panel")
		}
		return strconv.Atoi(s)
	}
	wmiWrite = func(level int) error {
		_, err := powershell(fmt.Sprintf(`Get-CimInstance -Namespace root/wmi -ClassName WmiMonitorBrightnessMethods -ErrorAction Stop | Invoke-CimMethod -MethodName WmiSetBrightness -Arguments @{Timeout=1; Brightness=%d} -ErrorAction Stop | Out-Null`, level))
		return err
	}
	wmiNow = time.Now
)

// The WMI panel's PowerShell is rare (W50): at most one per wmiEvery (a
// read in between gives the last level, a set in between is left to the
// next step); looked for again wmiLookEvery after none was found.
const (
	wmiEvery     = 5 * time.Second
	wmiLookEvery = 10 * time.Minute
)

var wmiPanel struct {
	sync.Mutex
	lastRun  time.Time // the last PowerShell
	lookedAt time.Time // the last look that found none
	found    bool
	level    int
}

// wmiCall runs f unless a PowerShell ran within wmiEvery.
func wmiCall(f func() error) (ran bool, err error) {
	wmiPanel.Lock()
	defer wmiPanel.Unlock()
	now := wmiNow()
	if !wmiPanel.lastRun.IsZero() && now.Sub(wmiPanel.lastRun) < wmiEvery {
		return false, nil
	}
	wmiPanel.lastRun = now
	return true, f()
}

// Backlights are the laptop panels whose brightness Windows sets: \\.\LCD's
// when it answers, else WMI's.
func Backlights() []Backlight {
	if _, err := lcdRead(); err == nil {
		return []Backlight{{Name: "panel", Max: 100}}
	}
	wmiPanel.Lock()
	found, lookedAt := wmiPanel.found, wmiPanel.lookedAt
	wmiPanel.Unlock()
	if !found {
		if !lookedAt.IsZero() && wmiNow().Sub(lookedAt) < wmiLookEvery {
			return nil
		}
		var level int
		ran, err := wmiCall(func() (e error) { level, e = wmiRead(); return })
		if !ran {
			return nil
		}
		wmiPanel.Lock()
		wmiPanel.found, wmiPanel.level = err == nil, level
		if err != nil {
			wmiPanel.lookedAt = wmiNow()
		}
		found = wmiPanel.found
		wmiPanel.Unlock()
	}
	if !found {
		return nil
	}
	return []Backlight{{Name: "panel", Max: 100, wmi: true}}
}

// Raw reads the panel's brightness (0-100).
func (b Backlight) Raw() (int, error) {
	if !b.wmi {
		return lcdRead()
	}
	var level int
	ran, err := wmiCall(func() (e error) { level, e = wmiRead(); return })
	wmiPanel.Lock()
	defer wmiPanel.Unlock()
	switch {
	case !ran:
		return wmiPanel.level, nil
	case err != nil:
		wmiPanel.found = false // gone (a display change): looked for again
		return 0, err
	}
	wmiPanel.level = level
	return level, nil
}

// SetRaw sets the panel's brightness (0-100).
func (b Backlight) SetRaw(level int) error {
	level = max(0, min(100, level))
	if !b.wmi {
		return lcdWrite(level)
	}
	ran, err := wmiCall(func() error { return wmiWrite(level) })
	wmiPanel.Lock()
	defer wmiPanel.Unlock()
	switch {
	case !ran:
		return nil
	case err != nil:
		wmiPanel.found = false
		return err
	}
	wmiPanel.level = level
	return nil
}

// External screens are found through the session at the screen; their
// Display is "<session>:<index>".
var externalCache struct {
	sync.Mutex
	screens []ExternalScreen
	at      time.Time
	max     map[string]winagent.Monitor
}

// DDCUtilInstalled: DDC/CI needs nothing installed on Windows (dxva2).
func DDCUtilInstalled() bool { return true }

// ExternalScreens are the screens with DDC/CI brightness, found at most
// once a minute (DDC/CI is slow).
func ExternalScreens() []ExternalScreen {
	externalCache.Lock()
	defer externalCache.Unlock()
	if time.Since(externalCache.at) < time.Minute {
		return externalCache.screens
	}
	externalCache.at = time.Now()
	externalCache.screens = nil
	externalCache.max = map[string]winagent.Monitor{}
	for _, s := range deskSessions() {
		if !s.Active {
			continue
		}
		var list []winagent.Monitor
		if winagent.Call(s.ID, winagent.OpMonitors, nil, &list) != nil {
			continue
		}
		for _, m := range list {
			id := fmt.Sprintf("%d:%d", s.ID, m.Index)
			externalCache.screens = append(externalCache.screens, ExternalScreen{Display: id, Name: m.Name})
			externalCache.max[id] = m
		}
		break
	}
	return externalCache.screens
}

func parseDisplay(display string) (session uint32, index int, err error) {
	a, b, ok := strings.Cut(display, ":")
	if !ok {
		return 0, 0, fmt.Errorf("bad screen %q", display)
	}
	s, err1 := strconv.ParseUint(a, 10, 32)
	i, err2 := strconv.Atoi(b)
	if err1 != nil || err2 != nil {
		return 0, 0, fmt.Errorf("bad screen %q", display)
	}
	return uint32(s), i, nil
}

// Brightness reads the screen's brightness in percent.
func (s ExternalScreen) Brightness() (float64, error) {
	session, index, err := parseDisplay(s.Display)
	if err != nil {
		return 0, err
	}
	var list []winagent.Monitor
	if err := winagent.Call(session, winagent.OpMonitors, nil, &list); err != nil {
		return 0, err
	}
	for _, m := range list {
		if m.Index == index && m.Max > m.Min {
			return float64(m.Level-m.Min) * 100 / float64(m.Max-m.Min), nil
		}
	}
	return 0, fmt.Errorf("screen %s is gone", s.Name)
}

// SetBrightness sets the screen's brightness in percent.
func (s ExternalScreen) SetBrightness(percent float64) error {
	session, index, err := parseDisplay(s.Display)
	if err != nil {
		return err
	}
	externalCache.Lock()
	m, ok := externalCache.max[s.Display]
	externalCache.Unlock()
	lo, hi := uint32(0), uint32(100)
	if ok && m.Max > m.Min {
		lo, hi = m.Min, m.Max
	}
	level := lo + uint32(percent/100*float64(hi-lo)+0.5)
	return winagent.Call(session, winagent.OpSetMonitor, winagent.Monitor{Index: index, Level: level}, nil)
}

// sleepHookPath, while it exists, makes the service run `kc9k wallpaper
// before-sleep` when the computer goes to sleep (its power events).
var sleepHookPath = filepath.Join(platform.DataDir, "sleep-hook")

// SyncSleepHook turns the sleep hook on or off.
func SyncSleepHook(on bool) error {
	if !on {
		if err := os.Remove(sleepHookPath); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if _, err := os.Stat(sleepHookPath); err == nil {
		return nil
	}
	return os.WriteFile(sleepHookPath, []byte("wallpaper before-sleep\n"), 0o600)
}

// SleepHookOn reports whether the service should run the hook before
// sleep.
func SleepHookOn() bool {
	_, err := os.Stat(sleepHookPath)
	return err == nil
}

// powershell runs a Windows PowerShell script, for at most 90 s.
func powershell(script string) ([]byte, error) {
	ps := filepath.Join(systemRoot(), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, ps, "-NoProfile", "-NonInteractive", "-Command", script).Output()
}
