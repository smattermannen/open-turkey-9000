# GUI

- Covers: `gui/kc9k-gui.py`, `gui/kc9k_gui/*.py`, `gui/kc9k.desktop`, `ci/gui_*.py`, `ci/cloudfake/`, `cli/duration.go`, `cli/guiparse.go`, `cli/guiwords.go`
- SPEC: §4.1–4.13, R-GUI-1–3
- Connects to: every note (each GUI change runs a `kc9k` command); [testing](testing.md) (GUI smoke tests)

## Structure (`gui/kc9k-gui.py`, GTK 3)

- Files: `kc9k-gui.py` holds the imports and runs the parts in
  `gui/kc9k_gui/` (installed in `/usr/local/lib/kc9k-gui/`, the script as
  `/usr/local/bin/kc9k-gui`) in `PARTS` order into its own namespace (`exec`):
  one module as before, so tests replace `CLI`, `PREFS_PATH` there. Parts
  have no imports; a new part goes in `PARTS`, `Makefile` and
  `build-deb.sh` take `*.py`. `base` (constants, `run_cli`, prefs, theme,
  card helpers), `fields` (durations, numbers, timer lock, `LockPicker`),
  `lists` (`EditableList`, `ListCard`, phrase sets), `charts` (statistics
  widgets), `circadian` (clips, wallpapers, `CircadianPage`), `automation`
  (`AutomationEditor`, triggers, places), `window` (`Window`: build,
  `run`, state, access passwords), one `win_*` mixin per page (places,
  dashboard, blocks, modes + opened block, block actions, clusters, device,
  stats, settings, account), `app` (`Tray`, `APP_CSS`, `App`). Find a method:
  `grep -n 'def NAME' gui/kc9k_gui/*.py`.
- Reads `kc9k gui-state`, `kc9k stats --json`; every change runs a `kc9k`
  command. Menu entry / `kc9k-gui` (`python3-gi`); theme in
  `~/.config/kc9k/gui.json`.
- Dialogs: all run through `Gtk.Dialog.run`, wrapped at import
  (`enter_presses_ok`): OK/Accept/Yes/Apply is the default response and
  entries activate it, so Enter presses OK (A15, `ci/gui_enter_smoke.py`).
- Blocks page (§4.2): `blocks_stack` "cards" (`update_block_cards`,
  `block_card`: a `kc9k-row` of the name, `block_meta` (lifted, first
  window or Automated, breaks, lock pills) and the switch, or a *Locked*
  pill in its place while held; `rows_look` draws the box of rows as one
  card), "detail" (`open_block(name, tab)`, in a `Clamp`; top fixed, only tabs
  scroll in `detail_scroll`; `block_tabs` (class `kc9k-tabs`) Websites,
  Apps, Schedule (`automation_page`; hidden in a mode), Breaks,
  Protection; `tab_pages`, `open_tab`, `shown_tab`; old tab names
  "Breaks & allowance"/"Bypass prevention" map to them), "mode"
  (`open_mode`, `update_mode_view`).
- Lists (SPEC §4 Layout): `ListCard.make_shell` (also `PhraseSetCard`): a
  `header` toggle row (chevron, name, kind and count) opens `body` (a
  `Revealer`); Rename…/Delete… behind ⋯ (`more_menu`). `update_lists`
  shows a block's first lists collapsed; one added while it is open, or
  its only list, open (`set_open`).
- Schedule tab and `AutomationEditor`: quick picks (`SCHEDULE_PRESETS`,
  `button.kc9k-chip`) above the `WeekCalendar`, then the Automation card.
- `confirm_lock` (R-LOCK-12): a plain `MessageDialog` (no warning sign),
  the lock lines, `LOCK_COLUMNS` (still yours / waits for the unlock),
  *Lock* as the suggested action; titles "Set this lock?"/"Set these
  locks?" as on Windows.
- Owner 2026-12-15: a button that can't be used is hidden, never greyed
  (`show_if`, or `set_visible` with `no_show_all`); switches that show a
  locked state stay greyed. No explaining texts: `help_button` and the
  sweep's `gone()` stand where they were; `page_header` shows no subtitle.
