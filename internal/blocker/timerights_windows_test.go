package blocker

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestHideTimePage(t *testing.T) {
	for in, want := range map[string]string{
		"":                             "hide:dateandtime",
		"hide:windowsupdate":           "hide:windowsupdate;dateandtime",
		"hide:dateandtime;about":       "hide:dateandtime;about",
		"Hide:DateAndTime":             "Hide:DateAndTime",
		"showonly:about;dateandtime":   "showonly:about",
		"showonly:about":               "showonly:about",
		"showonly:dateandtime":         "hide:dateandtime",
		"something else":               "hide:dateandtime",
		"hide:windowsupdate;;network ": "hide:windowsupdate;network;dateandtime",
	} {
		if got := hideTimePage(in); got != want {
			t.Errorf("hideTimePage(%q) = %q, want %q", in, got, want)
		}
	}
}

// fakeTimeRights stands in for the user rights and the Settings page
// policy (W60 (2)).
type fakeTimeRights struct {
	holders  map[string][]string // right -> SIDs
	page     *string
	stripped int
	failRead bool
}

func useFakeTimeRights(t *testing.T, f *fakeTimeRights) {
	t.Helper()
	oldPath, oldH, oldSet, oldR, oldW, oldStrip, oldName := timeRightsPath, rightHolders, setRights, readPageVisibility, writePageVisibility, stripTimeTokens, sidName
	t.Cleanup(func() {
		timeRightsPath, rightHolders, setRights, readPageVisibility, writePageVisibility, stripTimeTokens, sidName = oldPath, oldH, oldSet, oldR, oldW, oldStrip, oldName
	})
	timeRightsPath = filepath.Join(t.TempDir(), "time-rights.json")
	rightHolders = func(right string) ([]string, error) {
		if f.failRead {
			return nil, errors.New("LsaEnumerateAccountsWithUserRight: access denied")
		}
		return append([]string(nil), f.holders[right]...), nil
	}
	setRights = func(sid string, rights []string, add bool) error {
		for _, r := range rights {
			i := slices.Index(f.holders[r], sid)
			if add && i < 0 {
				f.holders[r] = append(f.holders[r], sid)
			}
			if !add && i >= 0 {
				f.holders[r] = slices.Delete(f.holders[r], i, i+1)
			}
		}
		return nil
	}
	readPageVisibility = func() (string, bool, error) {
		if f.page == nil {
			return "", false, nil
		}
		return *f.page, true, nil
	}
	writePageVisibility = func(v *string) error {
		if v == nil {
			f.page = nil
		} else {
			c := *v
			f.page = &c
		}
		return nil
	}
	stripTimeTokens = func() { f.stripped++ }
	sidName = func(sid string) string { return sid }
}

const (
	usersSID  = "S-1-5-32-545"
	adminsSID = "S-1-5-32-544"
	localSvc  = "S-1-5-19"
	youSID    = "S-1-5-21-1-2-3-1001"
)

