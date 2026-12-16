package enforce

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/smattermannen/kc9k/internal/db"
	"github.com/smattermannen/kc9k/internal/quota"
)

// didMu guards the list fakeDevice records into.
var didMu sync.Mutex

// joinDid reads what fakeDevice recorded, under its lock.
func joinDid(did *[]string) string {
	didMu.Lock()
	defer didMu.Unlock()
	return strings.Join(*did, " ")
}

// fakeDevice replaces what consequences do to the computer and records it.
func fakeDevice(t *testing.T) *[]string {
	t.Helper()
	var did []string
	// Announced consequences run on a timer's goroutine: record under a lock.
	record := func(what string) {
		didMu.Lock()
		defer didMu.Unlock()
		did = append(did, what)
	}
	saved := []any{closeBrowsers, logoutUsers, powerOff, notifyDesktop, applyFreeze}
	closeBrowsers = func() error { record("close-browsers"); return nil }
	logoutUsers = func() error { record("logout"); return nil }
	powerOff = func() error { record("poweroff"); return nil }
	notifyDesktop = func(title, _ string) { record("notify") }
	applyFreeze = func(*db.DB, time.Time) { record("freeze") }
	t.Cleanup(func() {
		closeBrowsers = saved[0].(func() error)
		logoutUsers = saved[1].(func() error)
		powerOff = saved[2].(func() error)
		notifyDesktop = saved[3].(func(string, string))
		applyFreeze = saved[4].(func(*db.DB, time.Time))
	})
	return &did
}

func testDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.OpenDB(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func TestRunConsequences(t *testing.T) {
	d := testDB(t)
	did := fakeDevice(t)

	// A one-off shutdown happens once; another within onceEvery only closes
	// the browsers, so a restored page can't loop the computer.
	if err := Run(d, Consequence{Kind: db.ConsequenceShutdown}, "test"); err != nil {
		t.Fatal(err)
	}
	if err := Run(d, Consequence{Kind: db.ConsequenceShutdown}, "test"); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(*did, " "); got != "notify poweroff notify close-browsers" {
		t.Errorf("did %q", got)
	}

	// Logging out for a while goes through Frozen Chicken, and only extends it.
	*did = nil
	if err := Run(d, Consequence{Kind: db.ConsequenceLogout, Minutes: 60}, ""); err != nil {
		t.Fatal(err)
	}
	until, _ := d.FreezeUntil()
	mode, _ := d.FreezeMode()
	if mode != "logout" || until < time.Now().Add(59*time.Minute).Unix() {
		t.Errorf("freeze %s until %d", mode, until)
	}
	if err := Run(d, Consequence{Kind: db.ConsequenceLockScreen, Minutes: 5}, ""); err != nil {
		t.Fatal(err)
	}
	if again, _ := d.FreezeUntil(); again != until {
		t.Error("a shorter freeze cut the longer one short")
	}
	if got := strings.Join(*did, " "); got != "freeze freeze" {
		t.Errorf("did %q; want only the freeze, twice, and no notification", got)
	}
	if err := Run(d, Consequence{Kind: db.ConsequenceMonk}, "test"); err == nil {
		t.Error("monk mode without a duration was accepted")
	}
}

// at returns events n seconds after base, as RecordEvent stores them.
func addEvents(t *testing.T, d *db.DB, kind, block string, count int) {
	t.Helper()
	for i := 0; i < count; i++ {
		if err := d.RecordEvent(kind, block, ""); err != nil {
			t.Fatal(err)
		}
	}
}

func TestNepsisLadder(t *testing.T) {
	d := testDB(t)
	did := fakeDevice(t)
	if err := d.CreateBlock("b"); err != nil {
		t.Fatal(err)
	}
	mustAdd(t, d, "b", db.DefaultBlockedList, "reddit.com")
	if err := d.ActivateBlock("b", false, 0, 0, false); err != nil {
		t.Fatal(err)
	}
	ladder := db.Nepsis{
		Detectors: []string{db.EventPage, db.EventTitle},
		Steps: []db.NepsisStep{
			{Count: 2, Minutes: 10, Actions: []db.NepsisAction{{Kind: db.ConsequenceWarning}, {Kind: db.ConsequenceCloseTab}}},
			{Count: 2, Minutes: 10, Actions: []db.NepsisAction{{Kind: db.ConsequenceCloseBrowser}}},
		},
		QuietMinutes: 60,
	}
	if err := d.SetBlockNepsis("b", ladder); err != nil {
		t.Fatal(err)
	}
	now := time.Now()

	// Apps aren't among the detectors; another block's events don't count.
	addEvents(t, d, db.EventApp, "b", 5)
	addEvents(t, d, db.EventPage, "other", 5)
	addEvents(t, d, db.EventPage, "b", 1)
	// R-WARN-2: the counted event is announced at once, without a step.
	if checkScopes(d, now, []string{"b"}) || strings.Join(*did, " ") != "notify" {
		t.Fatalf("one event: %q; want one warning", *did)
	}
	// Nothing new: no second warning.
	if checkScopes(d, now, []string{"b"}) || len(*did) != 1 {
		t.Fatalf("the same event announced again: %q", *did)
	}
	// Step 1: a warning and the tab.
	addEvents(t, d, db.EventRefused, "b", 5) // asking to weaken never counts
	if checkScopes(d, now, []string{"b"}) || len(*did) != 1 {
		t.Fatalf("refused weakening counted: %q", *did)
	}
	*did = nil
	addEvents(t, d, db.EventTitle, "b", 1)
	if !checkScopes(d, now.Add(time.Second), []string{"b"}) {
		t.Fatal("step 1 didn't ask to close the tab")
	}
	if got := strings.Join(*did, " "); got != "notify" {
		t.Fatalf("step 1 did %q; want one notification", got)
	}
	// The same events don't count twice; two new ones climb to step 2.
	if checkScopes(d, now.Add(2*time.Second), []string{"b"}) {
		t.Fatal("fired again on the same events")
	}
	time.Sleep(2100 * time.Millisecond) // events after the firing second (now+1s)
	addEvents(t, d, db.EventPage, "b", 2)
	if checkScopes(d, time.Now(), []string{"b"}) {
		t.Fatal("step 2 asked to close the tab")
	}
	if got := strings.Join(*did, " "); got != "notify notify close-browsers" {
		t.Fatalf("after step 2: %q", got)
	}
	n, _ := d.BlockNepsis("b")
	if level, _, _ := NepsisState(d, time.Now(), "b", n); level != 1 {
		t.Errorf("level after the last step = %d; want it to stay on the last (1)", level)
	}
	// After the quiet time it falls back to step 1.
	if level, _, _ := NepsisState(d, time.Now().Add(61*time.Minute), "b", n); level != 0 {
		t.Errorf("level after an hour's quiet = %d; want 0", level)
	}
}

// A bypass prevention stored before the ladder becomes one step that closes
// the browsers first, as it did.
func TestNepsisFromBeforeTheLadder(t *testing.T) {
	d := testDB(t)
	if err := d.SetSetting(db.SettingNepsis, `{"count":4,"minutes":10,"consequence":"monk","action_minutes":30}`); err != nil {
		t.Fatal(err)
	}
	n, err := d.GlobalNepsis()
	if err != nil {
		t.Fatal(err)
	}
	want := []db.NepsisStep{{Count: 4, Minutes: 10, Actions: []db.NepsisAction{
		{Kind: db.ConsequenceCloseBrowser}, {Kind: db.ConsequenceMonk, Minutes: 30}}}}
	if !reflect.DeepEqual(n.Steps, want) || n.Count != 0 {
		t.Errorf("read as %+v", n)
	}
}

func TestNepsisStricter(t *testing.T) {
	step := func(count, minutes int, actions ...db.NepsisAction) db.NepsisStep {
		return db.NepsisStep{Count: count, Minutes: minutes, Actions: actions}
	}
	monk := func(m int) db.NepsisAction { return db.NepsisAction{Kind: db.ConsequenceMonk, Minutes: m} }
	warn := db.NepsisAction{Kind: db.ConsequenceWarning}
	old := db.Nepsis{Detectors: []string{"page"}, QuietMinutes: 60, Steps: []db.NepsisStep{step(3, 10, warn), step(3, 10, monk(5))}}
	cases := []struct {
		name string
		n    db.Nepsis
		want bool
	}{
		{"the same", old, true},
		{"fewer events, longer, more", db.Nepsis{Detectors: []string{"page", "app"}, QuietMinutes: 120,
			Steps: []db.NepsisStep{step(2, 20, warn, monk(1)), step(3, 10, monk(10)), step(1, 5, warn)}}, true},
		{"every detector", db.Nepsis{QuietMinutes: 60, Steps: old.Steps}, true},
		{"never falls back", db.Nepsis{Detectors: []string{"page"}, Steps: old.Steps}, true},
		{"falls back sooner", db.Nepsis{Detectors: []string{"page"}, QuietMinutes: 30, Steps: old.Steps}, false},
		{"a detector less", db.Nepsis{Detectors: []string{"app"}, QuietMinutes: 60, Steps: old.Steps}, false},
		{"a step less", db.Nepsis{Detectors: []string{"page"}, QuietMinutes: 60, Steps: old.Steps[:1]}, false},
		{"a shorter monk", db.Nepsis{Detectors: []string{"page"}, QuietMinutes: 60, Steps: []db.NepsisStep{step(3, 10, warn), step(3, 10, monk(4))}}, false},
		{"off", db.Nepsis{}, false},
	}
	for _, c := range cases {
		if got := c.n.StricterThan(old); got != c.want {
			t.Errorf("%s: got %v; want %v", c.name, got, c.want)
		}
	}
}

func TestHitHandler(t *testing.T) {
	d := testDB(t)
	fakeDevice(t)
	if err := d.CreateBlock("b"); err != nil {
		t.Fatal(err)
	}
	mustAdd(t, d, "b", db.DefaultBlockedList, "reddit.com")
	if err := d.ActivateBlock("b", false, 0, 0, false); err != nil {
		t.Fatal(err)
	}
	id, _ := d.ListID("b", db.DefaultBlockedList)
	handler := hitHandler(d)
	post := func(header bool, body string) int {
		r := httptest.NewRequest(http.MethodPost, "http://"+RulesAddress+"/hit", strings.NewReader(body))
		r.Host = RulesAddress
		if header {
			r.Header.Set(ExtensionHeader, "1")
		}
		w := httptest.NewRecorder()
		handler(w, r)
		return w.Code
	}
	count := func() int {
		n, _ := d.CountEvents("b", 0)
		return n
	}
	hit := `{"list": ` + itoa(id) + `, "actions": ["block"], "url": "https://reddit.com/"}`
	if post(false, hit) != http.StatusForbidden || count() != 0 {
		t.Fatal("a hit without the extension's header counted")
	}
	if post(true, hit) != http.StatusOK || count() != 1 {
		t.Fatalf("a hit didn't count: %d events", count())
	}
	// Actions the list doesn't take, and lists that aren't on, count nothing.
	post(true, `{"list": `+itoa(id)+`, "actions": ["greyscale", "shutdown"]}`)
	post(true, `{"list": 999, "actions": ["block"]}`)
	if count() != 1 {
		t.Errorf("%d events; want 1", count())
	}
	// A page opened from a search engine's results is a search event, which
	// counts as a page too.
	post(true, `{"list": `+itoa(id)+`, "actions": ["block"], "url": "https://reddit.com/r/x", "from": "https://www.google.se/search?q=reddit"}`)
	if n, _ := d.CountEventsOf("b", 0, []string{db.EventSearch}); n != 1 {
		t.Errorf("%d search events; want 1", n)
	}
	if n, _ := d.CountEventsOf("b", 0, []string{db.EventPage}); n != 2 {
		t.Errorf("%d page events; want 2 (search hits are pages too)", n)
	}
}

// Switching bypass detection on doesn't count what was stopped before.
func TestNepsisStartsFresh(t *testing.T) {
	d := testDB(t)
	did := fakeDevice(t)
	if err := d.CreateBlock("b"); err != nil {
		t.Fatal(err)
	}
	addEvents(t, d, db.EventPage, "b", 5)
	time.Sleep(1100 * time.Millisecond)
	one := db.Nepsis{Steps: []db.NepsisStep{{Count: 2, Minutes: 10, Actions: []db.NepsisAction{{Kind: db.ConsequenceCloseBrowser}}}}}
	if err := d.SetBlockNepsis("b", one); err != nil {
		t.Fatal(err)
	}
	if err := d.SetGlobalNepsis(one); err != nil {
		t.Fatal(err)
	}
	checkScopes(d, time.Now(), []string{"", "b"})
	if len(*did) != 0 {
		t.Fatalf("fired on events from before it was on: %q", *did)
	}
	addEvents(t, d, db.EventPage, "b", 2)
	checkScopes(d, time.Now(), []string{"b"})
	if len(*did) == 0 {
		t.Fatal("didn't fire on new events")
	}
}

func TestFromSearch(t *testing.T) {
	for address, want := range map[string]bool{
		"https://www.google.com/search?q=x":      true,
		"https://google.co.uk/":                  true,
		"https://duckduckgo.com/?q=x":            true,
		"https://html.duckduckgo.com/html":       true,
		"https://search.brave.com/search?q=x":    true,
		"https://yandex.ru/search/?text=x":       true,
		"https://searx.example.org/search?q=x":   true,
		"http://127.0.0.1:8888/search?q=x":       true,
		"https://example.org/search":             false,
		"https://example.org/":                   false,
		"https://notbing.com/":                   false,
		"https://brave.com/":                     false,
		"moz-extension://abc/blocked.html?url=x": false,
		"":                                       false,
	} {
		if got := fromSearch(address); got != want {
			t.Errorf("fromSearch(%q) = %v; want %v", address, got, want)
		}
	}
}

// An event several blocks are to blame for counts for each of them, and
// once for the whole computer.
func TestEventsForSeveralBlocks(t *testing.T) {
	d := testDB(t)
	for _, name := range []string{"a", "b", "apps"} {
		if err := d.CreateBlock(name); err != nil {
			t.Fatal(err)
		}
	}
	mustAdd(t, d, "a", db.DefaultBlockedList, "reddit.com")
	mustAdd(t, d, "b", db.DefaultBlockedList, "example.org")
	if err := d.AddApps("apps", []string{"steam"}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a", "b", "apps"} {
		if err := d.ActivateBlock(name, false, 0, 0, false); err != nil {
			t.Fatal(err)
		}
	}
	active, err := d.GetActiveBlocks()
	if err != nil {
		t.Fatal(err)
	}
	// A browser closed for lacking the extension: the website blocks' doing.
	logEventFor(d, db.EventBrowser, websiteBlocks(active), "")
	for scope, want := range map[string]int{"": 1, "a": 1, "b": 1, "apps": 0} {
		if n, _ := d.CountEvents(scope, 0); n != want {
			t.Errorf("browser events for %q = %d; want %d", scope, n, want)
		}
	}
	// Tampering gets around every active block.
	NoteDaemonStart(d)
	NoteDaemonStart(d)
	for scope, want := range map[string]int{"": 2, "a": 2, "b": 2, "apps": 1} {
		if n, _ := d.CountEvents(scope, 0); n != want {
			t.Errorf("events for %q after tampering = %d; want %d", scope, n, want)
		}
	}
	// With no block to blame, the event still counts for the computer.
	logEventFor(d, db.EventBrowser, nil, "")
	if n, _ := d.CountEvents("", 0); n != 3 {
		t.Errorf("global events = %d; want 3", n)
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestTamperSigns(t *testing.T) {
	d := testDB(t)
	NoteDaemonStart(d)
	if n, _ := d.CountEvents("", 0); n != 0 {
		t.Fatal("the first start in a boot counted as tampering")
	}
	NoteDaemonStart(d)
	if n, _ := d.CountEvents("", 0); n != 1 {
		t.Errorf("a second start in the same boot logged %d events; want 1", n)
	}
	// §3.10: not after a crash the daemon reported, nor after an upgrade.
	NoteDaemonCrash(d, "test")
	NoteDaemonStart(d)
	old := daemonBinary
	t.Cleanup(func() { daemonBinary = old })
	daemonBinary = func() string { return "a newer program" }
	NoteDaemonStart(d)
	if n, _ := d.CountEvents("", 0); n != 1 {
		t.Errorf("a crash or an upgrade counted as tampering: %d events", n)
	}
	NoteDaemonStart(d)
	if n, _ := d.CountEvents("", 0); n != 2 {
		t.Errorf("a restart after the upgrade wasn't counted: %d events", n)
	}
	if got := clockDrift(0, 0, 10*time.Minute, 5*time.Second); got != 10*time.Minute-5*time.Second {
		t.Errorf("drift = %s", got)
	}
	if got := clockDrift(0, 0, 5*time.Second, 5*time.Second); got != 0 {
		t.Errorf("drift with both clocks moving = %s", got)
	}
}

// An open quota session spends only the time its block was in use.
func TestQuotaSpendsUse(t *testing.T) {
	d := testDB(t)
	if err := d.CreateBlock("games"); err != nil {
		t.Fatal(err)
	}
	if err := d.AddApps("games", []string{"steam"}); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	s := quota.New(600, now.Unix(), quota.DayOf(now))
	s.Open = true
	if err := d.SaveQuota("games", s); err != nil {
		t.Fatal(err)
	}
	// Twenty seconds pass with nothing in use: nothing is spent.
	if err := reconcileQuotas(d, now.Add(20*time.Second), now.Unix()); err != nil {
		t.Fatal(err)
	}
	if q, _ := d.GetQuota("games"); q.Used != 0 || !q.Open {
		t.Fatalf("idle session: %+v", q)
	}
	// Steam in front for 5 seconds, then a forged report for a closed
	// session's block.
	noteQuotaApps(d, []string{"firefox", "steam"}, 5)
	addQuotaUse("other", 50)
	if err := reconcileQuotas(d, now.Add(25*time.Second), now.Unix()); err != nil {
		t.Fatal(err)
	}
	if q, _ := d.GetQuota("games"); q.Used != 5 {
		t.Errorf("used = %d; want 5", q.Used)
	}
}

// A quota keeps its block on as a scheduled block without a schedule; the
// schedule check must leave it on.
func TestScheduleLeavesQuotaBlockOn(t *testing.T) {
	d := testDB(t)
	if err := d.CreateBlock("games"); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if err := d.SaveQuota("games", quota.New(600, now.Unix(), quota.DayOf(now))); err != nil {
		t.Fatal(err)
	}
	if err := d.ActivateBlock("games", false, 0, 0, true); err != nil {
		t.Fatal(err)
	}
	if err := reconcileSchedules(d, now); err != nil {
		t.Fatal(err)
	}
	if b, _ := d.GetBlock("games"); !b.Active {
		t.Fatal("the schedule check turned a quota block off")
	}
	// Without the quota the schedule still never switches it off
	// (R-SCHED-1: only the user does).
	if err := d.DeleteQuota("games"); err != nil {
		t.Fatal(err)
	}
	if err := reconcileSchedules(d, now); err != nil {
		t.Fatal(err)
	}
	if b, _ := d.GetBlock("games"); !b.Active {
		t.Fatal("the schedule check switched a block off")
	}
}

// The extension's visits are kept only while recording, as sites.
func TestVisitsRecorded(t *testing.T) {
	d := testDB(t)
	handler := visitHandler(d)
	post := func(header bool, address string) int {
		r := httptest.NewRequest(http.MethodPost, "http://"+RulesAddress+"/visit", strings.NewReader(`{"url": "`+address+`"}`))
		r.Host = RulesAddress
		if header {
			r.Header.Set(ExtensionHeader, "1")
		}
		w := httptest.NewRecorder()
		handler(w, r)
		return w.Code
	}
	post(true, "https://example.org/")
	if sites, _ := d.RecordedSites(); len(sites) != 0 {
		t.Fatalf("recorded %q while not recording", sites)
	}
	if rules, _ := BuildRules(d); rules.Recording {
		t.Error("the rules say recording while it is off")
	}
	if err := d.StartRecording(db.Recording{Cluster: "c"}); err != nil {
		t.Fatal(err)
	}
	if rules, _ := BuildRules(d); !rules.Recording {
		t.Error("the rules don't say recording")
	}
	if post(false, "https://nope.example/") != http.StatusForbidden {
		t.Error("a visit without the extension's header was accepted")
	}
	for _, address := range []string{"https://www.Example.org/a?b=c", "https://example.org/other", "http://login.example.org:8080/",
		"http://127.0.0.1:8000/", "http://localhost/", "about:blank", "moz-extension://x/blocked.html"} {
		post(true, address)
	}
	sites, _ := d.RecordedSites()
	if got := strings.Join(sites, " "); got != "example.org login.example.org" {
		t.Errorf("recorded %q", got)
	}
}

// R-WARN-1: a list's logout is announced before it happens, once.
func TestListLogoutAnnounced(t *testing.T) {
	d := testDB(t)
	did := fakeDevice(t)
	old := warnDelay
	warnDelay = 300 * time.Millisecond
	t.Cleanup(func() { warnDelay = old })
	c := Consequence{Kind: db.ConsequenceLogout}
	runAnnounced(d, c, "test")
	runAnnounced(d, c, "test") // a second hit meanwhile
	time.Sleep(100 * time.Millisecond)
	if got := joinDid(did); got != "notify" {
		t.Fatalf("before the delay: %q; want one announcement", got)
	}
	// The logout runs on the timer's goroutine after a DB write: a loaded
	// runner can take longer than the delay (ROADMAP A17), so wait for it.
	got := ""
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if got = joinDid(did); got == "notify notify logout" {
			break
		}
	}
	if got != "notify notify logout" {
		t.Errorf("after the delay: %q", got)
	}
}

// §3.3: an open allowance session lifts its block; the block stays on.
func TestAllowanceSessionLifts(t *testing.T) {
	d := testDB(t)
	for _, name := range []string{"games", "off"} {
		if err := d.CreateBlock(name); err != nil {
			t.Fatal(err)
		}
	}
	if err := d.ActivateBlock("games", false, 0, 0, false); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	s := quota.New(600, now.Unix(), quota.DayOf(now))
	s.Open = true
	for _, name := range []string{"games", "off"} {
		if err := d.SaveQuota(name, s); err != nil {
			t.Fatal(err)
		}
	}
	if err := reconcileQuotas(d, now, now.Unix()); err != nil {
		t.Fatal(err)
	}
	// §3.3: a session only lifts its block; the daemon never switches a
	// block on or off.
	if b, _ := d.GetBlock("games"); !b.Active {
		t.Fatal("an allowance block is off during its session")
	}
	if b, _ := d.GetBlock("off"); b.Active {
		t.Fatal("the daemon switched an allowance block on")
	}
	active, _ := d.GetActiveBlocks()
	if got := enabledBlocks(d, active, now.Unix()); len(got) != 0 {
		t.Errorf("enabled during the session: %+v", got)
	}
	saved, _ := d.GetQuota("games")
	saved.Open = false
	_ = d.SaveQuota("games", *saved)
	if got := enabledBlocks(d, active, now.Unix()); len(got) != 1 {
		t.Errorf("not enabled after the session: %+v", got)
	}
}

// §3.6: an allowance without a session limit lifts its block by itself
// while time is left, locked too; a session limit waits for its opening.
func TestAllowanceOpensByItself(t *testing.T) {
	d := testDB(t)
	for _, name := range []string{"games", "limited"} {
		if err := d.CreateBlock(name); err != nil {
			t.Fatal(err)
		}
		if err := d.AddApps(name, []string{"steam"}); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	if err := d.ActivateBlock("games", true, 0, now.Add(time.Hour).Unix(), false); err != nil {
		t.Fatal(err)
	}
	s := quota.New(3600, now.Unix(), quota.DayOf(now))
	if err := d.SaveQuota("games", s); err != nil {
		t.Fatal(err)
	}
	s.MaxSessions = 2
	if err := d.SaveQuota("limited", s); err != nil {
		t.Fatal(err)
	}
	if err := reconcileQuotas(d, now, now.Unix()); err != nil {
		t.Fatal(err)
	}
	if q, _ := d.GetQuota("games"); !q.Open {
		t.Fatalf("a locked block's allowance stayed closed: %+v", q)
	}
	if q, _ := d.GetQuota("limited"); q.Open {
		t.Fatalf("a session limit opened by itself: %+v", q)
	}
	// Spent: the block is enabled again and stays so.
	spent, _ := d.GetQuota("games")
	spent.Used = 3600
	spent.Open = false
	_ = d.SaveQuota("games", *spent)
	if err := reconcileQuotas(d, now.Add(time.Second), now.Unix()); err != nil {
		t.Fatal(err)
	}
	if q, _ := d.GetQuota("games"); q.Open {
		t.Fatalf("a spent allowance opened: %+v", q)
	}
	// A session the user ended stays ended until the next period.
	ended, _ := d.GetQuota("games")
	ended.Used, ended.Ended = 0, true
	_ = d.SaveQuota("games", *ended)
	if err := reconcileQuotas(d, now.Add(2*time.Second), now.Unix()); err != nil {
		t.Fatal(err)
	}
	if q, _ := d.GetQuota("games"); q.Open {
		t.Fatalf("an ended session opened again: %+v", q)
	}
	next := now.Add(25 * time.Hour)
	if err := reconcileQuotas(d, next, next.Unix()); err != nil {
		t.Fatal(err)
	}
	if q, _ := d.GetQuota("games"); !q.Open || q.Ended {
		t.Fatalf("the next period didn't open it: %+v", q)
	}
}

// Owner 2026-12-16: the notifications settings say what an action's
// notification shows and how much; the warnings R-WARN-1 and R-WARN-2 ask
// for always come.
func TestActionNotificationLevels(t *testing.T) {
	d := testDB(t)
	fakeDevice(t)
	var got []string
	notifyDesktop = func(title, body string) { got = append(got, title+"|"+body) }
	warn := Consequence{Kind: db.ConsequenceWarning, Found: "Page: https://x.example/"}
	run := func() string {
		t.Helper()
		got = nil
		if err := Run(d, warn, "A page matched the list 'L' of block 'b'."); err != nil {
			t.Fatal(err)
		}
		return strings.Join(got, ";")
	}
	set := func(o NoticeOptions) {
		t.Helper()
		if err := SaveNoticeOptions(d, o); err != nil {
			t.Fatal(err)
		}
	}
	if want := "Killer Chicken 9000: warning|A page matched the list 'L' of block 'b'."; run() != want {
		t.Errorf("default: %q, want %q", run(), want)
	}
	set(NoticeOptions{Advance: []int{5}, Action: ActionFound})
	if want := "Killer Chicken 9000: warning|A page matched the list 'L' of block 'b'.\nPage: https://x.example/"; run() != want {
		t.Errorf("found: %q, want %q", run(), want)
	}
	set(NoticeOptions{Advance: []int{5}, Action: ActionTitle})
	if want := "Killer Chicken 9000: warning|"; run() != want {
		t.Errorf("title: %q, want %q", run(), want)
	}
	set(NoticeOptions{Advance: []int{5}, Action: ActionNothing})
	if s := run(); s != "" {
		t.Errorf("nothing: %q", s)
	}
	set(NoticeOptions{Advance: []int{5}, Off: []string{"action-warning"}})
	if s := run(); s != "" {
		t.Errorf("warnings off: %q", s)
	}
	// R-WARN-1: the minute's warning before a logout comes at every level.
	title, body, ok := actionNotice(NoticeOptions{Action: ActionNothing, Off: []string{"action-logout"}}, db.ConsequenceLogout, true,
		"Killer Chicken 9000: you will be logged out in 60 seconds", "why", "found", "Save your work.")
	if !ok || title == "" || body != "Save your work." {
		t.Errorf("mandatory warning: %v %q %q", ok, title, body)
	}
}
