# W61 check on windows-latest (a disposable administrator's machine):
#   test-setup.ps1 -Setup KillerChicken9000-Setup.exe -Version 0.1.0 [-Thumbprint T]
# 1. setup.exe installs quietly: the service runs, kc9k.exe and the GUI are
#    in place, kc9k answers with the version, Apps & features has one
#    Killer Chicken 9000 entry (the bundle's; the MSI's is hidden).
# 2. Removing it through that entry's command takes the service and the
#    program away and leaves no entry.
# With -Thumbprint: setup.exe is signed by that certificate (the two-step
# Burn signing: engine, then bundle) and still runs.
param([string]$Setup, [string]$Version, [string]$Thumbprint)
$ErrorActionPreference = "Stop"
$failures = 0
function Check($ok, $what) {
    if ($ok) { Write-Host "ok   $what" } else { Write-Host "FAIL $what"; $script:failures++ }
}
$kc9k = Join-Path $env:ProgramFiles "KC9K\kc9k.exe"
$gui = Join-Path $env:ProgramFiles "KC9K\gui\kc9k-gui.exe"
$logs = Join-Path $env:RUNNER_TEMP "setup-logs"
New-Item -ItemType Directory -Force $logs | Out-Null
$name = [IO.Path]::GetFileNameWithoutExtension($Setup)
function Entries {
    $keys = "HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*",
        "HKLM:\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\*"
    return @(Get-ItemProperty $keys -ErrorAction SilentlyContinue |
        Where-Object { $_.DisplayName -eq "Killer Chicken 9000" -and $_.SystemComponent -ne 1 })
}

if ($Thumbprint) {
    $sig = Get-AuthenticodeSignature $Setup
    Check ($sig.SignerCertificate.Thumbprint -eq $Thumbprint) "setup.exe signed by the certificate ($($sig.Status))"
}

# 1. A quiet install.
$p = Start-Process $Setup -ArgumentList "/install /quiet /norestart /log `"$logs\$name-install.log`"" -Wait -PassThru
Check ($p.ExitCode -in 0, 3010) "setup.exe /install exits 0 (got $($p.ExitCode))"
Check (Test-Path $kc9k) "kc9k.exe in Program Files\KC9K"
Check (Test-Path $gui) "the GUI in Program Files\KC9K\gui"
$service = Get-Service kc9k -ErrorAction SilentlyContinue
Check ($service -and $service.Status -eq "Running") "the service runs"
$v = if (Test-Path $kc9k) { & $kc9k version | Out-String } else { "" }
Check ($v -match [regex]::Escape($Version)) "kc9k version says $Version ($($v.Trim()))"
$entries = Entries
Check ($entries.Count -eq 1) "one Apps & features entry (got $($entries.Count))"

# 2. Removal, with the command Apps & features runs (quietly).
$uninstall = if ($entries.Count -gt 0) { $entries[0].QuietUninstallString } else { "" }
Check ($uninstall -match "uninstall") "the entry has a quiet removal command"
if ($uninstall) {
    $exe, $rest = if ($uninstall.StartsWith('"')) { $uninstall.Substring(1) -split '"', 2 } else { $uninstall -split ' ', 2 }
    $p = Start-Process $exe -ArgumentList "$rest /norestart /log `"$logs\$name-remove.log`"" -Wait -PassThru
    Check ($p.ExitCode -in 0, 3010) "removal exits 0 (got $($p.ExitCode))"
}
# kc9k uninstall finishes after it exits (the service is deleted, then its
# own exe): wait for that, as test-msi.ps1 does.
$deadline = (Get-Date).AddSeconds(60)
while (((Get-Service kc9k -ErrorAction SilentlyContinue) -or (Test-Path $kc9k)) -and (Get-Date) -lt $deadline) { Start-Sleep -Seconds 2 }
Check (-not (Get-Service kc9k -ErrorAction SilentlyContinue)) "the service is gone"
Check (-not (Test-Path $kc9k)) "kc9k.exe is gone"
Check ((Entries).Count -eq 0) "no Apps & features entry left"

if ($failures -gt 0) {
    Get-ChildItem $logs -Filter "$name-*.log" | ForEach-Object { Write-Host "== $($_.Name)"; Get-Content $_.FullName -Tail 60 }
    Write-Host "$failures check(s) failed"
    exit 1
}
Write-Host "all setup.exe checks passed"
