# Installs Killer Chicken 9000 on a disposable Windows machine (GitHub's
# windows-latest runner, or a VM snapshot) and checks the service, the
# named pipe and uninstall (ROADMAP W1). Never run it on a computer you
# use: it installs a service and locks a block.
#   pwsh ci/windows_service_test.ps1 path\to\kc9k.exe
# Give it a kc9k built with -tags kc9kci: strict mode would sign out the
# session running it.
param([Parameter(Mandatory = $true)][string]$Exe)
$ErrorActionPreference = 'Continue'
$failures = 0
function Check([string]$name, [scriptblock]$test) {
    Write-Host "[$(Get-Date -Format HH:mm:ss)] $name"
    $ok = $false
    try { $ok = & $test } catch { Write-Host "  $_" }
    if ($ok) { Write-Host "PASS: $name" } else { Write-Host "::error::FAIL: $name"; $script:failures++ }
}

# K runs kc9k with a time limit, input and output redirected (not a
# console), prints what it printed, and sets $LASTEXITCODE.
function K {
    Write-Host ">> kc9k $($args -join ' ')"
    $psi = New-Object System.Diagnostics.ProcessStartInfo
    $psi.FileName = $script:k
    $psi.Arguments = ($args | ForEach-Object { if ("$_" -match '[\s"]') { '"' + ("$_" -replace '"', '\"') + '"' } else { "$_" } }) -join ' '
    $psi.UseShellExecute = $false
    $psi.RedirectStandardInput = $true
    $psi.RedirectStandardOutput = $true
    $psi.RedirectStandardError = $true
    $p = [System.Diagnostics.Process]::Start($psi)
    $p.StandardInput.Close()
    $out = $p.StandardOutput.ReadToEndAsync()
    $err = $p.StandardError.ReadToEndAsync()
    if (-not $p.WaitForExit(60000)) {
        Write-Host "::error::TIMEOUT: kc9k $($args -join ' ')"
        $p.Kill()
        $global:LASTEXITCODE = 124
    } else {
        $global:LASTEXITCODE = $p.ExitCode
    }
    $out.Result
    if ($err.Result) { Write-Host $err.Result }
}

# W55: the pipe is held by someone else when the service starts (as by an
# upgrade's old process that hasn't ended yet); the service must keep
# trying and answer once it is free, not run without its pipe.
$squat = New-Object System.IO.Pipes.NamedPipeServerStream('kc9k', [System.IO.Pipes.PipeDirection]::InOut, 1)

& $Exe install
Check 'install succeeds' { $LASTEXITCODE -eq 0 }
if ($failures -gt 0) { exit 1 }
$k = Join-Path $env:ProgramFiles 'KC9K\kc9k.exe'
$data = Join-Path $env:ProgramData 'kc9k'
Check 'kc9k.exe is in Program Files' { Test-Path $k }
Check 'the service runs' { (Get-Service kc9k).Status -eq 'Running' }
Check 'the service starts automatically' { (Get-Service kc9k).StartType -eq 'Automatic' }
$sc = sc.exe qfailure kc9k | Out-String
Check 'the service restarts on failure' { $sc -match 'RESTART' }
Check 'Program Files\KC9K is on the system PATH' {
    [Environment]::GetEnvironmentVariable('Path', 'Machine') -split ';' -contains (Join-Path $env:ProgramFiles 'KC9K') }

# W55, continued: the held pipe answers no command; let go, and the
# service makes its own within its longest pause (5 s).
Start-Sleep -Seconds 3
K version 2>&1 | Out-Host
Check 'no command runs while another program holds the pipe' { $LASTEXITCODE -ne 0 }
$squat.Dispose()
$back = $false
foreach ($i in 1..20) {
    $v = K version 2>&1 | Out-String
    if ($LASTEXITCODE -eq 0 -and $v -match '\d') { $back = $true; break }
    Start-Sleep -Seconds 1
}
Check 'the service makes its pipe once it is free again' { $back }

