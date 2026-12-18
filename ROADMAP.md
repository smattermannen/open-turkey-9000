# KC9K Roadmap

Code status against `SPEC.md`. The only status file.

Rules: every item cites a § or rule ID (unagreed work goes in §5 first).
Update in the same commit as the code. A wrong status is fixed, not built
on; write "Unchecked" rather than guess. Order: §0 first, top to bottom,
then §2; Windows (§4) alongside them. Finished items are deleted (built
behaviour lives in `notes/`, history in git).

Status: Built, Partial, Differs (built unlike SPEC), Not built, Unchecked.
Sizes: S < 1 day, M days, L ≥ week.

## Index

One row per open item; find it with ``grep -n '`A3`' ROADMAP.md``. New
items get the next ID of their group and a row; a finished item loses its
row. Needs: **agent** (code, cloud or test machine); **box** (agent on the
test machine: root, X11, real browsers, screenshots); **vm** (box in a VM
with a snapshot: logout, shutdown, network cuts, strict mode, reboots);
**owner** (decision, verdict, real hardware). Windows: **win-ci**
(`windows-latest`), **win-vm** (Windows VM with a snapshot), **laptop**
(owner's Windows laptop: may break, factory reset acceptable, never trip
its bypass prevention).

| ID | Item | SPEC | Notes | Needs |
|---|---|---|---|---|
| L1 | Limited release: what is fixed now, what waits | principle 9, §4.11, §4.14, §4.15 | extension, sync, gui | agent, owner |
| G1 | GUI redesign from the approved mockup (owner 2026-12-18): GTK, then Windows | §4 Layout, §4.2, R-GUI-3 | gui, gui-windows | agent, win-ci, owner |
| A17 | Flaky CI checks fixed: Windows desktop check's lost key left | principle 9 | testing | win-ci |
| A19 | Owner report 2026-12-15, part 1: Windows UI tests and Android build in CI; the owner's look | §3.6, §4.3, §4.6, §4.10, R-GUI-3 | allowance, gui, gui-windows, circadian | win-ci, owner |
| A20 | Owner report 2026-12-15, part 2: blocked page, phrase editor names, actions button, ads, wording | §4.3, §3.9, R-PAGE-1 | extension, lists, actions | agent |
| A21 | Owner report 2026-12-16: allowance, multi-word entries, joined phrases, web results, embedded, ad groups, one SafeSearch, wording; blocked page, notification settings | §3.6, §3.9, §4.10, R-PAGE-1 | allowance, lists, extension, browsers, hotkeys | agent |
| A22 | Owner report 2026-12-16: block and phrase editor (one Save edits, speed, Apply all, locks, phrase names, Actions, no hints) | §4.3, principle 9, R-WEAK-1 | lists, gui, gui-windows | agent, win-ci |
| A1 | `no-images` GIFs: the owner's own site; pseudo-element GIFs left empty after address → text → unmatched page | §3.9 | extension | box, owner |
| A2 | Looks from page text: real use on the laptop | §3.9 | extension | owner |
| A4 | Brightness slider gone, night light off | §4.10 | circadian | box |
| A12 | R-LOCK-12: a person clicks Lock and Cancel | R-LOCK-12 | hotkeys, locks | owner |
| B5 | Rendered terms on real sites (box); hotkeys on a real keyboard (owner); GNOME (vm) | §3.1, §4.13 | extension, hotkeys | box, vm, owner |
| B8 | Use counting with a person; run `ci/lockedhint_check.sh` on the desktop | §3.7 | allowance | box |
| B11 | Social media settings beyond Shorts; playlists; places; text break | §3.2, §3.6 | extension, automation | box |
| B12 | Chrome: a person opens the popup and tries to remove the extension | §3.13 | browsers | owner |
| D3 | Instagram "Following only": logged in, no suggested posts | §3.2 | extension | owner |
| 2.1 | Circadian on a laptop backlight, ddcutil, several screens, GNOME/MATE | §4.10 | circadian | owner, vm |
| 2.2 | Ad trigger: gambling domains seen live; by-page browser test | §3.9 | actions | agent, box |
| 2.4 | SafeSearch per engine in LibreWolf | §4.10 | browsers | box |
| 2.6 | PAM root guard (`ci/strict_pam_vm_test.sh`, never run); firmware lock on real firmware | §4.10 | device | vm, owner |
| 2.7 | Text lock's challenge window on a real desktop | R-LOCK-5, §4.6 | locks | box |
| 2.8 | Every Partial/Not built row of §1 | see §1 | see §1 | agent |
| 2.9 | Tamper settings: LibreWolf parts (box); `ci/tamper_vm_test.sh` (never run) | §4.10 | browsers, extension, install | box, vm |
| 2.10 | Cross-device sync: Windows GUI, Android, the real Supabase project (CLI, GTK, fake built) | §4.14, §6 2026-11-23 | sync, db-project | agent, owner |
| 2.11 | One-click installer: `.deb` built (clean Mint VM left), MSI; Android open | §4.11, §6 2026-11-23, §7 | install, install-windows | agent, vm, owner |
| 2.12 | Chrome, Edge, Firefox, Bing as supported browsers everywhere (Windows, Linux: waiting for 2.17 and Mozilla's signature) | §3.13, §4.10 | browsers, windows-layers | agent, owner, win-vm |
| 2.13 | Accountability partner: email provider, Windows GUI, more lock kinds | §4.15 | sync | owner, agent |
| 2.14 | Website: owner's host and address; account sign-in | §4.16 | website | agent, owner |
| 2.15 | Search results from blacklisted addresses: the engines' real pages | R-PAGE-2 | extension | box |
| 2.16 | "Show dark web pages while dark mode is on": real sites, LibreWolf's window and Chrome on the desktop | §4.10 | circadian, browsers | box |
| 2.17 | Chrome extension in the Chrome Web Store (unlisted) | §3.13, §6 2026-11-21 | browsers, windows-layers | owner, agent |
| 2.18 | License: owner's key pair, 50 beta keys, which extras are paid | §4.17, §7 | license | owner, agent |
| C1 | Build for the brothers' computers with `TAGS=devmaster` | §4.11 | install | agent |
| C2 | Remove test helpers | §4.11 | install | agent |
| C3 | Android: tapping jumps to the top; app works like the computer's GUI | R-GUI-3 | android | agent |
| C4 | Android places: map and GPS instead of Wi-Fi | §3 Place | android, automation | agent |
| N0 | Android plan (SPEC §8) agreed; §7's Android questions | §8, §7 | — | owner |
| N1 | Android foundation | §8.1, R-ANDROID-3 | android/CLAUDE.md | agent |
| N2 | Android blocks, lists, extension, VPN layer, apps | §8.2, §8.3 | android/CLAUDE.md | agent, owner |
| N3 | Android locks and passwords | §8.3, R-LOCK-1–12 | android/CLAUDE.md | agent, owner |
| N4 | Android automation, places, modes, monk mode, Frozen Chicken | §8.3 | android/CLAUDE.md | agent, owner |
| N5 | Android breaks, allowance, statistics, notifications | §8.3 | android/CLAUDE.md | agent, owner |
| N6 | Android actions, bypass prevention, presets, recording, projects | §8.3 | android/CLAUDE.md | agent, owner |
| N7 | Android protection, guided setup, circadian rhythm, accessibility layer | §8.4, R-ANDROID-4 | android/CLAUDE.md | agent, owner |
| N8 | Android wide screens, accessibility, three phones end to end | §8.5, R-ANDROID-1 | android/CLAUDE.md | owner |
| N9 | Android bugs found by reading the code (2026-12-05) | R-WEAK-1–5, R-LOCK-9, R-ANDROID-5, §3.4, §8 | android/CLAUDE.md | agent, owner |
| W57 | Windows bugs found by reading the code (2026-12-05) | R-LOCK-12, R-LOCK-6, R-GUI-1, R-GUI-3, §3.10, §3.11, §4.3, §4.5, §4.10, §4.11, §4.13 | gui-windows, windows, install-windows | agent, win-ci |
| W60 | Windows made simpler (2026-12-05): strict mode = no administrators, time rights, monk mode by WFP, places leave Wi-Fi alone, Firefox by registry, one boot sync, challenge window only, task manager policies, brightness IOCTL, LibreWolf overrides off, remote debugging policy, GUI words and parsing in the CLI | §6 2026-12-05 (later), R-MONK-2, R-GUI-1, R-ESCAPE-1, R-LOCK-5, §3.8, §3.10, §4.6, §4.10 | windows-tamper, windows-layers, windows, gui-windows, gui, automation, device, browsers | agent, win-ci, win-vm, laptop |
| W2 | Windows web layers: real browsers obeying; Chrome Web Store ID | §3.13, §4.10 | windows-layers | win-vm, laptop, owner |
| W3 | Windows apps and desktop: notifications, challenge window on a real keyboard, lock freeze | §3.1, §3.7, §3.8, §4.8, §4.13, R-LOCK-5 | windows-layers | win-vm, laptop |
| W4 | Windows GUI on a real desktop: Narrator, scaling, drag and drop | §4.1–4.13, R-GUI-1–3 | gui-windows | win-vm, laptop |
| W5 | Windows tamper protection: boot/Safe Mode | §3.10, §4.10 | windows-tamper | win-vm, laptop |
| W6 | Windows circadian: gamma, brightness, Night light | §4.10 | windows-layers | win-vm, laptop |
| W7 | Windows MSI: signing certificate, first tag, Apps & features by a person | §4.11 | install-windows | owner, win-vm |
| W61 | Windows beta before Christmas 2026: setup.exe, license, website, signing, first tag | §6 2026-12-11, §4.11, §4.16, §4.17 | install-windows, license | agent, owner, win-vm |
| W10 | Places on Windows: real networks | §3.6, R-MODE-5 | windows-layers, automation | laptop |
| W13 | Recovery path on Windows: a real Safe Mode boot | R-ESCAPE-1 | windows-tamper, device | win-vm |
| W19 | Firmware lock on Windows: real firmware | §3.8, §4.10 | windows-tamper, device | laptop, owner |
| W24 | Strict mode: Sandbox, Hyper-V, WSL 2 | §3.8 | windows-tamper, device | win-vm |
| W25 | Strict mode's noexec on Windows 11 Home | §3.8 | windows-tamper, device | laptop |
| W50 | Freeze fixed, idle soak hard in CI; the laptop confirms it | principle 1 | windows, windows-layers | laptop |
| W54 | Windows layout as GTK: built, CI green; the owner's look on the laptop | §4.1–4.13 | gui-windows | owner |
| A14 | Clip curves mirrored, tested in Go, C#, GTK; the owner's look on the laptop | §4.10 | circadian | owner |

## 0. Fix what exists

**Android resumed** (owner, 2026-11-24: "take all functionality from the
Windows app and put it in the Android app"): its plan is SPEC §8, its
items §3.1.

- [ ] `L1` **Limited release** (owner 2026-12-17: "put future
  functionality and half built things on hold … make sure that what we
  have now WORKS and WORKS WELL"). The release: the computer program
  (Linux `.deb`/`install.sh`, Windows setup.exe/MSI, W61), GTK and
  Windows GUIs, the extension in LibreWolf (Firefox family). Order:
  - Now (agent): bugs in what ships, in §0 order: `A17` (CI only),
    owner reports as they come. `A22`'s left `gui-state` cost is the
    entries themselves: gui-state hands every entry to the GUI (150 ms per
    refresh with a 100,000-entry block, 17 ms empty); entries on demand
    changes both GUIs, after the release unless the owner sees it. Done
    2026-12-17: YouTube video stopping after about a minute (extension
    1.37.1, `notes/extension.md`); the account, sync and accountability
    partner hidden in a build without KC9K's cloud (`gui-state` `cloud`;
    GTK Account page, the lock dialog's partner box, Partner holds it;
    Windows and Android have none); SQLite transactions begin immediate
    (`TestTransactionReadThenWriteBesideAnotherWriter`, `notes/db-project.md`).
  - Now (owner): W61's list (signing, keys, host, first tag); the Chrome
    Web Store listing (`2.17`: Chrome and Edge on Windows wait only for
    its ID; Chrome and Chromium on Linux work now); Mozilla's signature
    for Firefox (`2.12`); real use on the laptop for §0.2.
  - On hold until after the release: Android (`C3`, `C4`, `N0`–`N9`,
    A21's Android part), cross-device sync (`2.10`), accountability
    partner (`2.13`), website sign-in (`2.14`'s account part), browsers
    on Android (`2.12`'s Android part),
    `2.11` beyond the `.deb` and setup.exe, W60's remaining steps (only a
    bug in them is fixed now), `2.1`'s several screens and GNOME/MATE,
    `2.6`, testers (`C1`, `C2`). Their code stays; nothing new is built
    on them.

- [ ] `A17` **Flaky CI checks** (found 2026-11-23 while fixing A16).
  Linux and Android part done: `ci/match_test.js` (fastest of 3 rounds)
  and Android `RulesServerTest` (port 0) passed 48 `Test` runs in a row
  (698–745); the runs' other failures before 698 were work in progress,
  each fixed by a later commit (none flaky). Later found and fixed
  (2026-11-24): `TestInputsKeptForTheSameBlocks` took 108 ms against 100 in
  one round on a loaded runner (branch run 748); it and
  `TestPolicySetsFollowThePolicy` judge by the fastest of 5 rounds, same
  bound. Fixed 2026-12-11: `TestWinProcKillTree` looked for cmd.exe's
  ping after a fixed second (a busy runner was slower, main's run after
  W61); it waits for the child up to 10 s. Fixed 2026-12-16:
  `TestListLogoutAnnounced`'s logout came after its fixed 500 ms (a DB write
  on a loaded runner, main's `Test` on A21); it waits up to 5 s. Left, Windows: seen (Windows run 215,
  no Windows change): `ci/windows_desktop_test.ps1`'s "the challenge typed
  in the window unlocks the block" got 50 % accuracy (a posted key lost),
  so `ci-lock` stayed locked and "uninstall" failed after it; passed in
  runs 211 and 213; seen again 2026-12-14 and 2026-12-16. Not fixed. Done when: each passes 10 runs in a row
  (`Test` dispatched by hand on the fix).

### 0.1 Code contradicting `SPEC.md`

- [ ] `G1` **GUI redesign** (owner 2026-12-18 approved the mockup
  "Killer Chicken GUI mockup": "This is good. Build it."; SPEC §4 Layout,
  §4.2). One step per merge, GTK first, each mirrored on Windows after:
  (1) design layer from the system accent, soft shadows, narrow column;
  sidebar Overview, Blocks, Statistics, Settings, the other pages from
  Settings; (2) Overview; (3) block list rows; (4) block view tabs and
  collapsed lists; (5) Schedule tab; (6) lock dialog; (7) Windows.
  Done: (1)–(6) on GTK (`notes/gui.md` Look, Sidebar, Overview, Blocks
  page, Lists, Schedule tab, `confirm_lock`; every `ci/gui_*_smoke.py` passes).
  Windows: (1)–(3), the tabs of (4), (5), (6) done (`notes/gui-windows.md`
  Design, Pages, Controls; Windows GUI CI green); collapsed lists with ⋯ not yet
  (each list's controls are what the UI tests drive: open them first).
  Gap vs SPEC §4 Layout: a list's test mode, actions and presets are
  still in its opened body, not its ⋯ menu; the block view has no
  sentence on what its lock allows (owner's no-explaining-texts rule,
  R-GUI-3, pulls the other way: ask).

- [ ] `A21` **Owner report 2026-12-16.** Built: an allowance lets the
  app run at once (`allowance set` opened no session before applying,
  `TestAllowanceSetLetsTheAppRun`); multi-word entries stay whole on
  Android too (`Entries.split`, words as `url_terms`; desktop CLI and GUIs
  already did, `TestGUIParse`). Left: the Android unit tests and
  `ci/android_rules_test.js` in CI. Joined phrase terms (R-PHRASE-4:
  `[step] [dad]` matches "stepdad", `kc9kPhraseJoined`, `ci/match_test.js`);
  web-only leaves gemini.google.com (`ci/android_background_test.js`);
  block embedded content off by default (tamper protection's setting;
  `TestEmbeddedOffByDefaultKeptUnderLock`, Android `embedded_off`); ad
  groups general, gambling, crypto (were there) and *Adult* (a group
  again, `TestMigrateRetiredAdGroups`), none ticked by default; one
  SafeSearch: GUIs already had one switch; now one unlock
  (`browser unlock safesearch`, `TestSafeSearchUnlocksAsOne`) and one
  Android switch named *SafeSearch*; no porn or similar words left in UI,
  presets, data or tests (the old phrase example was already gone; ad
  network domains kept as they are). Part B: blocked page (built in A20)
  now says *See why* / *Show what was found* / *Blacklist*, HH:MM, and
  any password (the block's lock, any access password) keeps back what
  was found (`TestRulesSoonTestAndDetails`); the website's picture shows the
  new page. Notifications when an action runs: level and per-action
  switches (`notifications action`, `TestActionNotificationLevels`, GTK
  smoke, Windows Core fixture; Windows UI not run). Explanatory text
  gone in the touched Settings parts (tamper protection help lines,
  *(longer weakens)*, the `2,5` hint); labels stay. `ci/integration.sh`
  follows: an allowance opens by itself, the wildcard policy check turns
  embedded blocking on. M

- [ ] **Owner report 2026-12-15** (real use on the laptop).
  - [ ] `A19` Part 1 built on Linux, Windows and, for hidden buttons,
    Android: an allowance without a session limit lifts a locked block by
    itself (`reconcileQuotas`, `TestAllowanceOpensByItself`); buttons
    that can't be used are hidden, not greyed out; Breaks & allowance and
    Bypass prevention open from the block's buttons; one *Save edits*
    (no Save numbers, thresholds, allowance, Pomodoro, reward, break or
    phrase-change buttons; switches for allowance, Pomodoro, reward);
    *Supported browsers* without install; one *SafeSearch*
    (`browser safesearch`); explaining texts and help buttons removed;
    a typed line is one entry unless every part is a site
    (`TestGUIParse`); social media *Apply all* (`social B all on`);
    *New block*/*New mode* on top; every lock in the lock dialog; the
    clip handled as FL Studio's (right-drag adds, point menu, curve modes
    single/double/hold/stairs, `TestCurveModes`). GTK smoke tests and
    `windows/gui/check.sh` pass. Left: the Windows UI tests in CI (changed
    for the new layout, never run), the Android build, the owner's look. M
  - [ ] `A20` Part 2. Built: the blocked page (§4.10 Blocked page: empty,
    corner "Blocked", *see why*, what was found; `notifications page`,
    `available`; `block why B`; `ci/match_test.js`, `ci/background_test.js`,
    `TestBlockedPageSettings`, `TestRulesAvailable`; `ci/extras_test.py`
    changed, not run). Phrases and term sets named (default *Phrase N*,
    *Term set N*, `Name: [Set: a] [b]`; a rename never weakens,
    `renamesPhrase`; phrase sets *Phrase set N*); the set lists names; the
    block page shows "name: phrase"; "word set" → "term set" everywhere.
    Actions behind one *Actions* button with *Looks at*; GUI-made blocks,
    lists, phrase sets get no action (`--no-action`; the command line keeps
    *block* by default: 94 tests and scripts rely on it); saving a block
    whose lists do nothing asks (Go back / Save anyway / Don't show again,
    per block, a GUI preference). Ads: groups general, gambling, crypto as
    check boxes when Ads is ticked, none preloaded; a group name is never a
    term (`PageEntries`); adult and dating groups retired
    (`migrateRetiredAdGroups` writes out their domains). Examples without
    porn and the old phrase example, tests included. Linux and Windows
    GUIs; GTK smokes, `windows/gui/check.sh` and Go tests pass. Left: the
    Windows UI tests in CI (changed, `SavingWithNoActionAsks` new); Android
    phrase names (its parser reads no names yet). M

- [x] `A22` **Owner report 2026-12-16** (block and phrase editor, all
  three GUIs where they have it). Built: editing in a block was slow
  (principle 9): every command's two database opens read every entry
  (`migrateRetiredAdGroups`, `migrateCombinations`; 650 ms per command
  with 700,000 entries, now ~50 ms), and both GUIs refilled a whole list
  for one entry (GTK `_replace`, Windows `ListDiff`); tests
  `TestOpenCostIndependentOfEntries`, `ci/gui_lists_smoke.py`,
  `ListDiffTests`. Phrase editor (GTK, Windows): *Add phrase* is the
  only way to a new phrase (*Phrase N*), the editor hidden until one is
  opened, a new phrase listed "(not saved)" and stored by *Save edits*
  like every edit, no *New phrase* or save of its own; phrase names stored
  (`migratePhraseNames`, also on project import; `TestMigratePhraseNames`).
  *No action selected* asks *Don't show again for* each blacklist or
  phrase set (GTK pref `no_action_quiet`, Windows `NoActionQuiet`).
  Explaining texts gone from the editors (test mode, new list, users,
  block lock dialog, text break, apps, hidden-list cover). Android:
  *Apply all* for social media settings (`setSocialAll`). Already built
  (checked): one *Save edits* (GTK and Windows have no other save in a
  block), *Apply all* (GTK, Windows), every lock at once (no *More
  locks*), one *Actions* button, no action ticked, "term set" in every
  user-facing word. Tests: `ci/gui_phrase_smoke.py`,
  `ci/gui_phrase_edit_smoke.py`, `ci/gui_lists_smoke.py`; Windows
  `PhraseSetsInTheCard`, `PhrasesChangedTheHardWay`,
  `SavingWithNoActionAsks`. Left: `gui-state` still reads every entry of
  every block through `enforce.AnyLock` / `extensionUsers` (~130 ms with
  a 100,000-entry block; `enforce` belongs to another session's work);
  Android has no drafts (each edit applies at once) and its phrase parser
  reads no names; Windows Automation's schedule-lock *Save* (another
  session's area). Checked: GTK smokes, `make check` (db, cli),
  Android unit tests, full Windows GUI CI run green. M

- [ ] **Owner report 2026-11-20** (D3 left).
  - **D3** Instagram `instagram:following-only`: `/` → `/?variant=following`
    (`social.js` redirect with a stopping `query`; `ci/match_test.js`);
    checked on the real site logged out (no loop, SPA navigation too).
    Left (owner): logged in, the feed shows only accounts followed; nothing
    hides suggested units (CSS can't match their text).

- [ ] **Owner report 2026-11-15** (real use on the laptop; top priority).
  Check against the latest build before calling one fixed.
  - [ ] `A1` `no-images` doesn't hide GIFs (§3.9: animated GIFs included).
    Fixed and checked locally and on real GIF sites in LibreWolf
    (`<img>`, pseudo-elements, `image-set()`, shadow roots, late content;
    `ci/content_harness_test.js`, `ci/extras_test.py`). Open: seen twice,
    cause not found: after address-matched → text-matched → unmatched page
    of one local site (one GIF address, `no-store`), the unmatched page's
    pseudo-element GIFs stay empty (its `<img>` shows); text → unmatched
    and address → unmatched are fine. Left: the owner's own site (which?). S
  - [ ] `A2` Looks from page text (greyscale, no-images, no-video)
    unreliable and lifted for a moment on every click (§3.9). Causes fixed
    (one reset point `enterAddress`, looks carried until first read,
    user-origin sheet `syncLookCss`); `extras_test` and `browser_test` pass
    in LibreWolf on local pages. Left: real use on the laptop. S
  - [ ] `A4` Desktop brightness slider gone from the menu; blue-light filter
    toggles; desktop night light turns itself off while its switch shows
    on, also with circadian and strict mode off (§4.10: off touches
    nothing). Fixed: KC9K saves the ramp it set (`circadian.applied`), gives
    plain ramps back only if that one is still on, pauses on someone
    else's ramp (`TestCircadianGammaAfterRestart`); backlight never written
    with its clip off; strict lockdown's polkit rule now allows the
    backlight helper and colord. Left: the brightness slider gone with
    strict mode off is unexplained; confirm both on the laptop (`kc9k
    circadian`, `journalctl -u kc9k | grep circadian`, whether it stops
    with the daemon stopped). M

- [ ] `A12` **R-LOCK-12 gaps**: `kc9k monk`, `project import`, `block
  import` confirmed (`confirm_test.go`). The hotkey press dialog
  (`blocker.ConfirmDesktop`, zenity) ran live: times out after 60 s with
  nothing locked; synthetic keys ignored. Left: a person clicks Lock and
  Cancel on an unlocked screen. (S)

- [ ] `N9` **Android bugs, 2026-12-05** (found by reading
  `android/app/src/main/java/org/kc9k/android/`; none reproduced on a
  phone). Fix before more §3.1 work. (M)
  - Weakening let through (R-WEAK-1, R-WEAK-4, R-WEAK-5, R-LOCK-9):
    - `Commands.replacePhrase`: saving a phrase unchanged (or changed only
      in case or spaces) deletes it, unchecked even while locked (`widens`
      is true, then the duplicate-key branch drops the old phrase).
    - `Commands.whySettingsLocked` and `whyDeviceLocked` ignore the
      browser-setting locks (`Store.anythingLocked` counts them): with only
      SafeSearch locked, tamper protection, strict mode and the other
      browser setting can be turned off.
    - `Weakening.strengthens` ignores what `both` means. Disabled by
      default with `both`: adding the first place passes (it then needs
      window and place). Enabled by default with `both`: removing every
      place, or every window, passes (the other alone then lifts it).
    - `WebSettings.turnOn`/`addLock`: browser-setting locks skip
      `lockNeedsPassword`.
    - `addAppExceptions` refuses `*` but takes `*.*` (every app).
    - Wi-Fi off: `DISALLOW_CONFIG_WIFI` doesn't stop switching Wi-Fi on;
      it stays usable until the next forced sync (up to 60 s), again and
      again. Needs `DISALLOW_CHANGE_WIFI_STATE` (Android 13+).
    - `RulesServer`: any local app (`curl` in Termux, another browser with
      the extension) checks in with `X-KC9K-Extension: 1`, so IronFox
      without the extension is never paused.
  - Traps (R-ANDROID-5):
    - Continuous automation plus a schedule lock is locked for good:
      unticking a block's last place or window (allowed while locked, as
      continuous strengthens), or `deletePlace`/`deleteSchedule`, makes it
      always on, so its schedule lock never ends. Nokia mode without
      "Home": every app and Settings paused for good.
    - `Db.model`: an unreadable `kc9k.json` is overwritten by the 0.2
      migration; every block and lock is lost.
    - A Wi-Fi place stays "here" while scans come back empty, so a block
      with Wi-Fi off never lifts when Wi-Fi scanning or location is off.
      `WifiWatcher.inRange` reads Android's cached results as new
      (`lastFix = now`).
    - `DeviceOwnerEnforcer.never()` leaves out the keyboard, Clock and a
      non-system default launcher: a `*` block may pause them (no typing,
      no alarms, no home screen). Unchecked on a phone.
  - Crashes:
    - `GuardService.onCreate` starts a location foreground service; on
      Android 14+ that throws without location permission (before Device
      Owner), killing the app's process; the watchdog repeats it.
    - `Foreground.top`: `queryEvents` returns null before the first unlock
      (Android 11+): a NullPointerException every tick while a website
      block is on.
  - Android 16 (targetSdk 36): `onBackPressed` is never called (Back
    closes the app and ends the session); no insets with forced
    edge-to-edge (bottom bar, the challenge's Done/Cancel, the map's Save
    under the system bars).
  - Other:
    - `setWifiPlace` defaults to 2 networks needed: a new Wi-Fi place with
      one network in range always fails.
    - `Commands.unlocked` returns `NEEDS_PASSWORD` without `needsPassword`
      (a toast instead of asking).
    - `ExtensionGuard`: `checkedIn` never resets, so every IronFox cold
      start gets 5 s; likely paused at most launches. The pause notice
      always says 2 minutes (it doubles to 1 h).
    - `ChallengeActivity.onStop` finishes on rotation (the challenge is
      cancelled); `MainActivity.unlocking` and `fileList` aren't saved
      across recreation (a passed challenge or an import is lost).
    - `PlaceWatcher` asks for GPS every 30 s even with no area place;
      `Db.update` rewrites the whole file on every fix, scan read and
      minute.
    - The refused log shows a hidden block's entries (§3.11 block
      password).
    - Small: the Overview while lifted hides blocks that would be on; the
      schedules page's "Used by" ignores modes; an autostart at 23:51–23:59
      can miss its 10 minutes; notice IDs (`key.hashCode()`) can hit 1
      and 2; `RulesServer.stop` leaks its thread pool; the tamper dialog
      dismissed by tapping outside leaves its box ticked; the map's circle
      is lost after panning round the world, the picked point on rotation.
  - Second read, 2026-12-05 *(By claude)*:
    - R-WEAK-3: `WebSettings` refusals (a browser setting off while locked
      or while anything is locked) are only toasted, never written to
      `Model.refused`.
    - `Commands.lock` on an inactive block leaves it off: the lock guards
      nothing, yet counts as locked (pill, trusted time, strict mode,
      tamper stays on). The desktop's start sets locks and switches on.
    - `Commands.lock`: a timer lock not longer than the current one (or a
      shorter challenge) asked together with a new schedule lock is
      dropped without a word; only the schedule lock is set.
    - Schedule lock for good (the trap above) has more paths: `takeOut`
      or `putInMode` into a continuous automation, `setModeAutomation`
      to continuous, and `setScheduleWindows` emptying a schedule an
      enabled-by-default block uses (nothing lifts it any more); each
      passes as a strengthening.
    - `Picker.resolve` lets through every app answering
      `OPEN_DOCUMENT`/`CREATE_DOCUMENT` (`MATCH_ALL`), not only the
      system picker: a paused third-party file manager declaring them
      gets 5 min per tap on Export/Import, again and again. Unchecked
      on a phone.
    - Areas take mock-location fixes (`Location.isMock` not checked):
      with developer options on (strict mode off by default, or its
      debugging part left out), a mock app moves the phone out of a
      place that turns a locked block on.
    - "Lift everything" (open, SPEC §7) needs neither the settings
      password nor anything unlocked, and while lifted
      `Store.whySettingsLocked` skips the settings password too.
    - `MapPickerActivity.save` shows `NEEDS_PASSWORD` as a toast: with a
      settings password, a place any block uses can't be moved unless
      it was typed earlier in the session.
    - `ExtensionGuard`: the pause count resets only after 10 min of
      unbroken check-ins; IronFox closed breaks the run, so on a phone
      it hardly ever resets and pauses stay at 1 h (with the 5 s cold
      start above, most launches).
    - `MainActivity` has no `FLAG_SECURE`: the recents thumbnail keeps
      a revealed block or an access-password area after the session ends.
    - Small: a block named `mode:X` opens the mode X's page; an app
      installed while a `*` block is on runs up to 60 s (resolve cache).
  - Third read, 2026-12-05 *(By claude)*:
    - Before the first unlock (direct boot) `queryIntentActivities`
      finds only direct-boot-aware apps, and the home is Settings'
      FallbackHome: `*` resolves to almost nothing and Settings counts as
      the launcher, so the boot sync unpauses every app paused before.
      After unlock they stay usable until the resolve and `never` caches
      run out (up to 60 s), at every boot. Unchecked on a phone.
    - `ExtensionGuard` state (pause, doubling, checked in) lives in memory:
      a reboot, an update (always allowed) or a service restart ends
      IronFox's pause at once (the first sync unpauses it).
    - Location off freezes an area, Wi-Fi scanning off a Wi-Fi place ("no
      fix changes nothing"): a place that lifts a locked enabled-by-default
      block keeps lifting it anywhere. Strict mode's location part holds
      only with strict mode on (off by default). SPEC (Area, §3.6) is
      silent on no fix: owner.
    - Tamper "other users": only adding is refused; users, guests, work
      profiles and clones made before stay, and their apps are never
      paused. Private space (Android 15, `no_add_private_profile`) isn't
      refused at all.
    - `Commands.lock` on a paused block (as on an inactive one above): the
      pause runs on under the lock.
    - `WifiWatcher`: Android throttles `startScan` (a foreground service
      likely counts as background: 1 scan in 30 min), so arriving at or
      leaving a Wi-Fi place can lag far past 2 min. Unchecked.
    - Tests: `WebSettings` has none; `removeScheduleLock` is in no
      weakening audit list (`CommandsTest.weakeningRefusedAndLogged`).
    - Map picker: a tile that failed once (offline, Wi-Fi off by a block)
      isn't fetched again while the picker is open; "Where I am" reads
      only GPS and network last fixes (not fused), so often "No position
      known yet".
  - Fourth read, 2026-12-05 *(By claude)*:
    - Schedule lock has no lead time (SPEC §3.4: "a user-chosen lead
      time before a window"): `Enforce.locked` holds only while the
      block is enabled, so right before its window it can be switched
      off, paused past the window or deleted. Differs; not in §3.1.
    - `Foreground.top` keeps the last `ACTIVITY_RESUMED`: with IronFox
      in split screen (both resumed, the other app resumed last) or in
      picture-in-picture (paused), it isn't "in front", so it runs
      without the extension for good; a page loaded in the grace also
      plays on in the background. Unchecked on a phone.
    - Areas: entering ignores accuracy (`Area.step`: the fix's point
      inside is enough), so a coarse network fix (±1–3 km) near a place
      that lifts a block lifts it. Wi-Fi places trust BSSIDs, which any
      hotspot can set. SPEC (Area, Wi-Fi place) silent: owner.
    - `Db.write` doesn't fsync before the rename: a power cut can leave
      `kc9k.json` empty, then the migration trap above wipes every block
      and lock.
    - When `whySettingsLocked` counts browser-setting locks (first
      item), `WebSettings.refuseUnlock` must set the setting's own lock
      aside (as `refuseDeviceUnlock`), or a locked browser setting can
      never be unlocked.
    - Small: the settings-password dialog (like the tamper one above)
      dismissed by Back or a tap outside doesn't render, so the switch
      or box stays flipped though nothing changed; `Notices.of` steps
      every minute up to the largest advance (≤ 1440) twice per block,
      each step a `Calendar` (up to ~2900 per block per minute).
  Done when: each is fixed with a Kotlin test (or listed as a phone
  check) and `testDebugUnitTest` passes.

- [ ] `W57` **Windows bugs, 2026-12-05** (found by reading `windows/gui/`,
  `internal/winsvc/`, `internal/winapi/` and `internal/cli/windows_windows.go`).
  The rest was fixed (GUI 2026-12-05: `NestedDialogTests`, `Kc9k.Tests`,
  `TestRevealReadsALinePerBlock`, `test-msi.ps1`'s Startup shortcut).
  Unchecked (win-vm): the tray icon back after Explorer restarts
  (`TaskbarCreated`).

- [ ] `W60` **Windows made simpler, 2026-12-05** (owner agreed; SPEC §6
  2026-12-05, later): each mechanism below replaced by one Windows already
  has. The bugs listed go with the code; W57 points here for them:
  don't fix them there. With W57, before more §4 work; one step per
  merge. (L)
  12. Computer GUIs (R-GUI-1): `gui-state`/`stats --json` carry the
      sentences shown (clock and first weekday as arguments); typed
      times, lengths and entries go to the CLI as typed (12-hour times
      too), which parses them and says what's wrong. `Words.cs`,
      `Fields.cs`, `Entries.cs`' parsing and GTK's `fmt_*` and parsers
      go. Bugs gone: W57 midnight, 24:00, `Entries.cs` overflow, clock
      and weekday not redrawing; W58 full-width digits, `ParseDuration`
      overflow, 1-day logout/shutdown lengths.
      Done (2026-12-05): `kc9k gui-parse` (fields' problems, values and
      words; entries split), 12-hour times and the fields' length words in
      every command (`TestGUIParse`); the Windows GUI reads its fields with
      it (`Parser.cs`; `Words.ParseDuration`, `Clock.Parse`, `Entries.cs`
      gone; W57 midnight, 24:00 and overflow, W58 full-width digits,
      overflow and 1-day logout/shutdown fixed); GTK too (`gui_parse`;
      `parse_duration` and its own clock and entry parsing gone); a clock
      or first weekday change redraws every page in both (`Redraw`,
      `redraw_everything`). `gui-state --clock --first-day` carries the
      sentences (`cli/guiwords.go`: block pills, lock, breaks, summary,
      bypass prevention and ladder, windows, schedule and mode summaries,
      browser status, setting lock parts); GTK shows them (`block_pills`,
      `lock_words`, `breaks_words`, `block_summary`, `describe_nepsis`,
      `browser_status` gone); the Windows GUI too (`Words.cs`'
      `BlockPills`, `LockState`, `Breaks`, `BlockSummary`, `Nepsis`,
      `LadderPosition`, `BrowserStatus`, `SettingLockParts` gone; its
      fake has a real kc9k word the state, `gui-words`); `stats --json`
      carries the statistics' sums and words (`cli/statswords.go`; GTK's
      `fmt_spent`, `fmt_count`, `nice_step`, `range_words` and
      `Words.Spent`, `Words.Range` gone). Left: the time frame dialog's
      check and day count (`stats_range_problem`,
      `Words.StatsRangeProblem`) are the GUIs' own.
  Later: the boot sync's pattern (W60 (6), `bootsync_windows.go`) for
  `srp-made`, `firefox-registry.json`, the guest account.
  Done when: each step has Go tests (fakes for group membership, user
  rights, `reagentc`/`bcdedit`, per-person policies), `make check`,
  `windows/gui/check.sh` (12), a filtered Windows run and its notes
  updated; win-vm: 1 (sign-out, elevation refused, Safe Mode's built-in
  Administrator), 2 (Settings, `tzutil` refused), 6 on a real boot;
  laptop: 9.

### 0.2 Not yet confirmed in real use

Script-tested, never by a person. Script what can be into `ci/`.

- [ ] `B62` *(By claude)* Owner report 2026-12-14: `*.*` with `*claude*`-style
  exceptions blocked every site after a browser restart (the policy
  dropped those exceptions). Fixed: such a block stays out of the layers,
  extension only (`pageExceptions`, `blocker.PolicyExpressible`). Also:
  one block's exceptions spared other blocks' pages in the policy
  (`policyExceptions`). Confirm on the laptop in LibreWolf and Chrome
  after a restart.
- [ ] `B5` Rendered terms on real sites for days; hotkey on a real keyboard; hotkey under GNOME.
- [ ] `B8` Use counting with a person: focused tab/app count, idle not;
  other browser closed during a website session. Idle comes from the X
  server first (`blocker/idle.go`; cinnamon-screensaver doesn't implement
  `GetSessionIdleTime`); screen locked from logind's `LockedHint`
  (`lockedByLogind`). Unchecked: that cinnamon-screensaver sets
  `LockedHint` (if not, a locked screen counts as there until idle,
  3 min): run `ci/lockedhint_check.sh` as yourself on the Cinnamon desktop
  (written, never run).
- [ ] `B11` Social media settings beyond Shorts (`social.js` selectors written from memory); playlist videos playing; block following places; text break returning.
- [ ] `B12` Chrome on the laptop. Policy install, pinning, no Remove,
  popup (1.27.6 `popupTab`) checked over CDP. Left (owner): a person
  clicks the button and tries to remove the extension.

**Built, never checked by a person or on a real desktop** (no item; check
when the laptop or box allows):

- GTK on a real screen: D1 (block bar stays on top), D2 (Start at once,
  then Add locks…), D4 (ClipEditor bend handles); owner reports
  2026-11-16/17: block delete, cards, place rules widget, drafts, modes,
  schedules and places pages, automation view, presets, mode run, Frozen
  Chicken mode, monk mode switch; E1's presets question at export; the
  draft's Breaks & allowance and Bypass prevention tabs; the tray on a
  real panel.
- Laptop: mode and circadian wallpapers across a real boot, sign-in and
  wake at two places; the "extension isn't running" dialog; any trigger
  to any action; custom actions opening on a real desktop; circadian
  timeline and Play the day on real hardware; notifications choice.
- Whether blocks with both allow windows and place rules exist (they now
  go off like the windows).
- LibreWolf: big-page reading in pieces; dark pages' "Exempt" popup (also
  Chrome); frames judged by their text (R-LIST-4/5); file pages (§3.1).
- `2.5` Layered locks: a person checking Add locks…, Extend timer… and
  the unlock flow.
- Affected users with a second account (box); autostart at sign-in and
  wake; strict use counting; strict exempt folders; `kc9k-bin recover`
  from a recovery boot; allowed apps only (vm: an apps freeze with an
  allowed app and its children).
- Android: map picker and `ExtensionGuard` on a phone.

## 1. `SPEC.md` coverage

Only rows not fully built.

| Item | Status | Notes |
|---|---|---|
| §5 R-LOCK-12 | Partial | `A12` |
| §4.11 One-click installer, every platform | Partial | `2.11` |
| §3.13 Chrome, Edge, Firefox, Bing on every platform | Partial | `2.12` |
| §4.14 Cross-device sync | Partial | `2.10` |
| §4.15 Accountability partner | Partial | `2.13` |
| §4.16 Website | Partial | `2.14` |
| §4.17 License | Partial | `2.18` |

## 2. Next features (after §0)

- **2.1 Circadian rhythm** (§4.10): built; gamma, previews, night light
  hand-over and Play the day checked on the desktop (one screen, X11).
  Unchecked: laptop backlight, external screens by ddcutil, several
  screens, GNOME/MATE, dark mode and wallpapers there. Wayland: no gamma
  ramps. LibreWolf reports `prefers-color-scheme` light (see `2.16`).
- **2.2 Ad trigger** (M): built (scope `ads`, `db.AdIndustries`), checked
  against EasyList and other lists and a crawl of 60 real pages
  (`TestAdIndustriesSeenLive`); `ci/extras_test.py` passes in LibreWolf.
  Left: gambling domains seen live (only list-named ones kept;
  their sites' ads come through general exchanges no industry can name);
  the by-page judging of extension 1.30.0 (`kc9kAdsByPage`) not run in a
  browser test.
- **2.4 SafeSearch** (S): a lock per engine, built; checked live in
  Chrome (each engine alone strict; hosts section written by the daemon's
  next tick, ~30 s). Unchecked (box): the same in LibreWolf.
- **2.6 Factory reset protection** (M): firmware lock
  (`/sys/class/firmware-attributes/`), installer media guard, PAM root
  guard (`login`, `su`, `su-l`, tested on generated files only), guided
  setup: built. Unchecked (vm): `ci/strict_pam_vm_test.sh host kc9k-vm`
  (written, never run: during a strict lock `su -` and a root console
  login refused, the user's own `su` works, all back after the lock or
  with `kc9k.nofreeze`). Unchecked (owner): the firmware lock on a real
  Dell, Lenovo or HP (vendors' names and password clearing untried).
- **2.7 Hardening** (M): text lock's challenge window (no terminal: the
  command opens its own window, stdin never read) checked on Xvfb
  (`TestChallengeWindowOnX`). Unchecked: on the owner's real desktop (opens
  from the GUI under sudo, keeps focus, real keyboard).
- **2.8** Everything Not built/Partial in §1.
- **2.9 Tamper settings live** (S): Chrome-family parts checked. Unchecked
  (box): `inactive-tabs` and `embedded` in LibreWolf. Unchecked (vm):
  `ci/tamper_vm_test.sh host kc9k-vm` (written, never run; needs Go in the
  VM): LightDM guest session gone with `guest` on; during a lock with
  `installer` on, `dpkg -i` of the same or an older `.deb` and
  `install.sh` refused, a newer `.deb` installs. A `.deb` built before the
  prerm `failed-upgrade` fix still gets in.
- **2.10 Cross-device sync** (L; §4.14; backend Supabase, SPEC §6
  2026-11-23): Partial: account, Upload all and Download all built
  against a fake (`notes/sync.md`), the GTK page too; Windows GUI,
  Android, the real project not yet. KC9K
  account and cloud (principle 6's one exception); Upload all / Download all on Linux, Windows, Android; one to
  one except §4.14's device-specific items. Download all replaces even
  while locked (an exception to R-WEAK-1: the weakening audit must name
  it). Project backup (`cli/projectbackup.go`) is nearest, but only adds.
  To do, owner:
  - [ ] Supabase account; one project (EU region), free plan to start.
  - [ ] Auth → Email on; own SMTP for real users (built-in sender allows
    only a few emails an hour).
  - [ ] Give the agent the project URL and the anon key (public, safe
    behind row-level security); never the service role key.
  - [ ] Decide the plan: free projects pause after a week without use
    (Pro ~25 USD/month doesn't); principle 6 means users never pay.
  To do, agent:
  - [x] Schema as SQL in the repo (`cloud/supabase/schema.sql`): private Storage
    bucket `setups`, one object `<user id>/setup.json.gz` per account; a
    `setups` row (upload time, device name, format version, size);
    row-level security: an account reads and writes only its own.
  - [x] Setup file: versioned JSON from the backup's code (`buildProject`,
    `syncSetup`), everything §4.14 copies (lock state included),
    device-specific items left out.
  - [x] `internal/cloud/`: Supabase Auth and Storage over plain HTTPS
    (`net/http`, no SDK); tokens root-only in the DB; fake server in tests.
  - [x] CLI: `kc9k account signup|login|logout|status`, `kc9k sync upload`
    (built, `sync_test.go`).
  - [x] CLI: `kc9k sync download [--dry-run] [--yes]` (shows upload time
    and device, asks first, locks confirmed per R-LOCK-12, device items
    kept). Differs: the clear is one transaction, the import after it is
    not (checked whole first).
  - [x] Weakening audit entry for `sync download`; `refused()` untouched.
  - [x] Tamper protection settings and the grace in the project file
    (backup and sync; a project import only turns them on).
  - [x] GTK: Account page (sign up, log in, log out, status, Upload all,
    Download all with its dry run and one confirmation;
    `ci/gui_account_smoke.py` against the fake).
  - [ ] Windows GUI: the same page (session B). Android with N-items.
  - [ ] Check against the real project: Linux → Windows → Linux round trip.
  - [x] Note `notes/sync.md`.
- **2.11 One-click installer** (M per platform; §4.11; methods SPEC §6
  2026-11-23): Partial (Linux built, Windows MSI waiting for W7 and
  `2.17`, Android open). Linux: the `.deb` (double-click opens Mint's
  package installer, one click Install). Windows: the signed MSI (W7).
  Both on GitHub Releases, later the website (`2.14`). Android: open (SPEC
  §7).
  Linux built (`notes/install.md`): the `.deb` does all `install.sh` does,
  LibreWolf by the daemon after install (retried every 30 min);
  `linux-release.yml` (tag → `.deb` + `.sha256` on the release, checked
  first); CI job `deb` runs `ci/deb_install_check.sh` on every push
  (green since run 684: daemon installs LibreWolf ~1 min after install);
  `linux-release.yml` run by hand green (`0.0.1-beta.1`). Unchecked: its
  publish step (first tag, owner).
  To do, agent (Linux):
  - [ ] Installed by double-click on a clean Mint VM: daemon running, GUI
    in the menu, LibreWolf and Chrome get the extension (vm):
    `MANUAL=1 ci/deb_vm_test.sh host` (written, never run; needs a clean
    Mint VM `kc9k-mint` with a snapshot `clean`, see `notes/testing.md`).
  To do, agent (Windows):
  - [ ] MSI sets up the extension in Chrome and Edge (needs `2.17`'s ID).
  To do, owner:
  - [ ] Windows signing certificate (Azure Artifact Signing, or an OV
    certificate); unsigned, SmartScreen warns "unknown publisher".
  - [ ] First release tag; install both by a person (W7, C1).
  - [ ] Android: answer SPEC §7 "Android one-click installer".
- **2.12 Chrome, Edge, Firefox, Bing everywhere** (L; §3.13): Partial.
  Built: Chrome, Chromium on Linux. Windows (`notes/windows-layers.md`):
  Chrome and Edge waiting only for the store ID (2.17); Firefox (Program
  Files and the Microsoft Store's) recognised, given policies and guarded,
  waiting only for a Mozilla-signed `.xpi` (`webext/signed/`, SPEC §7
  "Signing the extension for Firefox", owner); Bing is Edge there (§5);
  gui-state `waiting` says which. Linux (`notes/browsers.md`): Edge and
  Firefox found, given policies and guarded as unsupported, waiting the
  same way (Edge for the listing, Firefox for Mozilla's signature); GTK
  says which. Not built: every browser on Android (IronFox only), the Bing
  app on Android. Unchecked (box): a real Firefox and Edge on Mint
  closed by the guard while they wait.
  Unchecked (win-vm, `ci/windows_vm_test.ps1`): Firefox and the Store's
  Firefox obeying, the guard closing a waiting Firefox.
- **2.17 Chrome Web Store listing** (S agent, owner's review wait;
  §3.13, SPEC §6 2026-11-21): Partial. Built (`notes/browsers.md`
  Chrome): `make chrome-store-zip`, listing texts and privacy policy
  (`internal/webext/store/`), small tile and four screenshots. Chrome and
  Edge on Windows force-install only store extensions
  (`blocker.ChromeStoreExtensionID` empty: they get none, W2). Linux keeps
  its own signed `.crx` from the daemon.
  To do, agent:
  - [ ] With the ID: set `ChromeStoreExtensionID` (Windows) and Linux's
    `chromeStoreReady` with an Edge `kc9k-setup.json`
    (`/etc/opt/edge/policies/managed/`, store ID and update URL, as
    `chromeSetupFor` on Windows); release step uploading
    each new extension version (Chrome Web Store API; owner's OAuth client
    as GitHub secrets).
  To do, owner:
  - [ ] Chrome Web Store developer account (Google account with 2-step
    verification; one-time 5 USD).
  - [ ] Upload `make chrome-store-zip`'s `.zip`, visibility **Unlisted**,
    fill the listing and privacy practices from
    `internal/webext/store/listing.md`, pictures from that folder, a
    privacy policy URL (`privacy-policy.md` published), submit (review
    days to weeks; access to all sites makes it slower).
  - [ ] Give the agent the extension ID.
  - [ ] Optional later: Edge Add-ons listing (free; Edge takes Chrome
    Web Store extensions by policy anyway).
  Done when: on the laptop Chrome and Edge get the extension by policy,
  pinned, the guard sees their check-ins (W2).
- **2.13 Accountability partner** (L; §4.15): Partial: CLI, cloud and
  GTK built against the fake (`notes/sync.md` Accountability partner):
  invite/accept/leave/remove, reports daily/weekly/off, alerts (bypass
  prevention, block switched off, unlocked, deleted, tamper events,
  uninstall, the daemon stopped by hand on Linux), heartbeat, password locks and the settings password held by
  partners (`--partner-holds`), unlock requests approved or denied;
  removing a partner and fewer reports weakening (audit, `refused()`).
  To do, owner:
  - [ ] Email: pick a provider (e.g. Resend, Postmark), add its key as a
    Supabase secret, deploy an Edge Function sending each new
    `partners`, `partner_messages` and `unlock_requests` row to the
    partner(s) (`cloud.Mailer` is the interface; the fake records), and
    database webhooks on those inserts; a scheduled function alerting
    partners of a device not heard from for a day (`heartbeats`).
  - [ ] Run the new part of `cloud/supabase/schema.sql`.
  To do, agent:
  - [ ] Windows GUI partner section (session B), Android (N-items).
  - [ ] "My partner holds it" in the GTK setting lock, mode lock and
    hotkey dialogs (the CLI has `--partner-holds` on `start`, `mode lock`,
    `hotkey add`, `password set`, `browser`, `tamper`; GTK in a block's
    Add locks… and the settings password).
  - [x] `schema.sql` checked in a real Postgres (`ci/supabase_schema_test.sh`,
    in `test.yml`): found and fixed an accept that rewrote `owner_id`,
    making anyone a partner of anyone (2026-11-24).
- **2.14 Website** (M; §4.16): Partial. Built (`notes/website.md`):
  `website/` static pages (what KC9K does, protection levels, beta and
  license offer, downloads, FAQ, privacy policy).
  To do, owner:
  - [ ] A host and domain; give the agent the contact address (stands in
    as `beta@example.com`).
  - [ ] Upload `website/` with `downloads/` holding setup.exe and the
    `.deb` (and their `.sha256`) from the first release.
  To do, agent: KC9K account sign-in once sync is on Windows (`2.10`);
  the paid extras' table (§7).
- **2.15 Search results from blacklisted addresses** (M; R-PAGE-2): Built
  (`notes/extension.md` Search results, extension 1.37.0);
  `ci/search_results_test.js` (Chromium) and
  `ci/search_results_librewolf_test.py` (LibreWolf 160) pass on fixtures
  of 11 results pages. Left (box): each engine's real results page with a
  blacklisted site (markup drifts; DuckDuckGo Lite not covered).
  In `test.yml` (Chromium and LibreWolf, `notes/testing.md`).
- **2.18 License** (S agent; §4.17, SPEC §6 2026-12-11): Partial. Built
  (`notes/license.md`): signed keys checked offline, `kc9k license
  [activate]`, the owner's `cmd/kc9k-license`, the Windows GUI's About
  row. Nothing is paid yet, so nothing checks the license.
  To do, owner:
  - [ ] `go run ./cmd/kc9k-license keygen ~/kc9k-license.key` on your own
    computer (keep the file secret and backed up); give the agent the
    public key it prints (it goes in `internal/license/publickey.go`).
  - [ ] `go run ./cmd/kc9k-license issue ~/kc9k-license.key --from 1
    --count 50`: one line per tester; note who got which serial.
  - [ ] Answer SPEC §7 "Paid extras" (which functions, price, payment).
  To do, agent (after §7):
  - [ ] Each paid extra refuses switching on without a key, never
    switches off (tests per extra; the website's table).
- **2.16 Dark pages turn on the browser's dark mode** (S; §4.10): Built
  (`notes/circadian.md`); `ci/dark_browser_test.py` passes in LibreWolf
  160 headless (cloud: own dark design shown, light page turned over,
  light again with dark mode off; LibreWolf's window follows a dark
  desktop). Left (box): on Mint with KC9K's dark mode, LibreWolf's window
  and Chrome turn dark, and a real site with a dark design shows it in
  both (Chrome follows the desktop, not checked anywhere yet).

## 3. Testers and Android

When §0–§2 are done: the owner's brothers test KC9K while the Android app
is built.

- [ ] `C1` Build for the brothers' computers with `TAGS=devmaster` (the
  master password stays with the owner).
  Escape hatch built (owner 2026-11-29): `kc9k escape-hatch` and the GUI's
  "Escape hatch" button in `TAGS=devmaster` builds, Windows included;
  `windows-release.yml` makes the testers' `-devmaster.msi` artifact.
- [ ] `C2` Remove `ci/vm.sh`; on the laptop remove `/etc/sudoers.d/99-claude-test`.
- [ ] `C3` **Android app like the computer's GUI** (R-GUI-3): every tap
  scrolled the page back to the top; fixed 2026-11-24 (one kept
  `ScrollView`, position restored, no focus jump), no automated UI test yet
  (needs an emulator in CI). Also fixed: the phone counted as at home
  without a GPS fix (15 minutes without one = home; `Area.kt`, `AreaTest`). Beyond that the app
  works as the computer's (same pages and behaviour). Done when: tapping
  on a long page keeps its scroll position (test), and pages match the
  GTK GUI's except where Android differs (`C4`).
- [ ] `C4` **Android places by map and GPS** (SPEC §3 Place): making a
  place opens the map (an area, found by GPS) instead of reading Wi-Fi.

### 3.1 The Android app (SPEC §8)

Started 2026-11-24 (owner). Each phase tested on
GrapheneOS, stock Android (Pixel), One UI (Samsung) (R-ANDROID-1); phone
tests need the owner.

- [ ] `N0` SPEC §8 agreed by the owner; §7's three Android questions
  answered (recovery, trusted Google account, Firefox signing). (S)
- [ ] `N1` Foundation: Kotlin core (model, command layer deciding all
  weakening, `Enforce`), SQLite in device-protected storage, cases shared
  with the Go tests (weakening audit, unlock order, schedules); Nokia
  mode and IronFox settings moved into blocks; Compose design layer and
  navigation (bottom bar / rail). Code words to the glossary
  (`whitelist`, `loosen`, `Option`). (L) Built 2026-11-24 (0.3): `Model`,
  `Enforce`, `Commands` (weakening refused and logged), blocks with
  sites/apps/app exceptions/Wi-Fi, automation (windows, schedules, places,
  both/either, pause), block locks (timer, challenge, password, restart,
  schedule lock), places as areas, Nokia mode and the website block
  migrated into blocks, bottom bar GUI with plain Views (`Ui.kt`). Left:
  storage is a JSON file, not SQLite; test cases not yet shared with Go
  (Kotlin-only `ModelTest`); Compose; rail on wide screens; browser
  settings still outside blocks; an emulator UI test in CI (C3).
  Preferences (theme with darkness slider, clock, first weekday) built
  2026-11-24.
- [ ] `N2` Blocks, lists, phrase sets, social media settings, exceptions
  through the extension (IronFox, Firefox); VPN layer; apps (All apps,
  app exceptions, roles, certificates), app suspension and block page;
  unsupported browsers suspended. (L) Built 2026-11-24: phrase sets
  (desktop grammar, shared cases with Go, scope, threshold, test mode,
  weakening refused) and social media settings per block, served to the
  extension (`ci/android_rules_test.js`); unsupported browsers paused while
  the extension is needed (tamper protection, off by default as on the
  desktop). Left: test mode for site lists, phrase set export/import,
  Firefox, certificates, block page for apps; the VPN layer is held back by
  the owner.
- [ ] `N3` Locks: every kind, layered, re-lock, extend, confirmation
  (R-LOCK-12), setting locks, settings/access/block passwords, text lock
  refusing multi-character input, trusted time. (M) Built 2026-11-24: text
  lock refuses any input of several characters at once; trusted time
  (automatic date/time/zone while anything is locked); settings password
  (every weakening; optionally setting locks), access passwords per area,
  block passwords. Left: layered locks and the other lock kinds (held back
  by the owner), re-lock, a forgotten password's recovery (SPEC §7).
- [ ] `N4` Automation: schedules, places (Wi-Fi and areas), modes, monk
  mode (VPN drops all, Wi-Fi off), Frozen Chicken (lock screen, allowed
  apps only); week view and list editor. (L) Built 2026-11-24: modes of
  blocks (one automation, put in/take out, switch, lock all, R-MODE-1–3;
  Kotlin tests); Wi-Fi places (networks in range, number needed, changes
  judged per locked block; `WifiPlaceTest`). Left: monk mode, Frozen Chicken, week view,
  drag into a mode, mode wallpapers; the mode pages not yet seen on a phone.
- [ ] `N5` Breaks, Pomodoro, allowance, reward, session limit, pause,
  autostart, use, statistics, notifications. (M) Built 2026-11-24:
  notifications (window start/end, timer lock end, apps paused; advance
  minutes); autostart (once, time of day, unlock, next window). Breaks,
  Pomodoro, allowance, statistics held back by the owner; use left.
- [ ] `N6` Actions and consequences, bypass prevention, custom actions,
  presets (with the shipped list presets, SPEC §4.4,
  `db.ShippedListPresets`), link and word recording, projects (phone to
  phone). (M)
- [ ] `N7` Tamper protection, strict mode, guided setup, circadian rhythm
  and wallpapers, optional accessibility layer (screen text entries,
  R-ANDROID-4). (M) Built 2026-11-24: strict mode (parts, only while
  something else is locked, own lock) and tamper protection (close IronFox,
  other users/profiles/clones, installer, app controls, clock; own lock;
  stays on while anything is locked) in the model, replacing the always-on
  protections; uninstall refused while anything is locked. Left: private
  tabs/unsupported browsers/inactive tabs/embedded content on the phone,
  circadian rhythm; guided setup and the accessibility layer held back by
  the owner; none of it seen on a phone yet.
- [ ] `N8` Wide screens (rail), TalkBack and keyboard, the three phones
  end to end. (M)

## 4. Windows

For an administrator account. Carries over: `cli`, `db`, `enforce`,
`schedule`, `quota`, `freeze`, `circadian`'s logic, the extension, the
rules server. Not: `internal/blocker/` (Linux parts), `internal/daemon/`,
`internal/lock/`'s Python window, the GTK GUI, `install.sh`, `packaging/`.
Rules unchanged: `enforce` decides, the CLI decides weakening, the GUI
decides nothing. Everything works on Windows Home (no Pro-only features;
policies written to the registry). Shape: `kc9k.exe` is the service
(LocalSystem) and the CLI, which forwards over a named pipe; the service
starts a session agent (`kc9k-agent.exe`) per session for titles, polite
close, hotkeys, notifications, idle, gamma, wallpapers and the text lock
window (notes/windows.md).

Two sessions: **Core** (all Go, `.github/workflows/windows.yml`, their
notes) and **GUI** (`windows/`, `windows-gui.yml`, `notes/gui-windows.md`,
`notes/install-windows.md`; GUI-only additive CLI JSON/commands in
`internal/cli/` with tests). The GUI only runs `kc9k.exe` and reads its
JSON; never the pipe, DB or registry. Shared files: each edits only its
own items. Land each step on `main`: rebase onto `origin/main`, run the
gate (Linux tests unchanged, Windows build), push; in a conflict keep both
sides. Neither touches the Linux GUI, extension or Android unless its item
needs it and the Linux tests prove nothing changed.

- [ ] `W2` Web layers (L). Built: hosts, WFP, registry Chromium policies,
  Firefox-family `policies.json`, extension guard, browser recognition;
  WFP and policies checked in CI. Unchecked (win-vm, all in
  `ci/windows_vm_test.ps1`): real browsers obeying (Edge, LibreWolf,
  Firefox, the Store's Firefox), the guard closing a browser (W11's
  remote-control switches; a Firefox waiting for its extension), monk
  mode's cut and the network coming back. Needs owner: the Chrome Web Store listing's
  ID (`blocker.ChromeStoreExtensionID`); until then Chrome and Edge get no
  extension and are not supported browsers.
- [ ] `W3` Apps and desktop (L). Built; on `windows-latest`
  (`ci/windows_desktop_test.ps1`): apps and titles closed through the
  agent; the challenge window from `kc9k unlock` without a console (a
  `SendInput` key refused by Raw Input, posted keys unlocking, a killed
  unlock closing it); a hotkey press starting its block. Unchecked
  (win-vm, a person; `ci/windows_vm_test.ps1`): notifications seen, the
  challenge window typed on a real keyboard and the on-screen keyboard
  refused, a key remapper's keys for another window not ending it (W58),
  a Store app's title closed and its use counted under its own name
  (W59's CoreWindow), the lock freeze (locking the runner's desktop would stop the
  job). A17's lost key (run 215): one race fixed (2026-11-23: a closed
  window's deferred clear could wipe the next window's state and handle);
  the check now prints each posted key's result. Cause not proven.
- [ ] `W4` GUI (L). C# WinUI 3, .NET LTS, unpackaged, self-contained, in
  `windows/gui/`; every GTK page ported and every GTK smoke test has a UI
  Automation counterpart (fake kc9k and real `kc9k.exe`). Checked on
  `windows-latest` (2026-11-23): drag and drop (block onto mode, a window
  drawn on the week, wallpaper bar, list grip), Windows' own open dialog,
  the tray menu (its message posted, not the icon clicked), Open at
  sign-in's shortcut, the challenge window opened by Unlock…, high
  contrast, the display at 150 % and 175 % (the runner's most; 200 % only
  as text size). Unchecked (win-vm, laptop): the display at 200 %, the
  tray icon clicked, the jump list from the taskbar, Narrator, a second
  screen, clip curves dragged.
- [ ] `W5` Tamper protection against an administrator (L). Built, checked
  on `windows-latest` (service can't be stopped/changed/deleted,
  watchdog task back, strict mode's no administrators: an admin
  account's new sign-in has none and still runs kc9k, uninstall refused
  while locked). Unchecked (win-vm, `ci/windows_vm_test.ps1 -Reboots`): Safe
  Mode boot, no-escape and the recovery environment on a real boot,
  strict mode's sign-out and refused elevation (`-AfterStrict`), Reset
  this PC failing during a lock; W39's
  per-level claims rest on this. Block time and date changes (W60 (2)):
  checked on `windows-latest` (rights taken from Users and
  Administrators, the time service keeping its own, `tzutil` and
  `Set-Date` refused, Settings' page hidden, all back after); Settings
  and the control panel by a person on win-vm (`-AfterStrict`).
  Firmware lock: `W19`.
- [ ] `W6` Circadian rhythm and wallpapers (M). Built; on
  `windows-latest`: dark mode, a wallpaper of the person's own reaching
  HKCU (copied to Program Files), the plain ramp back after circadian
  off. The runner's display driver refuses every gamma ramp (now said as
  such, not "operation completed successfully"), so gamma stays win-vm
  (`ci/windows_vm_test.ps1`: warm preview seen); panel brightness
  (`\\.\LCD`, W60 (9)), external screens, Night light and its note
  (laptop).
- [ ] `W7` Installer and release (M). MSI (WiX 6) with service, agent,
  GUI; refuses removal, repair and downgrade while locked; upgrade over a
  lock, full-UI removal, release workflow (`windows-release.yml`) and
  throwaway-certificate signing checked in CI. Left (owner): the
  code signing, either way `sign.ps1` takes (a PFX in `SIGNING_PFX_BASE64`/
  `SIGNING_PFX_PASSWORD`, or an Azure Artifact Signing account in the
  `AZURE_SIGNING_*` and `AZURE_TENANT_ID`/`_CLIENT_ID`/`_CLIENT_SECRET`
  secrets; the Azure way built but never run with an account), and the
  first tag (`v0.1.0`). Unchecked (win-vm): install and removal from
  Apps & features by a person.
- [ ] `W61` **Windows beta before Christmas 2026** (M; SPEC §6
  2026-12-11). One step per merge.
  - [x] License keys (`2.18`, `notes/license.md`).
  - [x] `KillerChicken9000-Setup.exe` around the MSI (§4.11; CI installs
    and removes it, plain and signed; its window by a person: win-vm).
  - [x] Website for the owner's host (`2.14`, `notes/website.md`).
  To do, owner: signing certificate (W7); the license key pair and 50
  keys (`2.18`); the Chrome Web Store listing (`2.17`: until then Chrome
  and Edge get no extension on Windows); the host for the website; the
  first tag (`v0.1.0-beta.1`); read the installer's license terms
  (`windows/installer/License.rtf`, a plain draft, not legal advice); the
  repository's name and visibility (GitHub settings: it is public, under
  its first name). The test VM's tree moved to `~/kc9k`.
  Left unchecked for the beta (W2–W6, W60): real browsers, a real
  keyboard, Safe Mode and reboots, the laptop.

### 4.1 Windows GUI: parity and release (W30–W49)

Every `kc9k` command and `gui-state` field the GTK GUI uses, the Windows
GUI uses too; gaps are Windows-only behaviour and tests.

Laptop findings on finished items (2026-11-22, at 200 % scaling):

- Fixed in the tests (2026-11-22), to recheck at 200 % on the laptop:
  `HighContrast` reads and restores the owner's flags; scroll bar parts are
  skipped by `EveryControlHasANameAndTakesFocus`; the test process is
  per-monitor DPI aware (`GuiApp.Shot`, `WindowStateIsKept`).

### 4.2 Windows Core: parity audit (W10–W27)

Not holes, so no item: a system proxy or VPN, Windows' DNS over HTTPS,
WebView2 apps (SPEC §6 2026-11-22). Unchecked parts of finished items:
W11 a real browser closed for remote-control switches (W2's win-vm run);
W26 the Store's Firefox obeying the registry policies (win-vm).

- [ ] `W10` Places on Windows (M; §3.6, §4.5, R-MODE-5). Built (Native
  Wifi: `wifi_windows.go`, `winapi/wlan*.go`; Wi-Fi kept on as for monk
  mode); CI has no Wi-Fi ("nothing seen" path). Unchecked (laptop): real
  networks, the radio switched back on after "Wi-Fi off" and airplane
  mode; whether Windows 11 24H2 asks location permission of a service's
  scans.
- [ ] `W13` A recovery path on Windows (S; Principle 4, R-ESCAPE-1).
  Built: Safe Mode is the recovery boot (freeze and strict lockdown
  skipped, `kc9k recover` works, unless no-escape); with the recovery
  environment off and no no-escape, F8 (`bootmenupolicy Legacy`) keeps Safe
  Mode reachable. Unchecked (win-vm, `-Reboots`): a real Safe Mode boot,
  F8 while factory reset protection acts.
- [ ] `W19` Firmware lock on Windows (M; §3.8, §4.10). Built through
  vendors' WMI (Dell `root\dcim\sysman\biosattributes`, Lenovo `root\wmi`,
  HP `root\HP\InstrumentedBIOS`; settings first, password last over
  stdin, never stored; none found: "set it by hand"). Unchecked (laptop,
  owner): which vendor, and a trusted person to type and keep the
  password.
- [ ] `W24` Strict mode: VMs, WSL, Windows Sandbox, containers (S; §3.8).
  Built (`closeVirtualMachines`; in CI: a VM program, Docker's engine, a
  real WSL 1 Ubuntu closed and closed again when restarted). Unchecked
  (win-vm, `ci/windows_vm_test.ps1`): Windows Sandbox, a Hyper-V VM, WSL 2.
- [ ] `W25` Strict mode's noexec on Windows (M; §3.8). Built: Software
  Restriction Policies in the registry (profile folders but not AppData,
  temp folders, removable drives; exempt folders unrestricted); processes
  keep the policy they read, so `CloseNoexecPrograms` closes what older
  shells start. Unchecked (laptop): Windows 11 Home, Explorer started
  before strict mode.

Never on a computer in use; the laptop runs only what is marked laptop.
win-vm (Windows 11, snapshot, admin): `pwsh ci/windows_vm_test.ps1
kc9k.exe`, then `-Reboots` from a fresh snapshot.

### 4.3 Owner report 2026-11-22: Windows GUI on the laptop

The owner ran the Windows GUI on the laptop and removed it ("it was
horrible"): looks better than GTK, but the GTK layout is better.
Stability first, then layout, then import. Order: top to bottom.

Still open from the report (built and in CI; what was built is in
`notes/windows*.md` and `notes/gui-windows.md`):

- `W50` **The whole computer froze** (principle 1): fixed (the extension
  guard closed System32 programs). Idle (6 min, no PowerShell started by
  the service or its commands, no policy refresh) is a failing check in
  `windows.yml`, the trace proven to see PowerShell starts. Left: the
  laptop confirms with `ci/windows_soak_test.ps1` (idle: 0 PowerShell).
- `W54` **Page layout as in the GTK GUI** (§4.1–4.13, R-GUI-3): built.
  Left: the owner's look on the laptop.
- Stability (2026-11-23, `StabilityTests`): a slow, hung or missing
  kc9k.exe never stops the window; dialogs one at a time; refusals shown;
  Enter in every dialog. Left: the owner's use on the laptop.
- `A14` **Automation clip curves bend one way only** (§4.10): one mirrored
  curve in Go, C#, GTK. Left: the owner's look on the laptop.

## 5. Proposed, not agreed

- FOR THE NEXT RELEASE (owner 2026-12-18; SPEC not changed yet, so not
  built in `L1`): **Author's suggestions.** At first start the owner's
  preconfigured settings offered, applied with one click (only the user
  switches blocks on; locks confirmed, R-LOCK-12). Overturns SPEC §6
  2026-11-14 ("No first-run wizard. No categories"); SPEC changes first.
  Contents: one adult-content block, kept small (phrases and text reading
  do the work, not giant lists; not meant to be perfect): a blacklist of
  performer names (URL, title, text; no images, stop downloads, mute), a
  phrase set of acts built from term sets so common words (`her`, `on`,
  `by`) count only inside phrases (text; same actions), a blacklist of
  overt words (URL, title; close the tab), exceptions (recovery help
  sites, study), bypass prevention and browser settings set. Guarded
  lists: a password per list (today's block password, §3.11, hides the
  whole block, so the user couldn't edit the rest); the user may change
  the block's other parts. Database and extension rules stay plain text
  (owner: reading them there is the reader's own doing); the lists are
  kept out of the public repository. False positives accepted (owner):
  most only take images away; users add exceptions or record. Open: how
  updated lists reach users (adding entries is strengthening, removing
  one from a locked block is refused).

- PROPOSED (By claude) 2026-12-05 (`W60`): one GUI for Linux and Windows,
  in HTML/JS shown in each system's web view (WebView2, WebKitGTK),
  running `kc9k` commands as both GUIs do now, in place of the GTK and
  WinUI GUIs: one codebase and test suite (headless on Linux, not ~35 min
  Windows UI runs); costs a rewrite. Owner to decide; nothing built.

- FOR THE OWNER (By claude) 2026-11-24: on 2026-11-23 two cloud sessions
  ran the same Linux item list (A17, A18, 2.10–2.15) at once; main has
  one session's version of each, and the other session's duplicates were
  not merged. Give each session its own items, so work isn't done twice.
- DECIDED (By claude) 2026-11-23 (`2.13`): a partner holds a password by
  KC9K making it up (`--partner-holds`) and sending it only to the active
  partners through the cloud (row-level security: the user's own account
  can't read it back); approving an unlock request hands it over for one
  use (`partner unlock`: a block's password lock unlocked, or the settings
  password removed). Removing an active partner and fewer reports are
  weakening (settings password, refused while anything is locked; the
  partner is told first); an invitation not accepted yet goes freely; a
  partner may always leave. Reports default weekly. Owner may overturn.
- DECIDED (By claude) 2026-11-23 (`2.12`): on Linux Edge waits for the
  Chrome Web Store listing as on Windows, though Linux Chrome takes KC9K's
  own `.crx`: whether Edge on Linux force-installs an extension from
  outside its stores is unchecked, and one way for Edge everywhere is
  simpler. KC9K installs neither Edge nor Firefox (`browsers install`
  offers LibreWolf, Chrome, Chromium). Owner may overturn.
- DECIDED (By claude) 2026-11-23 (`2.10`): every tamper protection
  setting and the extension's grace are in the project file. A project
  import (a backup too) only turns protection on and the grace only
  shorter, saying what it leaves (turning off is weakening, `kc9k tamper
  X off`); Download all writes them as the file has them (§4.14 one to
  one). Owner may overturn.
- DECIDED (By claude) 2026-11-23 (`A18`): list entries get `kc9k list
  change B L OLD NEW`, and a draft's save pairs an edited entry like a
  phrase. "Clearly matches more" (R-WEAK-5) is read narrowly: plain sites
  and addresses only (no `*` patterns, rendered terms or playlists); the
  same site or a parent domain with no path (a parent domain only in lists
  that read only the address or ad networks), or a path cut at `/`, `?`,
  `#` or `&`. For an exception list the direction flips (matching less is
  free). Anything else is gated as a removal. Owner may overturn.
- DECIDED (By claude) 2026-11-23 (`2.12`): the Windows GUI shows every
  browser `gui-state.browsers` lists, with its extension's state and
  Install when not on the computer; "found, no extension yet" says what
  it waits for (`waiting`). Bing on Windows is Edge (decision
  below); Firefox's `waiting` reason is shown as Core sends it. Owner may overturn.
- DECIDED (By claude) 2026-11-23 (`W4`): what `windows-latest` can't show
  (200 % display, a person clicking the tray icon) stays on the laptop
  list; CI proves 150/175 % and 200 % text size instead. Owner may overturn.
- DECIDED (By claude) 2026-11-23 (`2.10`, owner away, asked the agent to
  decide): Download all refuses while a lock runs on this device that
  didn't come by an earlier Download all from the same account (unchanged
  since), naming it. SPEC §4.14 says Download all is "not refused by a
  lock"; taken literally, an empty setup uploaded from a second account
  would lift every lock here. §4.14's own example (unlocked on the
  uploading device, then downloaded) still works. Owner: keep, or loosen.
- DECIDED (By claude) 2026-11-23 (`2.12`): on Windows the Microsoft Bing
  app is Edge: Microsoft ships no separate Bing browser for Windows (Bing's
  app there is a web app in `msedge.exe`), so Edge's policies, extension
  and guard cover it; no own entry. Owner may overturn.
- DECIDED (By claude) 2026-11-23 (`2.12`): release Firefox (Windows; later
  Linux) is a supported browser once a Mozilla-signed `.xpi` of the
  current version is committed in `internal/webext/signed/` (checked to be
  Mozilla's signature over exactly the extension's files); every
  Firefox-family browser then gets that file. Until then Firefox is found,
  gets the policies and is guarded as unsupported (gui-state `waiting`:
  `mozilla-signature`). Signing itself stays SPEC §7 (owner's Mozilla
  account). Firefox installed per user in AppData gets the policies but
  is no supported browser (its folder is the user's to change); Program
  Files and the Microsoft Store's are. Owner may overturn.

- DECIDED (By claude) 2026-11-23 (`2.15`): supported engines = Google,
  Bing, DuckDuckGo (and its HTML version), Brave Search, Yahoo, Startpage,
  Ecosia, Yandex, Mojeek, SearXNG: those KC9K already knows (SafeSearch,
  engines it can't keep strict); not DuckDuckGo Lite (a result spans
  several table rows). Owner may overturn.
- DECIDED (By claude) 2026-11-23 (`2.15`): a result "leads to a
  blacklisted address" when its link, followed through the engine's
  redirect, an ad's click address or a web archive, goes where a visit is
  taken away by address alone (a page or device action, after the block's
  exceptions); ads count. Looks-only lists (greyscale, no images…) and
  lists whose block has title/text exceptions leave results alone (a visit
  isn't taken away, or can't be known from the address). The result is
  hidden, not deleted (the engine's scripts keep working): the largest
  part around the link holding no kept result and no search box. Owner may
  overturn.
- DECIDED (By claude) 2026-11-23 (`2.11`): the daemon makes sure of
  LibreWolf once per install, not once ever: `install.sh` and the `.deb`
  clear the marker at every install, as `install.sh` already tried
  LibreWolf at every run; a LibreWolf the user removes stays removed until
  the next install (principle 7: no reinstalling behind the user's back).
  `KC9K_NO_LIBREWOLF=1` skips it for both. Owner may overturn.
- DECIDED (By claude) 2026-11-23 (`2.11`): Linux release file
  `KillerChicken9000-<version>-amd64.deb` (as the MSI's name); a
  pre-release `v1.2.3-beta.1` gets Debian version `1.2.3~beta.1` (sorts
  before `1.2.3`; `kc9k version` says that); the Linux release job waits
  for the Windows one on the same tag and adds its files to that release
  (`windows-release.yml` fails on an existing release and is session B's).
  Owner may overturn.
- DECIDED (By claude) 2026-11-23 (`2.16`): with dark pages on, KC9K
  writes defaults into librewolf.cfg turning resistFingerprinting off and
  fingerprinting protection on for every target but
  `CSSPrefersColorScheme` (LibreWolf FAQ's alternative). Why: RFP tells
  every site light and nothing overrides it (Mozilla bug 1535189,
  WONTFIX); a value set by hand still wins; read at LibreWolf's next
  start, KC9K never closes it for this. Owner may overturn (e.g. keep RFP
  and only turn light pages over).
- DECIDED (By claude) 2026-11-23 (`2.16`): "the browser's own dark mode"
  = Firefox/LibreWolf's website appearance set to dark by the extension
  while KC9K's dark mode is on (released otherwise); the browser's window
  follows the desktop's dark mode, which KC9K switches, and a theme picked
  by hand stays (never overrides the user). Chrome, Chromium and Edge
  have no policy or extension setting for it: they follow the desktop
  (their default "Device"). One setting per browser: an exempt site isn't
  turned over but may show its own dark design. Owner may overturn.
- PROPOSED 2026-11-23 (`2.10`): the setup file holds password hashes and
  lock state. Encrypt it on the device with a passphrase only the user
  knows (Supabase sees only ciphertext)? Lost passphrase = upload lost.
  Proposed: no (the account password already guards it; hashes are
  salted); owner to decide before `2.10` is built.
- PROPOSED 2026-11-22 (`notes/browsers.md`): KC9K closed the owner's
  LibreWolf twice while in use (once with Save As open) when a browser
  setting changed with a website block on: restarted so the new policy
  holds, but unsaved work is lost. Options: (a) warn first ("LibreWolf
  closes in 60 s to apply a setting"); (b) wait until idle a minute;
  (c) close at once. Proposed: (a) ((b) can be waited out forever;
  strengthening must take effect). Owner to decide; nothing built.
- PROPOSED 2026-11-20 (A1 check): a site entry misses an address with a
  port (`127.0.0.1` doesn't match `http://127.0.0.1:47999/`;
  `kc9kIndexTest` compares host with port). SPEC is silent. Proposed: an
  entry without a port matches any port, as browser match patterns do.
- FOR THE OWNER (B3): strict mode turns on AppArmor's
  `kernel.apparmor_restrict_unprivileged_userns` while it acts (Ubuntu's
  default; Mint turns it off), else `unshare -Urm` mounts an exec tmpfs.
  Profiled apps (Chrome, LibreWolf, Firefox, Flatpak, Steam, Discord,
  Slack, VS Code) are unaffected; an Electron/Chromium app without one run
  from an exempt folder aborts (SUID sandbox) unless `--no-sandbox`. Keep
  it, or load an AppArmor profile allowing user namespaces for exempt
  folders? Known limit too: a short program copied to a world-writable
  folder outside the noexec ones still runs once.
- PROPOSED (B4): while a freeze runs, its mode only changes to a stronger
  one (allowed apps < lock screen < logout < shutdown); a weaker one is
  refused (`refused()`, not a bypass); an extension naming none keeps the
  mode. Partly decided (SPEC §4.8, `freeze.ExtendMode`): a running lock,
  logout or shutdown freeze never becomes allowed apps only. Still open:
  other weaker changes (shutdown → logout → lock screen); not rechecked in
  the VM.
