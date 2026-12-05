package winagent

import "testing"

// W58: the challenge window registers Raw Input with RIDEV_INPUTSINK, so
// it also hears keys meant for other windows (RIM_INPUTSINK); an injected
// one there (a key remapper, an on-screen keyboard for another program)
// ended the challenge as synthetic.
func TestWinChallengeSyntheticKey(t *testing.T) {
	const rimInput, rimInputSink, keyBreak = 0, 1, 1
	for _, c := range []struct {
		wParam uintptr
		flags  uint16
		device uintptr
		want   bool
	}{
		{rimInput, 0, 0, true},           // injected, ours
		{rimInput, 0, 0x1234, false},     // a real keyboard
		{rimInput, keyBreak, 0, false},   // a key up
		{rimInputSink, 0, 0, false},      // injected for another window
		{rimInputSink, 0, 0x1234, false}, // typed for another window
	} {
		if got := syntheticKeyDown(c.wParam, c.flags, c.device); got != c.want {
			t.Errorf("syntheticKeyDown(%d, %d, %#x) = %v, want %v", c.wParam, c.flags, c.device, got, c.want)
		}
	}
}

// W59: a Store app's window belongs to ApplicationFrameHost; the app is
// its CoreWindow child's process.
func TestWinStoreAppWindowPID(t *testing.T) {
	old := coreWindowPID
	defer func() { coreWindowPID = old }()
	coreWindowPID = func(uintptr) uint32 { return 4321 }
	if got := windowPID(0, "ApplicationFrameWindow"); got != 4321 {
		t.Errorf("a Store app's frame: pid %d, want its CoreWindow's 4321", got)
	}
	if got := windowPID(0, "Notepad"); got == 4321 {
		t.Error("an ordinary window took a CoreWindow's process")
	}
	coreWindowPID = func(uintptr) uint32 { return 0 }
	if got := windowPID(0, "ApplicationFrameWindow"); got == 4321 {
		t.Error("a frame without its app kept another's process")
	}
}