# Forwarded commands: output, exit codes, input.
$out = K block create ci-block 2>&1 | Out-String
Check 'a forwarded command runs in the service' { $LASTEXITCODE -eq 0 -and $out -match 'ci-block' }
K block info no-such-block 2>$null | Out-Null
Check 'a failing command exits non-zero' { $LASTEXITCODE -ne 0 }
$state = K gui-state | Out-String
Check 'gui-state is JSON' { $null -ne ($state | ConvertFrom-Json) }
K block add ci-block example.com | Out-Null
$list = K block info ci-block | Out-String
Check 'changes persist between commands' { $list -match 'example.com' }
$imported = Join-Path $env:TEMP 'kc9k-import.txt'
"example.org`nexample.net" | Set-Content -Path $imported
K block import-list ci-block blocked $imported 2>&1 | Out-Host
$list = K block info ci-block | Out-String
Check 'a file the caller names is read' { $list -match 'example.net' }
# The service could read the database; the caller can't, so neither may
# a command run for the caller (readAsCaller impersonates the caller).
K block import-list ci-block blocked (Join-Path $data 'kc9k.db') 2>&1 | Out-Host
Check 'a file only SYSTEM may read is not read for the caller' { $LASTEXITCODE -ne 0 }

# The data folder is SYSTEM's alone.
$listed = $true
try { Get-ChildItem $data -ErrorAction Stop | Out-Null } catch { $listed = $false }
Check 'an administrator can not list the data folder' { -not $listed }
$read = $true
try { Get-Content (Join-Path $data 'kc9k.db') -TotalCount 1 -ErrorAction Stop | Out-Null } catch { $read = $false }
Check 'an administrator can not read the database directly' { -not $read }

# Commands that never go through the pipe.
K service 2>$null
Check "'kc9k service' outside Windows' service manager is refused" { $LASTEXITCODE -ne 0 }

# Tamper protection against an administrator (W5): the first cycle guards
# the service.
Start-Sleep -Seconds 8
sc.exe stop kc9k | Out-Null
Check 'an administrator can not stop the service' { $LASTEXITCODE -ne 0 -and (Get-Service kc9k).Status -eq 'Running' }
sc.exe config kc9k start= disabled | Out-Null
Check 'an administrator can not reconfigure the service' { $LASTEXITCODE -ne 0 -and (Get-Service kc9k).StartType -eq 'Automatic' }
sc.exe delete kc9k | Out-Null
Check 'an administrator can not delete the service' { $LASTEXITCODE -ne 0 }
schtasks.exe /Query /TN '\KC9K\Watchdog' | Out-Null
Check 'the watchdog task exists' { $LASTEXITCODE -eq 0 }
schtasks.exe /Delete /TN '\KC9K\Watchdog' /F 2>$null | Out-Null
Start-Sleep -Seconds 8
schtasks.exe /Query /TN '\KC9K\Watchdog' 2>$null | Out-Null
Check 'the watchdog task deleted by an administrator is back within a cycle' { $LASTEXITCODE -eq 0 }
Check 'the service runs in Safe Mode too' { Test-Path 'HKLM:\SYSTEM\CurrentControlSet\Control\SafeBoot\Minimal\kc9k' }

