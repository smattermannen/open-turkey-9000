# Hotkeys and notifications

- Covers: `blocker/hotkeys.go`, `db/hotkeys.go`, `cli/hotkeys.go`, `notifications.go`, `notify.go`, `enforce/notices.go`
- SPEC: §4.13, §4.10 Notifications, R-LOCK-12
- Connects to: [locks](locks.md) (lock flags, confirmation), [actions](actions.md), [device](device.md)

## Hotkeys

- Cinnamon/GNOME dconf keybindings `kc9k<id>` (shown "KC9K: …") → `kc9k
  hotkey run <id>`. Keys `ctrl|alt|shift|super+key`, F1–F24 alone;
  named keys in any spelling written as GTK names them (`namedKeys`:
  `enter` → `Return`, `Space` → `space`); Windows refuses at add a key it
  can't register ([windows-layers](windows-layers.md) Hotkeys).
  Notification on press.
- Starts in-process with the hotkey's lock flags (`hotkeys.lock_args`, in
  unlock order; `addStartLockFlags`, `parseLockFlags`, `parseLockArgs`;
  old rows only `lock_for`). Any lock `start` takes; on an active block a
  press adds locks as `start` does. Password lock hash taken at `hotkey
  add` (`presetPasswordHash`; never in gui-state; backups
  `hotkey_password_hashes`); settings password asked at `hotkey add`.
- Actions (`db.HotkeyAction`, `hotkeys.actions`, `Hotkey.Steps`; `--do`
  via `parseHotkeyAction`, `runHotkeyAction`): start/stop, mode-on/off,
  mode-run, monk, freeze, close-browser, lock-screen, logout, shutdown,
  custom, in order; one desktop confirmation per press for all its locks
  (older hotkeys: asked at each press).
- GUI Hotkeys page (`build_hotkeys_page`; settings area): Add hotkey…
  (`add_hotkey_actions`), Start a block… (`add_hotkey`, `HotkeyFields`,
  `LockPicker`), Save as preset….

## Notifications (`blocker.NotifyDesktop`, `enforce/notices.go`, `kc9k notifications`)

As each person on their session bus: `notify-send`, else `busctl --user`
(Ubuntu Cinnamon lacks libnotify-bin). User picks kinds (window start/end,
timer lock end, Pomodoro, allowance, app closed) and advance minutes
(default 5, each once); windows only of blocks that are on; scheduled
freeze always (5 and 1 min). `page` and `page-available` choose the block
page's corner (`notes/extension.md`).

When an action runs (owner 2026-12-16): `notifications action
nothing|title|why|found` (`NoticeOptions.Action`, default why) and
`action-<kind> on|off` (`ActionNoticeKinds`: warning, close-browser,
lock-screen, logout, shutdown, monk, mode; in `Off`). `actionNotice` builds
title and body for `Run`, `runAnnounced` (R-WARN-1, mandatory: at least the
title and "Save your work."), bypass prevention (R-WARN-2, mandatory) and
the app-closed notice. found = `Consequence.Found` (page address, apps,
window title). GUIs: *When an action runs* list and a box per kind in
Notifications (`ACTION_SHOWS`, `Tables.ActionShows`);
`TestActionNotificationLevels`, `ci/gui_settings_smoke.py`. Android has
no actions yet.