- One *Save edits* (§4.3): typed fields of a block register with
  `form_watch(key, widgets, args)` / `form_edit(key, build)` (the
  numbers of a `ListCard`, a `PhraseSetCard`'s thresholds, a changed
  loaded phrase, allowance, Pomodoro, reward, text and delay breaks,
  schedule lock); `form_held` keeps them as typed through a refresh;
  `finish_draft("save")` runs their commands (into the draft), then
  `block draft B save`; Discard drops both (`form_drop`). Allowance,
  Pomodoro and reward have switches (`switch_section`: the fields show
  while on).
  Modes above blocks (`mode_card`: a row like a block's, drop target
  `BLOCK_TARGET`; drag a block's name onto it); a block in a mode greys
  `block_auto_widgets`. `AutomationEditor` (kind mode/monk/schedule);
  sidebar Schedules (`build_schedules_page`) and Places
  (`build_places_page`).
- Design layer (R-GUI-3, `APP_CSS`): `page_header`, `section` (card;
  `help=` is ignored), `card`, `pill`/`pill_row` (`pills_of`), `flow_row` (into a
  `WrapBox`: laid out like words). `WrapBox` is a `Gtk.Fixed` overriding
  only size vfuncs: never write a container in Python (`do_forall`): GTK
  calls it on a finalized wrapper and spins.
- Look (SPEC §4 Layout, G1): colours only from the theme
  (`@theme_selected_bg_color` = accent; pills are shades of it, `warn` of
  `@warning_color`; a lock is never red); cards lift by a soft
  `box-shadow`; `kc9k-hero` is tinted by `mix()`; `list.kc9k-rows` = rows
  inside a card; transitions 120–150 ms. `page_box` puts a page in a
  `Clamp` (a `Gtk.Box` overriding only `do_size_allocate`): children get
  at most `PAGE_WIDTH` (900) px, centred.
- Overview (G1 2): hero with `dash_status` (Protected / On / Nothing on),
  "On now" rows (pills without "On"), strict mode / no-escape pills only
  while on (`dash_device`), tiles (`button.kc9k-tile`) Monk mode and
  Frozen Chicken, "Today" (`tile_sites`, `tile_apps`, `dash_top`).
- Sidebar (SPEC §4 Layout): `side_rows` = Overview, Blocks, Statistics,
  Settings; Schedules, Places, Hotkeys, Presets, Circadian rhythm and
  Account are rows of `more_list`, packed first on Settings, each page
  under a "← Settings" button. `nav_rows` holds all rows (tests).
  `home_page()` = the sidebar page the shown page belongs to;
  `page_changed` selects its row; `side_activated` (Blocks → the list,
  Settings → back from a sub-page).
- Inputs (R-GUI-1/2): `DurationField` (typed `2d 4h`, says why when wrong,
  never clamps), `NumberField`, `TimerLockField` (none / for / until
  date), `LockPicker` (every lock kind shown at once, no More locks;
  fields that depend on a tick shown only when ticked; `relock_any=True` for blocks,
  modes, hotkeys; setting locks: re-lock only with text/password;
  `partner=` gui-state `cloud`, a block's Add locks… only: "My accountability partner
  holds it" → `--password-stdin --partner-holds`, no password typed;
  Settings > Passwords "Partner holds it…" → `password set
  --partner-holds`).
  CLI side `cli/duration.go` (`parseUserDuration` with d/w and the
  fields' words: `2 days and 4 hours`, `1,5h`; `humanDuration`,
  `untilToday`, which takes `YYYY-MM-DD 6:30 pm` too). Every time the CLI
  reads takes 12-hour times (`schedule.ParseTimeOfDay`: `6:30 pm`, `6pm`,
  `18.00`; `ParseEndTime`: `12:00 AM` is midnight, as `24:00`;
  `circadian.ParseClock`).
  `kc9k gui-parse` (`cli/guiparse.go`, hidden, no access password; W60
  (12), R-GUI-1 once for both GUIs): one line of JSON on stdin, a list of
  fields (`kind` length, number, time, end or entries; `text` as typed;
  `min`, `max`, `zero`, `bare`, `why_max`, `phrases`), `--clock 12|24`;
  answers a list of `problem` or `value`, `arg` (as the commands take it),
  `words`, `entries` (one entry per line; a line split at spaces only
  when every part is a site, address or pattern (`.`, `/`, `*`, `:`,
  `(`), so `true name` stays whole; phrases whole). Both GUIs read their fields with it: GTK's
  `gui_parse` (`base.py`, synchronous, answers kept per text and clock)
  behind `DurationField.read`, `NumberField.read`, `parse_clock(text,
  end)`, `LockPicker.range_spec`, `split_entries`; the Windows GUI's
  `Parser.cs` (notes/gui-windows.md). A clock or first weekday change
  redraws every page from a fresh read (`redraw_everything`).
  `kc9k gui-state --clock 12|24 --first-day monday|sunday` carries the
  sentences shown (`cli/guiwords.go`, W60 (12)): each block's `words`
  (`pills` with `kind` on/locked/lifted/off/warn, `lock`, `breaks`,
  `summary`, `nepsis` with its count while active, `ladder`, `windows`),
  schedules' and modes' `summary` and `window_words`, browsers' `status`,
  setting locks' `parts`, `nepsis_words`/`nepsis_ladder`; the words both
  GUIs had (`TestGUIWords*`); hidden `gui-words` words a gui-state JSON
  read on stdin, for the Windows fake (`TestGUIWordsOfAState`; `--stats`:
  a `stats --json` output, notes/allowance.md). Both GUIs
  show them (Windows: notes/gui-windows.md); GTK passes `words_args` on
  every read and reads them with `words` and `pills_of`; its `schedule_summary` stays for the
  automation editor's unsaved windows; the smoke tests check the CLI's
  words are shown.
- Locks: Start runs `kc9k start` at once (`start_block`, D2); once on, Add
  locks… (`add_locks`). Lock state follows unlock order (`lock_order`,
  R-LOCK-6): cards name the next lock to unlock, pills in that order;
  `waiting_words` words a timer/restart lock behind a non-timer one as
  waiting, as the CLI confirmation does: once, after `choose_lock_order`
  (which gives the order only), behind the locks already on (a block's,
  a setting's, a freeze schedule's, a mode's blocks'). Extend timer… (`extend_timer`)
  runs `kc9k extend` while `lock_order` has a timer lock.
- `EditableList` + `ResizeGrip` (drag taller, double-click resets); height
  in gui.json `list_heights` per `size_key`, applied live to same-key lists.
  `set_items` keeps `items` and changes only the rows between the common
  start and end (`_replace`; above 500 rows a refill with view and filter
  detached): one entry in 100,000 is < 50 ms (`ci/gui_lists_smoke.py`;
  owner 2026-12-16, editing was slow). `ListCard.update` reads ad groups
  only while Ads is ticked.
- Schedule grid: drag adds, click removes, filled = block window, outlined
  = allow window, one-click presets.
- ClipEditor (as FL Studio's clip, owner 2026-12-15): right-press on the
  clip adds a point and drags it while held; right-click a point → menu
  (`point_menu`: Delete, curve to the next point: single, double, hold,
  stairs; `mode_shape` mirrors Go); right-click a bend handle
  straightens; Alt+click deletes; drag (Alt or Shift: no snapping); drag
  mid-segment handle to bend (D4); double-click to type.
- Phrase editor (`PhraseSetCard`, owner 2026-12-16): `editor_box`
  hidden until a phrase is loaded or *Add phrase* (`add_phrase`, always
  shown) opens a new one named with the next free *Phrase N* among stored
  and new ones. A new phrase that reads as one (and isn't in the set) is a
  form edit `("new phrase", set, place)` running `phrase-set add` at Save
  edits; its `snapshot()` waits in `pending_new` and the list shows it
  "(not saved)" (`list_phrases`; pruned by `form_held` after a save or
  Discard, then the saved one stays loaded). A changed loaded phrase is a
  form edit (`phrase-set change`). Add phrase asks only before dropping a
  new phrase typed in part (`ask_drop`); Delete phrase drops a new one
  without asking, asks for a stored one (`remove_loaded`); import puts
  terms in the open phrase (`import_terms`). The preview shows only what
  keeps it from being a phrase.
- Settings (§4.10): *Supported browsers* lists names (`browser_rows`,
  no install); one *SafeSearch* switch (`browser safesearch on|off`, on
  when all four engines are; its lock line shows the first engine still
  locked, Unlock… unlocks that one); social media *Apply all* runs
  `social B all on`.
- Account page (`win_account.py`, §4.14, area settings): in the sidebar
  only while gui-state says `cloud` (a build or `account server` with
  KC9K's cloud; ROADMAP `L1`: on hold), `update_dashboard`. `account status
  --json` read in the background when shown and after each command
  (`refresh_account`; one asked while another runs runs again after it,
  `account_again`: the running one may have read before the change);
  email + Log in / Sign up (password asked, twice
  for sign-up; `account signup|login` with it on stdin), Log out (asks).
  Upload all (`sync upload`; asks when an upload would be replaced).
  Download all: `sync download --dry-run` first, its lines and the locks
  it sets in one confirmation (R-LOCK-12), then `sync download --yes`
  (`--no-confirm-ok` after the monk tick if the CLI asks).
  Accountability partner section (§4.15, signed in only): `partner
  --json` and `partner requests --json` read with the status; partners
  with Remove… (asks), invitations with Accept/Decline, partnered with
  Leave…, requests with Approve/Deny (others') or Unlock (own, approved);
  invite, reports combo, Ask to unlock… (a block or settings), Inbox…,
  Send now. `ci/gui_account_smoke.py` against `ci/cloudfake` (`cloudtest`
  served).
