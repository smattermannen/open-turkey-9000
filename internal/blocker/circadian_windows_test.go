package blocker

import (
	"errors"
	"testing"
	"time"
)

func usePanelFakes(t *testing.T) {
	t.Helper()
	oldLR, oldLW, oldWR, oldWW, oldNow := lcdRead, lcdWrite, wmiRead, wmiWrite, wmiNow
	t.Cleanup(func() {
		lcdRead, lcdWrite, wmiRead, wmiWrite, wmiNow = oldLR, oldLW, oldWR, oldWW, oldNow
		wmiPanel.Lock()
		wmiPanel.lastRun, wmiPanel.lookedAt, wmiPanel.found, wmiPanel.level = time.Time{}, time.Time{}, false, 0
		wmiPanel.Unlock()
	})
	wmiPanel.Lock()
	wmiPanel.lastRun, wmiPanel.lookedAt, wmiPanel.found, wmiPanel.level = time.Time{}, time.Time{}, false, 0
	wmiPanel.Unlock()
}

// W60 (9): a panel that answers \\.\LCD is read and set there each time
// (no PowerShell, no limits); WMI is never asked.
func TestWinPanelByIoctl(t *testing.T) {
	usePanelFakes(t)
	level, sets := 40, 0
	lcdRead = func() (int, error) { return level, nil }
	lcdWrite = func(l int) error { sets++; level = l; return nil }
	wmiRead = func() (int, error) { t.Fatal("WMI asked"); return 0, nil }
	wmiWrite = func(int) error { t.Fatal("WMI asked"); return nil }

	bs := Backlights()
	if len(bs) != 1 || bs[0].wmi {
		t.Fatalf("backlights %+v", bs)
	}
	for i := 0; i < 30; i++ { // playing the day: a set every step
		if err := bs[0].SetRaw(i); err != nil {
			t.Fatal(err)
		}
		if v, _ := bs[0].Raw(); v != i {
			t.Fatalf("raw %d after setting %d", v, i)
		}
	}
	if sets != 30 {
		t.Errorf("%d sets, want 30", sets)
	}
	if err := bs[0].SetRaw(150); err != nil || level != 100 {
		t.Errorf("set 150: %v, level %d", err, level)
	}
}

// W60 (9), W50: a panel that refuses \\.\LCD keeps WMI, at most one
// PowerShell per wmiEvery; none found is looked for again after
// wmiLookEvery.
func TestWinPanelWMIFallback(t *testing.T) {
	usePanelFakes(t)
	clock := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	wmiNow = func() time.Time { return clock }
	lcdRead = func() (int, error) { return 0, errors.New("refused") }
	lcdWrite = func(int) error { t.Fatal("IOCTL set on a panel that refused it"); return nil }
	runs, level, present := 0, 50, false
	wmiRead = func() (int, error) {
		runs++
		if !present {
			return 0, errors.New("no panel")
		}
		return level, nil
	}
	wmiWrite = func(l int) error { runs++; level = l; return nil }

	for i := 0; i < 20; i++ {
		if bs := Backlights(); len(bs) != 0 {
			t.Fatalf("a panel found: %+v", bs)
		}
		clock = clock.Add(10 * time.Second)
	}
	if runs != 1 {
		t.Fatalf("looked for a WMI panel %d times in 200 s, want 1", runs)
	}
	present = true
	clock = clock.Add(wmiLookEvery)
	bs := Backlights()
	if len(bs) != 1 || !bs[0].wmi || runs != 2 {
		t.Fatalf("after %v: %+v, %d runs", wmiLookEvery, bs, runs)
	}

	clock = clock.Add(wmiEvery)
	for i := 0; i < 30; i++ { // a step every 100 ms for 3 s
		_ = bs[0].SetRaw(i)
		_, _ = bs[0].Raw()
		clock = clock.Add(100 * time.Millisecond)
	}
	if runs != 3 {
		t.Errorf("%d PowerShells in 3 s, want 1", runs-2)
	}
	if level != 0 {
		t.Errorf("WMI set to %d, want the first level (0)", level)
	}
	clock = clock.Add(wmiEvery)
	if err := bs[0].SetRaw(29); err != nil || level != 29 {
		t.Errorf("next set: %v, level %d", err, level)
	}
	if v, _ := bs[0].Raw(); v != 29 {
		t.Errorf("raw %d right after a set, want 29 (the last level)", v)
	}
}

func TestNearestLevel(t *testing.T) {
	for _, c := range []struct {
		supported []byte
		level     int
		want      int
	}{
		{nil, 37, 37},
		{[]byte{0, 25, 50, 75, 100}, 37, 25},
		{[]byte{0, 25, 50, 75, 100}, 38, 50},
		{[]byte{10, 200, 90}, 100, 90},
	} {
		if got := nearestLevel(c.supported, c.level); got != c.want {
			t.Errorf("nearestLevel(%v, %d) = %d, want %d", c.supported, c.level, got, c.want)
		}
	}
	if lcdLevel([3]byte{displayPolicyDC, 80, 30}) != 30 || lcdLevel([3]byte{displayPolicyAC, 80, 30}) != 80 || lcdLevel([3]byte{displayPolicyBoth, 80, 30}) != 80 {
		t.Error("lcdLevel picks the wrong power source")
	}
}

// TestWinPanelForReal asks \\.\LCD on a real Windows: a runner has no
// panel (refused, said); a laptop gives its level (W6's laptop check).
func TestWinPanelForReal(t *testing.T) {
	level, err := lcdRead()
	t.Logf(`\\.\LCD: level %d, error %v`, level, err)
	if err == nil && (level < 0 || level > 100) {
		t.Errorf("level %d", level)
	}
}