# Strict mode while locked (W60 (1)): no administrators. Every account
# leaves Administrators (the built-in Administrator, which can't, is turned
# off) and is put back after; those taken out still run kc9k through the
# pipe. This kc9k is CI's (-tags kc9kci): the runner's session is logged,
# not signed out. Strict mode also closes programs run from people's own
# folders: the runner's are exempted (and listed, for the log).
$own = Get-Process | Where-Object { $_.Path -like "$env:SystemDrive\Users\*" -and $_.Path -notlike '*\AppData\*' -or $_.Path -like '*\AppData\Local\Temp\*' }
$own | ForEach-Object { Write-Host "  own folder: $($_.Name) $($_.Path)" }
$own | ForEach-Object { Split-Path $_.Path } | Sort-Object -Unique | ForEach-Object { K strict exempt add $_ | Out-Host }
$adminsSid = 'S-1-5-32-544'
$members = { @(Get-LocalGroupMember -SID $adminsSid | ForEach-Object { "$($_.SID)" }) }
$builtin = Get-LocalUser | Where-Object { "$($_.SID)" -like '*-500' }
net.exe user kc9kci 'Kc9k-ci-1!x' /add | Out-Host
Add-LocalGroupMember -SID $adminsSid -Member kc9kci
$ciSid = "$((Get-LocalUser kc9kci).SID)"
$before = & $members
Write-Host "  Administrators before: $($before -join ', '); the built-in Administrator on: $($builtin.Enabled)"
New-Item -ItemType Directory -Force 'C:\kc9kci' | Out-Null
icacls.exe C:\kc9kci /grant '*S-1-1-0:(OI)(CI)F' | Out-Null
$cred = New-Object System.Management.Automation.PSCredential('kc9kci', (ConvertTo-SecureString 'Kc9k-ci-1!x' -AsPlainText -Force))
# AsCi runs a program as kc9kci, a new sign-in (with the groups it has
# now), and returns what it printed.
function AsCi([string]$file, [string[]]$arguments) {
    $o = "C:\kc9kci\out-$([guid]::NewGuid()).txt"
    try {
        Start-Process $file -ArgumentList $arguments -Credential $cred -LoadUserProfile -WorkingDirectory C:\kc9kci -RedirectStandardOutput $o -RedirectStandardError "$o.err" -WindowStyle Hidden -Wait -ErrorAction Stop
    } catch { Write-Host "  as kc9kci: $_" }
    $text = "$(Get-Content $o -Raw -ErrorAction SilentlyContinue)$(Get-Content "$o.err" -Raw -ErrorAction SilentlyContinue)"
    Write-Host "  as kc9kci: $file $arguments"
    Write-Host $text
    $text
}
K strict on | Out-Host
K start ci-block --for 3m --yes | Out-Host
$lockedAt = Get-Date
$during = & $members
for ($i = 0; $i -lt 15 -and ($during | Where-Object { $_ -notlike '*-500' }); $i++) { Start-Sleep -Seconds 2; $during = & $members }
Write-Host "  Administrators during strict mode: $($during -join ', ')"
Check 'strict mode: every account but the built-in Administrator leaves Administrators' { -not ($during | Where-Object { $_ -notlike '*-500' }) }
Check 'strict mode: the built-in Administrator is turned off' { -not (Get-LocalUser -Name $builtin.Name).Enabled }
$groups = AsCi "$env:SystemRoot\System32\whoami.exe" @('/groups')
Check "strict mode: an administrator's new sign-in has no Administrators group" { $groups -match 'S-1-5-' -and $groups -notmatch [regex]::Escape($adminsSid) }
$forwarded = AsCi $k @('block', 'info', 'ci-block')
Check 'strict mode: an account it took out still runs kc9k through the pipe' { $forwarded -match 'example\.com' }
$hosts = Join-Path $env:SystemRoot 'System32\drivers\etc\hosts'
AsCi "$env:SystemRoot\System32\cmd.exe" @('/c', "echo # kc9kci>>`"$hosts`"") | Out-Null
Check 'strict mode: an administrator taken out can not write the hosts file' { (Get-Content $hosts -Raw) -notmatch 'kc9kci' }
Check 'strict mode: the service still writes the hosts file (the block is in it)' { (Get-Content $hosts -Raw) -match 'example\.com' }
Add-LocalGroupMember -SID $adminsSid -Member kc9kci
$back = $true
for ($i = 0; $i -lt 15 -and $back; $i++) { Start-Sleep -Seconds 2; $back = (& $members) -contains $ciSid }
Check 'strict mode: an account put in Administrators during it is taken out within a cycle' { -not $back }

# Strict mode: virtual machines and people's own programs (W24, W25).
Copy-Item "$env:SystemRoot\System32\PING.EXE" 'C:\kc9kci\VirtualBoxVM.exe'
$vm = Start-Process 'C:\kc9kci\VirtualBoxVM.exe' -ArgumentList '-n', '120', '127.0.0.1' -WindowStyle Hidden -PassThru
# W24: a real WSL distribution where the workflow installed one.
$distro = (wsl.exe -l -q 2>$null | ForEach-Object { ($_ -replace "`0", '').Trim() } | Where-Object { $_ } | Select-Object -First 1)
$wsl = $null
if ($distro) { Write-Host "  WSL distribution: $distro"; $wsl = Start-Process wsl.exe -ArgumentList '-d', $distro, '-e', 'sleep', '300' -WindowStyle Hidden -PassThru }
Start-Sleep -Seconds 40
Check 'strict mode: a virtual machine program is closed' { $vm.HasExited }
if ($wsl) {
    Check "strict mode: a real WSL distribution's program is closed" { $wsl.HasExited }
    $again = Start-Process wsl.exe -ArgumentList '-d', $distro, '-e', 'sleep', '300' -WindowStyle Hidden -PassThru
    Check 'strict mode: WSL started again is closed within a cycle' { $again.WaitForExit(30000) }
} else { Write-Host '::warning::no WSL distribution on this runner: W24 left to the VM' }
Get-ChildItem 'HKLM:\SOFTWARE\Policies\Microsoft\Windows\Safer\CodeIdentifiers\0\Paths', 'HKLM:\SOFTWARE\Policies\Microsoft\Windows\Safer\CodeIdentifiers\262144\Paths' -ErrorAction SilentlyContinue |
    ForEach-Object { Write-Host "  SRP $(Split-Path (Split-Path $_.PSParentPath) -Leaf): $((Get-ItemProperty $_.PSPath).ItemData)" }
New-Item -ItemType Directory -Force "$env:USERPROFILE\Downloads" | Out-Null
Copy-Item "$env:SystemRoot\System32\PING.EXE" "$env:USERPROFILE\Downloads\kc9kping.exe" -Force
$started = $true
try { Start-Process "$env:USERPROFILE\Downloads\kc9kping.exe" -ArgumentList '-n', '1', '127.0.0.1' -WindowStyle Hidden -Wait -ErrorAction Stop } catch { Write-Host "  $_"; $started = $false }
Get-ItemProperty 'HKLM:\SOFTWARE\Policies\Microsoft\Windows\Safer\CodeIdentifiers' -ErrorAction SilentlyContinue | Out-Host
$fresh = & pwsh -NoProfile -Command "try { Start-Process '$env:USERPROFILE\Downloads\kc9kping.exe' -ArgumentList '-n','1','127.0.0.1' -WindowStyle Hidden -Wait -ErrorAction Stop; 'started' } catch { 'refused: ' + `$_ }"
Write-Host "  from a new process: $fresh"
cmd.exe /c "`"$env:USERPROFILE\Downloads\kc9kping.exe`" -n 1 127.0.0.1" | Out-Host
Write-Host "  from cmd: exit $LASTEXITCODE"
Write-Host "  from this (older) shell: started $started"
Check "strict mode: a program in your Downloads folder doesn't start from a new process or cmd (Software Restriction Policies)" { $fresh -like 'refused*' -and $LASTEXITCODE -ne 0 }
Check "strict mode: Docker's engine is stopped (where installed)" { -not (Get-Service docker -ErrorAction SilentlyContinue) -or (Get-Service docker).Status -ne 'Running' }

# Tamper protection "block time and date changes" during a lock (W60
# (2)): people lose the time rights, running programs too, so Windows
# refuses tzutil and Set-Date; Settings' Date & time page is hidden.
# Windows' time service (LOCAL SERVICE) keeps its right.
$explorerPolicy = 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\Explorer'
$pageBefore = (Get-ItemProperty $explorerPolicy -ErrorAction SilentlyContinue).SettingsPageVisibility
$timeRights = {
    $cfg = Join-Path $env:TEMP 'kc9k-rights.inf'
    secedit.exe /export /cfg $cfg /areas USER_RIGHTS | Out-Null
    $r = @{ SeTimeZonePrivilege = ''; SeSystemtimePrivilege = '' }
    foreach ($line in Get-Content $cfg) { if ($line -match '^(SeTimeZonePrivilege|SeSystemtimePrivilege)\s*=\s*(.*)$') { $r[$Matches[1]] = $Matches[2] } }
    $r
}
$people = '\*S-1-5-32-54[45]\b'
$rightsBefore = & $timeRights
Write-Host "  time rights before: $($rightsBefore | ConvertTo-Json -Compress)"
K tamper clock on | Out-Host
$during = & $timeRights
for ($i = 0; $i -lt 15 -and ($during.SeTimeZonePrivilege -match $people -or $during.SeSystemtimePrivilege -match $people); $i++) { Start-Sleep -Seconds 2; $during = & $timeRights }
Write-Host "  time rights during the lock: $($during | ConvertTo-Json -Compress)"
Check 'tamper clock: Users and Administrators lose the time rights during a lock' { $during.SeTimeZonePrivilege -notmatch $people -and $during.SeSystemtimePrivilege -notmatch $people }
Check "tamper clock: Windows' time service keeps its right" { $during.SeSystemtimePrivilege -match '\*S-1-5-19\b' }
Start-Sleep -Seconds 6
$priv = whoami.exe /priv | Out-String
Check 'tamper clock: a running program lost the time rights' { $priv -notmatch 'SeTimeZonePrivilege|SeSystemtimePrivilege' }
$tz = tzutil.exe /g
$other = if ($tz -eq 'UTC') { 'GMT Standard Time' } else { 'UTC' }
tzutil.exe /s $other 2>&1 | Out-Host
$tzRefused = $LASTEXITCODE -ne 0
$tzAfter = tzutil.exe /g
if ($tzAfter -ne $tz) { tzutil.exe /s $tz | Out-Null }
Check 'tamper clock: tzutil can not change the time zone' { $tzRefused -and $tzAfter -eq $tz }
$dateSet = $true
try { Set-Date -Adjust ([TimeSpan]::Zero) -ErrorAction Stop | Out-Null } catch { Write-Host "  $_"; $dateSet = $false }
Check 'tamper clock: Set-Date can not change the clock' { -not $dateSet }
Check "tamper clock: Settings' Date & time page is hidden" { (Get-ItemProperty $explorerPolicy -ErrorAction SilentlyContinue).SettingsPageVisibility -match 'dateandtime' }

# Tamper protection "block task managers" during a lock (W60 (8)):
# Windows' own Task Manager and Registry Editor policies for each
# signed-in person (this account's hive), put back after.
$userPolicy = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Policies\System'
$tmPolicy = { $p = Get-ItemProperty $userPolicy -ErrorAction SilentlyContinue; "$($p.DisableTaskMgr),$($p.DisableRegistryTools)" }
$tmBefore = & $tmPolicy
K tamper task-managers on | Out-Host
$tmDuring = & $tmPolicy
for ($i = 0; $i -lt 15 -and $tmDuring -ne '1,1'; $i++) { Start-Sleep -Seconds 2; $tmDuring = & $tmPolicy }
Write-Host "  task manager policies before: '$tmBefore', during the lock: '$tmDuring'"
Check "tamper task-managers: this person's DisableTaskMgr and DisableRegistryTools are 1 during a lock" { $tmDuring -eq '1,1' }
Set-ItemProperty $userPolicy -Name DisableTaskMgr -Value 0 -ErrorAction SilentlyContinue
$tmAgain = & $tmPolicy
for ($i = 0; $i -lt 15 -and $tmAgain -ne '1,1'; $i++) { Start-Sleep -Seconds 2; $tmAgain = & $tmPolicy }
Check 'tamper task-managers: a policy taken out during a lock is set again' { $tmAgain -eq '1,1' }

# Uninstall is refused while a block is locked.
K uninstall 2>&1 | Out-Host
Check 'uninstall is refused while locked' { $LASTEXITCODE -ne 0 -and (Get-Service kc9k -ErrorAction SilentlyContinue) }
$left = 190 - ((Get-Date) - $lockedAt).TotalSeconds
if ($left -gt 0) { Start-Sleep -Seconds ([int]$left) }
K stop ci-block | Out-Host
$after = & $members
for ($i = 0; $i -lt 30 -and ($before | Where-Object { $after -notcontains $_ }); $i++) { Start-Sleep -Seconds 2; $after = & $members }
Write-Host "  Administrators after: $($after -join ', ')"
Check 'after the lock every account strict mode took out is back in Administrators' { -not ($before | Where-Object { $after -notcontains $_ }) }
Check 'after the lock the built-in Administrator is as it was' { (Get-LocalUser -Name $builtin.Name).Enabled -eq $builtin.Enabled }
$after = & $timeRights
for ($i = 0; $i -lt 15 -and $after.SeTimeZonePrivilege -notmatch '\*S-1-5-32-545\b'; $i++) { Start-Sleep -Seconds 2; $after = & $timeRights }
Write-Host "  time rights after: $($after | ConvertTo-Json -Compress)"
$sameSids = { param($a, $b) ((($a -split ',') | ForEach-Object Trim | Sort-Object) -join ',') -eq ((($b -split ',') | ForEach-Object Trim | Sort-Object) -join ',') }
Check 'after the lock the time rights are as they were' { (& $sameSids $after.SeTimeZonePrivilege $rightsBefore.SeTimeZonePrivilege) -and (& $sameSids $after.SeSystemtimePrivilege $rightsBefore.SeSystemtimePrivilege) }
Check "after the lock Settings' page policy is as it was" { (Get-ItemProperty $explorerPolicy -ErrorAction SilentlyContinue).SettingsPageVisibility -eq $pageBefore }
$tmAfter = & $tmPolicy
for ($i = 0; $i -lt 15 -and $tmAfter -ne $tmBefore; $i++) { Start-Sleep -Seconds 2; $tmAfter = & $tmPolicy }
Check "after the lock this person's task manager policies are as they were" { $tmAfter -eq $tmBefore }
Check "after the lock KC9K's Software Restriction Policies rules are gone" { -not (Get-ChildItem 'HKLM:\SOFTWARE\Policies\Microsoft\Windows\Safer\CodeIdentifiers\0\Paths' -ErrorAction SilentlyContinue | Where-Object { $_.PSChildName -like '{4B43394B-*' }) }
$groups = AsCi "$env:SystemRoot\System32\whoami.exe" @('/groups')
Check "after the lock an administrator's new sign-in is in Administrators again" { $groups -match [regex]::Escape($adminsSid) }
net.exe user kc9kci /delete | Out-Null
K strict off | Out-Host
K tamper clock off | Out-Host
K tamper task-managers off | Out-Host
$out = K uninstall 2>&1 | Out-String
Write-Host $out
Check 'uninstall succeeds once nothing is locked' { $LASTEXITCODE -eq 0 -and $out -match 'program is removed' }
for ($i = 0; $i -lt 30 -and (Get-Service kc9k -ErrorAction SilentlyContinue); $i++) { Start-Sleep -Seconds 1 }
Check 'the service is gone' { -not (Get-Service kc9k -ErrorAction SilentlyContinue) }
for ($i = 0; $i -lt 60 -and (Test-Path $k); $i++) { Start-Sleep -Seconds 1 }
if (Test-Path $k) { Get-ChildItem -Recurse (Split-Path $k) | Select-Object FullName | Out-Host }
Check 'the program is gone' { -not (Test-Path $k) }
Check 'the data stays' { Test-Path $data }

if (Test-Path (Join-Path $data 'kc9k.log') -ErrorAction SilentlyContinue) { Write-Host '--- service log (as SYSTEM: not readable here)' }
if ($failures -gt 0) { Write-Host "$failures check(s) failed"; exit 1 }
Write-Host 'all checks passed'