// TestWinTimeRights: while on, people (Users, Administrators, an account
// given the right itself) lose both rights, the time service keeps them,
// running programs are stripped, the Date & time page is hidden; a right
// or the page put back meanwhile is taken again and counted; off puts all
// back as it was, the page's own value included.
func TestWinTimeRights(t *testing.T) {
	before := "hide:windowsupdate"
	f := &fakeTimeRights{holders: map[string][]string{
		"SeTimeZonePrivilege":   {adminsSID, usersSID, localSvc, youSID},
		"SeSystemtimePrivilege": {adminsSID, localSvc},
	}, page: &before}
	useFakeTimeRights(t, f)

	fixed, err := syncTimeRights(true)
	if err != nil || len(fixed) != 0 {
		t.Fatalf("first pass: fixed %v, err %v", fixed, err)
	}
	for right, sids := range f.holders {
		if !slices.Equal(sids, []string{localSvc}) {
			t.Errorf("%s held by %v, want the time service alone", right, sids)
		}
	}
	if f.page == nil || *f.page != "hide:windowsupdate;dateandtime" {
		t.Errorf("page visibility = %v", f.page)
	}
	if f.stripped != 1 {
		t.Errorf("running programs stripped %d times, want 1", f.stripped)
	}

	if fixed, err := syncTimeRights(true); err != nil || len(fixed) != 0 {
		t.Fatalf("a pass with nothing changed: fixed %v, err %v", fixed, err)
	}

	f.holders["SeSystemtimePrivilege"] = append(f.holders["SeSystemtimePrivilege"], adminsSID)
	shown := "hide:windowsupdate"
	f.page = &shown
	fixed, err = syncTimeRights(true)
	if err != nil || len(fixed) != 2 {
		t.Fatalf("taken back during a lock: fixed %v, err %v", fixed, err)
	}
	if slices.Contains(f.holders["SeSystemtimePrivilege"], adminsSID) || !strings.Contains(*f.page, "dateandtime") {
		t.Errorf("not taken again: %v, page %q", f.holders, *f.page)
	}

	if _, err := syncTimeRights(false); err != nil {
		t.Fatal(err)
	}
	for right, want := range map[string][]string{
		"SeTimeZonePrivilege":   {adminsSID, usersSID, localSvc, youSID},
		"SeSystemtimePrivilege": {adminsSID, localSvc},
	} {
		got := slices.Clone(f.holders[right])
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("after: %s held by %v, want %v", right, got, want)
		}
	}
	if f.page == nil || *f.page != before {
		t.Errorf("after: page visibility = %v, want %q", f.page, before)
	}
	if _, err := os.Stat(timeRightsPath); !os.IsNotExist(err) {
		t.Errorf("state file left: %v", err)
	}
	if fixed, err := syncTimeRights(false); err != nil || len(fixed) != 0 {
		t.Errorf("off again: fixed %v, err %v", fixed, err)
	}
}

// TestWinTimeRightsNoPageBefore: a page policy that wasn't there is
// removed after, not left empty.
func TestWinTimeRightsNoPageBefore(t *testing.T) {
	f := &fakeTimeRights{holders: map[string][]string{}}
	useFakeTimeRights(t, f)
	if _, err := syncTimeRights(true); err != nil {
		t.Fatal(err)
	}
	if f.page == nil || *f.page != "hide:dateandtime" {
		t.Fatalf("page visibility = %v", f.page)
	}
	if _, err := syncTimeRights(false); err != nil {
		t.Fatal(err)
	}
	if f.page != nil {
		t.Errorf("page visibility left: %q", *f.page)
	}
}

// TestWinTimeRightsReadFails: rights that can't be read are reported and
// nothing is noted that wasn't taken.
func TestWinTimeRightsReadFails(t *testing.T) {
	f := &fakeTimeRights{holders: map[string][]string{"SeTimeZonePrivilege": {usersSID}}, failRead: true}
	useFakeTimeRights(t, f)
	if _, err := syncTimeRights(true); err == nil {
		t.Fatal("a failed read must be reported")
	}
	s, _ := loadTimeRights()
	if len(s.Rights) != 0 {
		t.Errorf("noted %v without reading", s.Rights)
	}
	f.failRead = false
	if _, err := syncTimeRights(false); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(f.holders["SeTimeZonePrivilege"], []string{usersSID}) {
		t.Errorf("Users' right = %v", f.holders["SeTimeZonePrivilege"])
	}
}

// TestWinAccountsWithTimeRights reads the real rights (any Windows): the
// time service holds "Change the system time".
func TestWinAccountsWithTimeRights(t *testing.T) {
	sids, err := rightHolders("SeSystemtimePrivilege")
	if err != nil {
		t.Skipf("user rights not readable here: %v", err)
	}
	if !slices.Contains(sids, localSvc) {
		t.Errorf("SeSystemtimePrivilege held by %v, want LOCAL SERVICE among them", sids)
	}
}
