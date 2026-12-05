package winagent

// timesettings_windows.go — the windows showing Windows' time settings
// (tamper clock on Windows, SPEC §6 2026-12-05): the Settings app on its
// Date & time page. The agent only reports them; the service closes them.
// Found by UI Automation: the page's controls have automation IDs starting
// "SystemSettings_DateTime_" in every language (Settings' window title
// stays "Settings" on every page).

import (
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// OpTimeSettings → []Window: the Settings windows on the time page; PID
// is the process showing the page (SystemSettings), not the frame's.
const OpTimeSettings = "time-settings"

// TimeSettingsID is what the time page's automation IDs start with.
const TimeSettingsID = "SystemSettings_DateTime_"

// settingsFrameClasses are the top-level windows a Store app shows in.
var settingsFrameClasses = map[string]bool{"ApplicationFrameWindow": true, "Windows.UI.Core.CoreWindow": true}

var (
	ole32                = windows.NewLazySystemDLL("ole32.dll")
	oleaut32             = windows.NewLazySystemDLL("oleaut32.dll")
	procCoCreateInstance = ole32.NewProc("CoCreateInstance")
	procSysAllocString   = oleaut32.NewProc("SysAllocString")
	procSysFreeString    = oleaut32.NewProc("SysFreeString")

	clsidCUIAutomation = windows.GUID{Data1: 0xff48dba4, Data2: 0x60ef, Data3: 0x4201, Data4: [8]byte{0xaa, 0x87, 0x54, 0x10, 0x3e, 0xef, 0x59, 0x4e}}
	iidIUIAutomation   = windows.GUID{Data1: 0x30cbe57d, Data2: 0xd9d0, Data3: 0x452a, Data4: [8]byte{0xab, 0x13, 0x7a, 0xc5, 0xac, 0x48, 0x25, 0xee}}
)

// Vtable slots (UIAutomationClient.h) and constants used.
const (
	uiaElementFromHandle         = 6  // IUIAutomation
	uiaCreatePropertyConditionEx = 24 // IUIAutomation
	elemFindFirst                = 5  // IUIAutomationElement
	elemCurrentProcessID         = 20 // IUIAutomationElement::get_CurrentProcessId
	comRelease                   = 2

	uiaAutomationIDProperty = 30011
	matchSubstring          = 2 // PropertyConditionFlags_MatchSubstring (Windows 10 1809+)
	treeScopeDescendants    = 4
	vtBSTR                  = 8
)

func init() {
	Register(OpTimeSettings, func(json.RawMessage) (any, error) { return timeSettingsWindows() })
}

// comCall calls slot index of obj's vtable.
func comCall(obj unsafe.Pointer, index int, args ...uintptr) uintptr {
	vtbl := *(*unsafe.Pointer)(obj)
	fn := *(*uintptr)(unsafe.Add(vtbl, uintptr(index)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{uintptr(obj)}, args...)...)
	return r
}

func comFree(obj unsafe.Pointer) {
	if obj != nil {
		comCall(obj, comRelease)
	}
}

// variant is VARIANT on 64-bit Windows (24 bytes; passed by reference).
type variant struct {
	VT       uint16
	_        [3]uint16
	Val      uintptr
	Reserved uintptr
}

// timeSettingsWindows lists the Settings windows showing the time page.
func timeSettingsWindows() ([]Window, error) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		return nil, errors.New("time settings: 64-bit Windows only")
	}
	var frames []Window
	for _, w := range listWindows() {
		if settingsFrameClasses[w.Class] {
			frames = append(frames, w)
		}
	}
	if len(frames) == 0 {
		return nil, nil
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const coinitMultithreaded = 0
	if err := windows.CoInitializeEx(0, coinitMultithreaded); err != nil {
		if !errors.Is(err, syscall.Errno(windows.S_FALSE)) { // S_FALSE: already on
			return nil, fmt.Errorf("time settings: COM: %w", err)
		}
	}
	defer windows.CoUninitialize()
	var uia unsafe.Pointer
	const clsctxInprocServer = 1
	if r, _, _ := procCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidCUIAutomation)), 0, clsctxInprocServer,
		uintptr(unsafe.Pointer(&iidIUIAutomation)), uintptr(unsafe.Pointer(&uia))); r != 0 || uia == nil {
		return nil, fmt.Errorf("time settings: UI Automation: 0x%x", uint32(r))
	}
	defer comFree(uia)
	id, _ := windows.UTF16PtrFromString(TimeSettingsID)
	bstr, _, _ := procSysAllocString.Call(uintptr(unsafe.Pointer(id)))
	if bstr == 0 {
		return nil, errors.New("time settings: out of memory")
	}
	defer procSysFreeString.Call(bstr)
	v := variant{VT: vtBSTR, Val: bstr}
	var cond unsafe.Pointer
	if r := comCall(uia, uiaCreatePropertyConditionEx, uiaAutomationIDProperty, uintptr(unsafe.Pointer(&v)),
		matchSubstring, uintptr(unsafe.Pointer(&cond))); r != 0 || cond == nil {
		return nil, fmt.Errorf("time settings: condition: 0x%x", uint32(r))
	}
	defer comFree(cond)
	var out []Window
	for _, w := range frames {
		var elem unsafe.Pointer
		if r := comCall(uia, uiaElementFromHandle, w.HWND, uintptr(unsafe.Pointer(&elem))); r != 0 || elem == nil {
			continue
		}
		var found unsafe.Pointer
		r := comCall(elem, elemFindFirst, treeScopeDescendants, uintptr(cond), uintptr(unsafe.Pointer(&found)))
		comFree(elem)
		if r != 0 || found == nil {
			continue
		}
		var pid int32
		comCall(found, elemCurrentProcessID, uintptr(unsafe.Pointer(&pid)))
		comFree(found)
		out = append(out, Window{HWND: w.HWND, PID: uint32(pid), Title: w.Title, Class: w.Class})
	}
	return out, nil
}
