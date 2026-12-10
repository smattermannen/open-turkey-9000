# Windows: tamper protection, strict mode, no-escape

- Covers: `blocker/tamper_windows.go`, `strict_windows.go`, `strictlegacy_windows.go`, `strict_ci_windows.go`, `noexec_windows.go`, `timerights_windows.go`, `bootsync_windows.go`, `taskmgrpolicy_windows.go`, `firmware_windows.go`, `firmware_wmi.go`, `enforce/sys_windows.go`, `cli/guidedsetup_windows.go`
- SPEC: §3.8, §3.10, §4.10 Device protection, R-ESCAPE-1, §6 2026-11-21
- Connects to: [windows](windows.md) (service), [windows-layers](windows-layers.md), [device](device.md), [locks](locks.md), [browsers](browsers.md)

## Tamper protection against an administrator (W5)

- `blocker/tamper_windows.go`; `guardPlatform` (`enforce/sys_windows.go`,
  each cycle after `enforceLockdown`) puts back anything changed and logs
  tamper (§3.10, counted like a daemon restart). An admin can still win
  (take ownership, rewrite ACLs, stop things); each step is undone within
  a cycle and counted. Nothing hides from Defender.
- Always (`GuardService`): `ServiceSDDL` (Administrators: query, start,
  read only); automatic start, program path, restart on failure; Safe Mode
  registration (`SafeBoot\Minimal|Network\kc9k`); watchdog task
  `\KC9K\Watchdog` (SYSTEM, boot + every minute, `kc9k watchdog`
  starts/recreates the service; admins can delete it → recreated,
  counted); program/data folder security (not while the earlier build's
  strict mode deny entries remain; compared structurally by `sameSecurity`, never as text). An agent
  ended while its session lasts counts too.
- Strict mode (`ApplyLockdown`, W60 (1), principle 3): no
  administrators. Each cycle every member of Administrators (accounts and
  groups, `winapi.AdministratorSIDs`) but the built-in Administrator is
  taken out (`SetAdministratorsMember`), its SID noted first in
  `strict-admins.json` (`platform.StrictAdmins.Taken`); the built-in
  Administrator (RID 500, can't leave) turned off, noted (`AdminOff`)
  first if it was on. A failed members read changes nothing. First
  cycle: the sessions signed in (`deskSessions`) are told
  (`NotifyDesktop`) and each signed out once 60 s later
  (`WTSLogoffSession`): running tokens keep their groups until then.
  Later, an account put back or the built-in Administrator turned on is
  undone and counted (`StrictRepairs`). The pipe still takes the taken
  accounts' commands (`isAdminToken`, [windows](windows.md)).
  `RemoveLockdown`: `RemoveNoexec`, legacy undo, every taken SID put
  back, the built-in Administrator on again if it was, file removed (kept
  while any fails). Windows' own default ACLs then keep a non-admin from
  KC9K's service, files and keys, other services, SYSTEM tasks, WMI,
  installers and privileges. CI's `kc9k-ci.exe` (`-tags kc9kci`,
  `strict_ci_windows.go`) logs the sign-out instead: the runner's session
  runs the job. Tests: `TestWinStrictNoAdministrators*`, the service
  checks (an admin account's new sign-in has no Administrators, still
  runs kc9k).
- Legacy (`strictlegacy_windows.go`): the earlier build's deny entries
  (`lockdown.json`), extras (`strict-extras.json`: service manager DACL,
  `DisableMSI`, LSA rights, accounts turned off) and heavy pass
  (`strict-heavy`: service DACLs, Task Scheduler, WMI) are undone
  whenever found, strict mode acting or not; `kc9k uninstall` waits
  (`WaitStrictUndone`). `TestStrictLegacyDeniesOut`.
- Downloaded/portable programs (`noexecScope.userProgram`: profile
  folders but AppData, `AppData\Local\Temp`, removable drives) closed
  (`CloseNoexecPrograms`) unless exempt; AppData installs run. Profiles
  where Windows keeps them (`profileFolders`, W58: `ProfileList`'s
  `ProfilesDirectory` folders, each `ProfileImagePath` outside Windows'
  folder, `Public`); exempt folders and programs compared in long form
  (a short name `RUNNER~1` matches). Starts
  blocked too (W25, `noexec_windows.go` `ApplyNoexec`): Software
  Restriction Policies path rules (registry, so Home has them; all users),
  keys `{4B43394B-…}`: profiles, `AppData\Local\Temp`, Public, removable
  drives disallowed; AppData, exempt folders (long paths) and `*.lnk`,
  `*.url` allowed (W58: an extension rule outranks a folder's, so
  shortcuts open and their targets are judged); not
  Windows' Temp (SYSTEM uses it). `ensureSRPOn` sets missing SRP values
  (DefaultLevel, TransparentEnabled 1, PolicyScope 0, ExecutableTypes
  without LNK and URL;
  off on Windows Server), noted in `srp-made`; `RemoveNoexec` removes
  exactly KC9K's, first in `RemoveLockdown`. Shells started before the
  rules may keep old policy: `CloseNoexecPrograms` catches their starts.
  Service-run PowerShell: 90 s limit (firmware 5 min).
- `refreshPolicy` (var; forced `RefreshPolicyEx`, needed since rules are
  plain registry): only after a rule really changed.
  `TestStrictSRPRefreshOnlyOnChange`.
