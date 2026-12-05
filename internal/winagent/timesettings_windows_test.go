package winagent

import (
	"encoding/json"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Settings opened on its Date & time page is found by UI Automation, its
// page's process named, and closed by WM_CLOSE (the service's way). Needs
// a desktop with the Settings app (windows-latest has one).
func TestWinGuardTimeSettingsPage(t *testing.T) {
	var d dispatcher
	ask := func() []Window {
		rep := d.answer(Request{ID: 1, Op: OpTimeSettings})
		var wins []Window
		if rep.Error != "" || json.Unmarshal(rep.Result, &wins) != nil {
			t.Fatalf("time settings: %+v", rep)
		}
		return wins
	}
	if got := ask(); len(got) != 0 {
		t.Fatalf("time settings open before the test: %+v", got)
	}
	if err := exec.Command("cmd", "/c", "start", "", "ms-settings:dateandtime").Run(); err != nil {
		t.Skipf("can't start Settings: %v", err)
	}
	var found []Window
	var frames []Window
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end) && len(found) == 0; time.Sleep(time.Second) {
		found = ask()
		frames = frames[:0]
		for _, w := range listWindows() {
			if settingsFrameClasses[w.Class] {
				frames = append(frames, w)
			}
		}
	}
	if len(found) == 0 {
		if len(frames) == 0 {
			t.Skip("Settings didn't open on this desktop")
		}
		for _, w := range frames {
			t.Logf("frame %q (%s, pid %d): automation IDs %s", w.Title, w.Class, w.PID, strings.Join(automationIDs(t, w.HWND), " "))
		}
		t.Fatalf("Settings is open but no window shows an automation ID starting %q", TimeSettingsID)
	}
	for _, w := range found {
		if exe := processImage(w.PID); !strings.EqualFold(exeName(exe), "SystemSettings.exe") {
			t.Errorf("page's process %d is %q, want SystemSettings.exe", w.PID, exe)
		}
	}
	hwnds := make([]uintptr, len(found))
	for i, w := range found {
		hwnds[i] = w.HWND
	}
	if n := closeWindows(CloseArgs{HWNDs: hwnds}); n != len(hwnds) {
		t.Fatalf("asked %d of %d windows to close", n, len(hwnds))
	}
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(500 * time.Millisecond) {
		if len(ask()) == 0 {
			return
		}
	}
	t.Fatal("Settings' Date & time page still open 15 s after WM_CLOSE")
}

func exeName(path string) string {
	return path[strings.LastIndexAny(path, `\/`)+1:]
}

func processImage(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

// automationIDs lists the non-empty automation IDs under hwnd (for a
// failure's log: what Settings' page really shows).
func automationIDs(t *testing.T, hwnd uintptr) []string {
	const (
		uiaCreateTrueCondition = 21 // IUIAutomation
		elemFindAll            = 6  // IUIAutomationElement
		elemCurrentAutomation  = 29 // IUIAutomationElement::get_CurrentAutomationId
		arrLength, arrElement  = 3, 4
	)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	_ = windows.CoInitializeEx(0, 0)
	defer windows.CoUninitialize()
	var uia, cond, root, arr unsafe.Pointer
	if r, _, _ := procCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidCUIAutomation)), 0, 1,
		uintptr(unsafe.Pointer(&iidIUIAutomation)), uintptr(unsafe.Pointer(&uia))); r != 0 {
		t.Logf("UI Automation: 0x%x", uint32(r))
		return nil
	}
	defer comFree(uia)
	if comCall(uia, uiaCreateTrueCondition, uintptr(unsafe.Pointer(&cond))) != 0 {
		return nil
	}
	defer comFree(cond)
	if comCall(uia, uiaElementFromHandle, hwnd, uintptr(unsafe.Pointer(&root))) != 0 {
		return nil
	}
	defer comFree(root)
	if comCall(root, elemFindAll, treeScopeDescendants, uintptr(cond), uintptr(unsafe.Pointer(&arr))) != 0 || arr == nil {
		return nil
	}
	defer comFree(arr)
	var n int32
	comCall(arr, arrLength, uintptr(unsafe.Pointer(&n)))
	var ids []string
	for i := int32(0); i < n && len(ids) < 300; i++ {
		var e unsafe.Pointer
		if comCall(arr, arrElement, uintptr(i), uintptr(unsafe.Pointer(&e))) != 0 || e == nil {
			continue
		}
		var bstr *uint16
		comCall(e, elemCurrentAutomation, uintptr(unsafe.Pointer(&bstr)))
		comFree(e)
		if bstr != nil {
			if s := windows.UTF16PtrToString(bstr); s != "" {
				ids = append(ids, s)
			}
			procSysFreeString.Call(uintptr(unsafe.Pointer(bstr)))
		}
	}
	return ids
}
