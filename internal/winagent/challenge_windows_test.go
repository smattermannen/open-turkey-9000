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