- VMs (W24, `closeVirtualMachines`): people's VM, WSL, Sandbox, QEMU,
  Docker programs (`vmPrograms`, `isVMProcess`) closed with children,
  `vmwp` ended, `vmServices` stopped; logged, not counted.
- Block time and date changes (W60 (2), `timerights_windows.go`
  `SyncTimeRights`, each `guardPlatform` pass; on = tamper clock on and
  anything locked, a failed read changes nothing): every holder of
  `SeTimeZonePrivilege`/`SeSystemtimePrivilege`
  (`winapi.AccountsWithRight`) but SYSTEM, LOCAL SERVICE (the time
  service), NETWORK SERVICE and services (`S-1-5-80-…`) loses it, noted
  first in `time-rights.json`; people's running tokens lose both for good
  (`stripPrivileges`, once per process); `SettingsPageVisibility` gets
  `dateandtime` hidden (`hideTimePage`: added to `hide:`, taken from
  `showonly:`), its value noted first. Given back or shown during a lock:
  undone and counted. Off: rights and the page's value put back, file
  removed (kept while any fails); programs that ran meanwhile keep the
  loss until sign-out. `kc9k uninstall` puts back first
  (`RemoveTimeRights`). `TestWinTimeRights*`, `TestHideTimePage`; service
  checks (secedit, `whoami /priv`, `tzutil`, `Set-Date`).
- Recovery environment and boot menu, one sync (W60 (6),
  `bootsync_windows.go` `SyncBoot(resetGuard, noEscape)`, each
  `guardPlatform` pass; a failure waits a minute): `wantedBoot` from the
  originals: either acting → recovery environment off; no-escape →
  `recoveryenabled No`, `bootstatuspolicy IgnoreAllFailures`,
  `displaybootmenu No`, `bootmenupolicy Standard`; factory reset
  protection alone → `bootmenupolicy Legacy` (F8 to Safe Mode). What
  differs is set (reagentc, bcdedit); a setting changed since last fully
  applied, with the same wanted value, counted. Originals noted once in
  `boot.json` before the first change (the earlier build's
  `bootlock.json`/`recovery-guard.json` give theirs, then go); put back
  exactly (unset → `/deletevalue`) when neither acts, file kept until
  all is back. Read without a process: `ReAgent.xml`'s `InstallState`
  (W58), the BCD store's registry view (`BCD00000000\Objects\…\Elements`);
  `{current}`'s GUID from `bcdedit /v` once per run. CLI `no-escape
  on/off` (`ApplyBootLock`/`RemoveBootLock`) syncs at once; uninstall
  turns no-escape off and `PutBootBack`. Neither acting and nothing ever
  changed (no `boot.json`, no earlier build's file): nothing is read, no
  `bcdedit` (the MSI's uninstall as SYSTEM was refused it: "a required
  privilege is not held"). `TestWinBootSync*`,
  `TestRecoveryEnabledIn`, `TestWinBootValuesForReal` (against `reagentc
  /info`).
- Guided setup (W15, `cli/guidedsetup_windows.go`): `other-admins`
  (`winapi.AdministratorSIDs`), `builtin-admin` (RID 500), fixed by `net
  user … /active:no`; `safe-mode` info step before no-escape; other
  systems from `bcdedit /enum osloader`.
- Recovery path (W13, principle 4, R-ESCAPE-1): Safe Mode is the recovery
  boot (`SafeModeBoot`); `KernelCmdline` then carries `kc9k.nofreeze`
  (freezes, lockdown skipped unless no-escape; blocks stay), `kc9k
  recover` works. Factory reset protection on and no-escape off → F8 menu
  on (`bootmenupolicy Legacy`, above).
- Factory reset protection while anything is locked: recovery environment
  off (Reset this PC needs it; `SyncBoot` above). Image writers (Rufus,
  Ventoy, Media Creation Tool…) join its apps.
- Task managers (W60 (8)): while the setting is on and anything locked,
  `DisableTaskMgr` and `DisableRegistryTools` = 1 in each signed-in
  person's `HKU\<SID>\Software\Microsoft\Windows\CurrentVersion\Policies\System`
  (`taskmgrpolicy_windows.go`), each value noted before its first change
  (`task-manager-policies.json`, nil = none) and put back exactly after;
  one already 1 is left. Taken out during a lock: set again, counted. A
  person signed out at the end gets theirs back at their next sign-in;
  uninstall loads their `NTUSER.DAT` (`RegLoadKey`, `HKU\kc9k-<SID>`) for
  it. `platformTaskManagers` still closes Task Manager, Process Explorer,
  System Informer, Process Monitor, Resource Monitor, Autoruns, PsKill;
  sc, bcdedit, schtasks, taskkill, reagentc, msconfig, mmc, regedit are
  left (harmless without an administrator, W60 (1)).
- Firmware lock (W19, `firmware_windows.go`, `firmware_wmi.go`): vendor
  WMI (as Linux's drivers): Dell `root\dcim\sysman` (`biosattributes`,
  `wmisecurity`); Lenovo `root\wmi` (`Lenovo_BiosSetting`,
  `SetBiosSetting` + `SaveBiosSettings`, `SetBiosPassword` "pap";
  passwords without "," or ";"); HP `root\HP\InstrumentedBIOS`
  (`SetBIOSSetting`, "Setup Password", `<utf-16/>`). Read script → JSON
  (`wmiStatus`); write script reads `wmiRequest` on stdin (no passwords on
  command lines). Same purposes and order as Linux.
