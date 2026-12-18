# GUI on Windows

- Covers: `windows/gui/` (`Kc9k.Core/`, `Kc9k.Gui/`, `FakeKc9k/`, `Kc9k.Tests/`, `Kc9k.UiTests/`, `fixtures/`, `check.sh`), `windows/Directory.Build.props`, `.github/workflows/windows-gui.yml`
- SPEC: §4.1–4.13, R-GUI-1–3, §6 2026-11-21 (Windows)
- Connects to: [gui](gui.md) (the GTK GUI, the feature reference), [testing](testing.md), [install-windows](install-windows.md)

## Code

- **Shape**: C#, WinUI 3 (App SDK 2.6, .NET 10, unpackaged,
  self-contained, x64), no XAML markup (pages built in C#, `Ui.cs`), so
  `windows/gui/check.sh` builds Core tests and the GUI on Linux
  (`EnableWindowsTargeting`); packaging needs Windows. `App` implements
  `IXamlMetadataProvider` (`XamlControlsXamlMetaDataProvider`);
  `EnableMsixTooling` puts theme resources in the PRI. One GUI per user
  (`AppInstance.FindOrRegisterForKey`; `KC9K_GUI_MULTI=1` for tests).
- **Contract** (`Core/Cli.cs`): `ProcessCli` runs `kc9k.exe` (`KC9K_CLI`,
  beside the GUI, one folder up, `PATH`) without a console, so a text
  lock's challenge opens its own window (R-LOCK-5). `CliSession` passes
  passwords on stdin as GTK does (`--access-lines N`, `--settings-line`,
  then the command's secret; block passwords via `gui-state --reveal`,
  which reads one line per name; a password that opened nothing — block
  or draft gone, no password any more, still hidden — is forgotten after
  the read, so it is asked again; a draft's is kept once `block draft`
  took it; a rename carries it). `CliResult.Stdout` is standard output
  alone (exports); `Output` adds standard error (shown). Typed values go
  through `CliArgs.Typed` (W58): `--` before them, flags first, when one
  starts with "-" (else the command is unchanged; `Drafts.ToDraft` and
  the `--yes` retry, `CliArgs.WithFlag`, allow for it). A refusal "this
  sets a lock; add --yes to confirm:" is confirmed with the CLI's lines
  (`ConfirmLock`) and run again with `--yes` (`LocksToConfirm`: a hotkey
  preset's locks).
  `Controller` (`Shell/`) = GTK `Window`: commands in the background with
  a progress bar (R-GUI-3); state re-read after each command (awaited:
  a read already running is read again after a change, and a timer tick
  never throws a read away), every 5 s (stats 30 s); refusals in a dialog in the CLI's words; "needs the
  settings/access password" asks and reruns; `access_unused` passwords
  dropped; idle minutes forget access passwords. Never stops the window
  (§4.3 stability): kc9k is started off the window's thread; reads stop
  after 120 s, changes after 30 min (a text lock's challenge may be
  typing); output a child of kc9k holds open is read for 5 s after it
  ends; one state and one stats read at a time (asked meanwhile: once more
  after); a failed read shows the banner (its text also the banner's
  HelpText) until the next good one.
- **Drafts** (§4.3, `Core/Drafts.cs`, GTK's `DRAFT_EDITS`/`DRAFT_READS`):
  an edit to the opened block goes to `NAME (draft)`, the first making it.
- **State** (`Core/State.cs`): typed `gui-state`/`stats --json`
  (unknown fields ignored; `TimeWindow` = window type). The sentences
  shown come worded from `gui-state` (W60 (12), notes/gui.md): `Block.Words`
  (`PillWords.ToPill`), schedules' and modes' `Summary`, `Status`,
  `SettingLock.Parts`, `NepsisWords`/`NepsisLadder`; every read passes
  `--clock`/`--first-day` (`CliSession.ReadStateAsync`). `Words.cs`
  keeps lengths, dates and the automation editor's unsaved windows
  (`ScheduleSummary`, `WindowWords`); `Phrases.cs` GTK's other words.
- **Typed fields** (R-GUI-1, W60 (12), `Core/Parser.cs`): lengths,
  numbers, times and list entries are read by `kc9k gui-parse` (notes/gui.md):
  `Parser.Known` gives a kept answer or asks (fields changed within 30 ms
  in one call); a waiting `CheckedField` looks again once they come
  (`Parser.WhenAnswered`, one-shot: no Loaded/Unloaded subscription, whose
  order WinUI doesn't keep when a dialog moves its content), before
  `Parser.Answered`. Until then a rule's `Reading` is
  `Waiting` (problem "": not valid, nothing said). A dialog's OK stays
  enabled while answers are due (`Dialogs.Guard`: a press or Enter waits
  for them, then closes only if valid); page actions await
  `CheckedField.ReadyAsync()` before reading a field.
  `DurationRule`/`NumberRule`/`Clock.Read` (end: 24:00 and 12:00 AM are
  midnight)/`LockSpec.RangeSpec` use the answers (words, `Arg`);
  `EditableList.SplitEntries` splits Add's text. `Clock.FromText` reads only
  the CLI's own `HH:MM` from its state. Logout and shutdown lengths go to
  a week (`Tables.FreezeMax`, as `db.MaxFreezeMinutes`). A clock or first
  weekday change redraws every page from a fresh read (`Controller.Redraw`).
- **Design** (`Theme.cs`, R-GUI-3, SPEC §4 Layout): pills and the hero
  from the system accent (`SystemAccentColorLight3`/`Dark2`; a lock is
  never red), cards 12 DIP corners; `Ui.Page` keeps the column at most
  `Ui.PageWidth` (900) wide, centred. Styles as a XAML string loaded at
  run time, so `{ThemeResource}` follows light/dark/high contrast live
  (code-drawn colours: `Theme.Brush(key, element)`); Mica, or the
  darkness slider's solid background in dark. Every control has an
  accessible name and `AutomationId`; charts are plain elements.
  ContentDialogs show one at a time: a dialog asked from inside the open
  one (`Dialogs.Nested`: a hotkey's Add action…, a bypass step's custom
  action Change…) makes it step aside, keeping its controls, and it comes
  back after (`NestedDialogTests`); `ClipEditor` still hides, asks and
  reopens. `ConfirmLock` = R-LOCK-12, with `Tables.LockColumns` (still
  yours / waits for the unlock, `LockColumn0/1`).
  `Dialogs.Show` makes the primary button the default: Enter presses OK
  once it can be used, also on a closed drop-down (A15, `DialogKeyTests`);
  a box that takes Enter itself (Custom action's) keeps it.
- **Pages** (`Pages/`, one per GTK page, `Tables.Pages`; Settings last;
  covered while its access area is closed, §3.11). Sidebar =
  `Tables.SidePages` (Overview, Blocks, Statistics, Settings, Ctrl+1–4);
  the others are rows on Settings (`SettingsPage.AddPages`, `Open_KEY`),
  each under "← Settings" (`BackToSettings_KEY`), Settings selected
  meanwhile (`selecting`); `GuiApp.Page` opens them that way (a click a dialog takes: the item's UIA pattern, checked by `PageTitle`): `OverviewPage`
  (G1: hero with `Status` word, headline, device pills only when on,
  `DeviceLine` = the global ladder; "On now" rows without the On pill;
  tiles `QuickMonk`, `QuickFreeze`; "Today" with `TileSites`/`TileApps`
  and the top chart), `BlocksPage` (one card of rows: `BlockCard_`
  name, `BlockMeta_` = `BlockLine.Meta` (Core), `BlockSwitch_` or
  `BlockLocked_` (the pill's text carries the name: a Border is not in
  UI Automation); modes as rows, `ModeLine_`; drag a block row onto a
  mode row, or context menu / Shift+F10) with `BlockView` (tabs
  `Tab_websites`, `Tab_apps`, `Tab_schedule` (the `AutomationView`, hidden
  in a mode), `Tab_breaks`, `Tab_bypass` (Protection); Start, then Add locks…; owner
  2026-12-15: a button that can't be used is collapsed (`Ui.Shown`),
  never disabled; one *Save edits*: `Watch(key, args, fields)` snapshots
  each group of fields at a state read, a changed group waits in
  `pending` (kept as typed through reads), cards add theirs with
  `FormEdit` (numbers, thresholds, a changed loaded phrase, a new phrase
  `newphrase:{card}:{place}`: `PhraseSetCard` follows GTK's design,
  `pendingNew`, " (not saved)" rows, `{card}_AddPhrase`, editor box
  collapsed until opened);
  `FinishDraft("save")` runs them (into the draft), then `block draft B
  save`; allowance, Pomodoro and reward have switches; social media
  *Apply all*), `AutomationView`, `ModeView` (monk mode, Frozen Chicken via
  `Device.cs`; wallpapers for every mode, Frozen Chicken and monk mode too), `SchedulesPlaces.cs`, `HotkeysPage` (worded win+; CLI
  also takes super+; `Words.HotkeyProblem` takes the keys Windows can
  have, as `ParseAccel` and `windowsKeys`: letters, digits, F1–F24, named
  keys in any spelling), `PresetsPage`, `StatsPage` (own `stats --json` read
  with frame, filters and `--top`, its sums and words the CLI's
  (notes/allowance.md); JSON export, GTK has none), `CircadianPage`,
  `SettingsPage` (Windows wording; `Startup`: Open at sign-in shortcut).
- **Controls** (`Controls/`): `EditableList` (§4.3 keys: Enter adds,
  Delete/Backspace removes, Ctrl+A, Ctrl+F, Enter/double-click edits; a
  grip under it (`…_Grip`, as GTK's ResizeGrip): drag or Up/Down, 80 to
  1400 DIP, kept per list kind in gui.json and given at once to every list
  of that kind on screen; double-click or Enter: the usual 150, forgotten;
  `Fill` changes only the span `ListDiff.Span` (Core) names, a refill above
  500 rows: principle 9, owner 2026-12-16, `ListDiffTests`),
  `ListCards.cs`, `Locks.cs`
  (`LockPicker`, `TimerLockField`), `LockDialogs.ChooseOrder` (R-LOCK-6: the
  order only; `LockDialogs.Lines` words each lock once by `LockSpec.Waiting`, behind
  the locks already on: a block's, a setting's, a freeze schedule's, a
  mode's blocks'),
  `NepsisDialog` (`--step-json`), `AppPicker` (Start menu shortcuts and
  running programs; adds the program file's name), `WeekCalendar`
  (Canvas; quick picks `Tables.SchedulePresets` as chips above it;
  keyboard way: the window list in `AutomationEditor`: a changed
  window is added first, with its break, then the old one removed, so a
  refused change leaves it; its places' drop-down is refilled only when
  the places change), `ModeView`'s custom actions: added, then removed
  (`Words.ListChange`), never cleared first,
  `ClipEditor` (as FL Studio's clip, notes/gui.md; point menu a
  `MenuFlyout`; keyboard way: Points…, with the curve), `Charts.cs`.
  `LockPicker` shows every lock kind at once (no More locks). No
  explaining texts: `Ui.HelpButton` is collapsed, `Ui.Section`'s help and
  `Ui.SettingRow`'s detail are not shown, `Ui.Gone()` stands where a text
  was. Settings: *Supported browsers* by name (no Install), one
  `Browser_safesearch` (`Tables.SafeSearchEngines`).
- **Shell**: `Files.cs`: file dialogs, list import (`list read` routes
  phrases to a phrase set)/export; `ImportProject` (Settings › Project):
  `project import --dry-run` shown, `ConfirmLock`, then `project import
  FILE [--yes]` (with locks or custom actions); `KC9K_GUI_IMPORT_FILE`
  for tests. `Tray.cs` (`Shell_NotifyIcon`, comctl32 subclass; the icon
  follows "Show in the notification area", is added again on
  `TaskbarCreated` after Explorer restarts; started hidden without an
  icon, the window shows); menu
  `Core/TrayMenu.cs`: only strengthening actions (start a block/mode, monk
  mode, Frozen Chicken, new block), Open, Quit (blocks stay on).
- **Preferences** (`Prefs.cs`): `%APPDATA%\kc9k\gui.json`
  (`KC9K_GUI_PREFS`): theme, darkness, clock, weekday, tray, list heights,
  window geometry (only on a screen still there; `window_width/height` in
  physical pixels: 800 opens 400 DIP at 200 %), open on. `Options` must
  be set before `Current` reads the file (static field order).

## Tests

- `FakeKc9k` (built as `kc9k.exe`) replays `fixtures/gui-state.json` and
  `stats.json` from `KC9K_FAKE_DIR`, answers `responses.json` (by leading
  arguments), logs each command and its stdin to `commands.log`;
  `gui-parse` goes, unlogged, to a real kc9k.exe (`KC9K_PARSE_EXE`, which
  `GuiApp` sets from `KC9K_SCRATCH_EXE`), with `KC9K_DB`; so do
  `gui-state`'s fixture (`kc9k gui-words` with the read's clock flags), so
  a state a test changed shows the CLI's words, and `stats.json` (moved
  to today, in the frame asked: `gui-words --stats --top`). `Kc9k.Tests`
  read fields through a real kc9k too (`RealParser`, `KC9K_PARSE_EXE`:
  `check.sh` builds one with Go, CI's build job before the unit tests). Fixtures
  from the real Linux CLI: `fixtures/make-fixtures.sh path/to/kc9k`, as a
  normal user.
- `Kc9k.UiTests` (FlaUI, UIA3) run the published GUI against the fake
  (`KC9K_GUI_EXE`, `KC9K_FAKE_EXE`), every page in light and dark,
  pressing via UI Automation (`GuiApp.Invoke`, retries a stale element 3×)
  and checking commands run; screenshots to `KC9K_SCREENSHOTS`; gui.log
  printed after. `GuiApp.EditState`/`Respond` change fixture state and
  answers.
- `ParityTests.cs` (W32): counterparts of the `ci/gui_*` GTK tests,
  including `gui_click_everything` (every button once, questions
  cancelled, never "Something went wrong"). `ParityRealTests.cs` and
  `ImportTests.cs`: the rest (`gui_actions`, `gui_trigger`,
  `gui_list_resize`, `gui_phrase`, `gui_phrase_edit`, `gui_places`,
  `gui_playlist`, `gui_wallpaper`, `gui_import`), each twice: against the
  fake, and against the real kc9k.exe on a scratch database (`GuiApp(scratch:
  true, setup:)`: the fake with `KC9K_FAKE_REAL` logs each command and runs
  `KC9K_SCRATCH_EXE` with `KC9K_DB`, which applies nothing and needs no
  service; `GuiApp.Cli`/`RealState` set up and check). No Wi-Fi on the
  runner: places' real run checks the "no network in range" path.
  `GuiApp.PickFile` answers Windows' own open dialog (#32770, File name,
  Enter); `GuiApp.Drag` drags through SendInput (FlaUI's SetCursorPos moves
  are no drag to WinUI); `Front` before clicks and keys (the runner's own
  console comes forward now and then); `Show` scrolls into view (an element
  out of view has no rectangle). The workflow (W55) builds the GUI, the
  fake, the UI test assembly and the real kc9k.exe once (job `build`,
  artifacts `kc9k-gui`, `ui-test-parts`; the `installer` job takes the
  GUI from it) and runs the UI tests in parallel jobs `ui (part)`, each on
  a fresh runner set to 1920×1080: `desktop` (`DesktopTests`: after the
  whole suite the runner loses a drag's start), `real` (`*RealTests`,
  `*ImportTests`), `geometry` (geometry, accessibility), `fake` (every
  other test), `scale-150`, `scale-175`, `scale-200`; screenshots per part
  (`windows-gui-screenshots-<part>`). Its `filter` input runs only those
  tests, as one part (`filtered`, 100 %). A newer run on the same branch
  cancels the older one. The fake moves `stats.json`'s days so the last
  is today (the page shows the last 7 days). `DesktopTests.cs` (W4): a block dragged onto a mode, a window
  drawn on the week, the tray menu (its callback message posted), Open at
  sign-in's shortcut, the challenge window opened by Unlock… (installed
  kc9k.exe; leaves the runner's block locked). `WindowsTests.cs`: W30–W43.
  `ProjectImportTests.cs`. `AccessibilityTests.cs` (W33): every control
  named and focusable; screenshots in high contrast and 200 % text (the
  person's settings restored exactly). `GeometryTests.cs` (W53/W54):
  widths 400–1920 DIP × text 100/150/200 % on every page and block tab:
  nothing outside the client area, no horizontal scroll, no ☰, title at
  one place, Blocks switches in one right column. `StabilityTests.cs`
  (W52, §4.3): a slow command (pages still change, progress bar), slow
  reads not piling up, kc9k.exe missing (banner, no dialogs), two
  refusals one after the other; the fake waits `delay_ms` per answer
  (`GuiApp.Slow`). The workflow also sets the runner's display itself to
  150 %, 175 % and 200 % (`tools/display-scale.ps1`: largest resolution, then the
  scale as Settings sets it, live) and runs the geometry, page and
  accessibility tests again there (parts `scale-150/175/200`); a scale the
  display can't reach is said in that step and its tests are skipped
  (the runner reaches 100–175 % at 1920×1080: 200 % is the laptop's). Tests are per-monitor DPI aware (`DpiAware.cs`): physical pixels,
  as gui.json.

## Built behaviour

Not fixed by `SPEC.md`; the code is the truth.

- Errors (W52, `App.cs`): all unhandled exceptions go to gui.log
  (`UnobservedTaskException` kept alive); a fatal one writes
  `gui-crash.txt`, shown once at the next start ("closed unexpectedly")
  and deleted. `Controller.ShowError` drops duplicate dialogs. Only the
  page shown is updated. Test hook `KC9K_GUI_TEST_THROW` =
  `window`/`task`/`crash` (XAML `DispatcherTimer`: an unheld
  `DispatcherQueueTimer` is collected).
- Layout (W54, as GTK): pages fill the width beside the sidebar (margins
  32 DIP, 16 below 600). `Ui.Side`/`Ui.SettingRow` put a row's controls
  in the right column, moved under the text when text would get < 200 DIP.
  Blocks row: name, pill, Continuous/Automated, breaks left; switch over
  lock link right (`RightColumn`). Titles, button rows, filters are
  `WrapPanel`s, never horizontal `StackPanel`s. Opened block's head ≤ half
  the height; tabs are wrapping toggle buttons (`SelectorBar` left tabs
  unrealized). `cardCache` keeps unchanged cards, so a state read never
  replaces a card under a click.
- Sidebar (W53, `MainWindow.PinSidebar`): pinned at 220 DIP, no ☰; below
  640 DIP (220 + `NarrowestPage` 420) icons only (`LeftCompact`, titles as
  tooltips), never over the page. A page shown from it starts at its top
  (`ScrollToTop`); Blocks pressed in a block returns to the cards.
- Supported browsers (W30, 2.12): every entry of `browsers` is a row
  (name, whether its extension runs); `found` but not `installed` =
  unsupported, no Install button, saying what KC9K waits for (Core's
  `waiting`: the Chrome Web Store listing, Mozilla's signature); Install shows `browsers install`'s words as "Getting
  NAME", not a refusal (`Controller.Run(refusalTitle:)`).
- Overview (W31, §4.1): each block on says its break and bypass prevention
  ladder position (`nepsis_level`, `nepsis_count`); Device line the global
  ladder's. GTK shows neither.
- Shortcuts (W34, `MainWindow.Shortcuts`, listed in Settings › Keyboard):
  Ctrl+1…9 pages, Ctrl+N New block…, F5 re-read, Alt+Left / Back key /
  mouse back from a block, mode or automation to the cards.
- Device protection (W39, `Words.ProtectionLevels`): principle 3's levels
  on Windows, which is on, firmware lock state (`firmware-lock --json`).
- Jump list (W36, `Shell/JumpList.cs`, `Core/StartArgs.cs`):
  AppUserModelID `KillerChicken9000.Gui` (also on the MSI's shortcut);
  tasks start `kc9k-gui.exe --page KEY` or `--do new-block|monk|freeze`,
  handed to a running window. Arguments only open pages and GUI dialogs,
  never a kc9k command.
- A refused switch flips back at once; a locked block's switch is greyed.
- Guided setup (Core W15): unknown step IDs as plain steps;
  `other-admins`, `builtin-admin` get Do it… (`ms-settings:otherusers`);
  `safe-mode` is information.
- Core's Windows-only behaviour in the GUI (W49, `WindowsTests.cs`):
  guided setup steps (W15), help texts (W16), browser Install (W18),
  Close guest profiles' help names Windows' Guest account (W14). Every
  Windows-only setting in [windows](windows.md), [windows-layers](windows-layers.md) and [windows-tamper](windows-tamper.md) has a control (audit
  2026-11-23); a new Core `GUI:` line gets its place and a test here.
