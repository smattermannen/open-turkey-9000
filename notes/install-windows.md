# Install on Windows (setup.exe and the MSI)

- Covers: `windows/setup/` (`Bundle.wxs`, `Kc9k.Setup.wixproj`, `test-setup.ps1`), `windows/installer/` (`Package.wxs`, `Kc9k.Installer.wixproj`, `Actions/` custom actions, `License.rtf`, `test-msi.ps1`, `MsiUi/` (FlaUI console tool), `sign.ps1`), the `installer` job of `.github/workflows/windows-gui.yml`, `.github/workflows/windows-release.yml`, `cli/version.go`
- SPEC: §4.11, §6 2026-12-11, R-LOCK-9, §4.10 (block the installer), §6 2026-11-21 (signing)
- Connects to: [windows](windows.md) (Core: `kc9k install`/`uninstall`, the service), [install](install.md) (Linux's guards), [gui-windows](gui-windows.md)

## Code

- WiX 6, one x64 per-machine `KillerChicken9000.msi`, `WixUI_Minimal`.
  Windows-only build: `dotnet build windows/installer -p:GuiDir=…
  -p:Kc9kExe=… -p:ActionsDll=… -p:Version=x.y.z`. UpgradeCode
  `fa22d6e5-b444-4953-a861-4aabffdf469d` fixed; new ProductCode per build.
- MSI owns `Program Files\KC9K\gui\` (with `setup\kc9k.exe`), Start menu
  entry; `kc9k install` the rest ([windows](windows.md)).
- Custom actions (`Actions/CustomActions.cs`, DTF, .NET Fx 4.7.2,
  SYSTEM): `RunKc9k` runs `"[optional|]path|arguments"`, stdin closed (a
  question = refusal); non-zero exit shows kc9k's words and rolls back
  (`MsiText.Escape`: "[" and "]" as `[\[]`/`[\]]` in one pass;
  `Kc9k.Tests` compiles it).
  `DetectSameOrNewer` sets `KC9K_GUARD` for same/newer installed version
  or repair.
- Sequence: `Kc9kGuard` (after `InstallInitialize`, if `KC9K_GUARD`):
  installed `kc9k.exe prepare-install` (refused while locked with block
  the installer on). `Kc9kInstall` (after
  `InstallFiles`): `gui\setup\kc9k.exe install`. `Kc9kUninstall` (after
  `RemoveFiles`, real removal only): `kc9k.exe uninstall`, refused while
  anything is locked; then `RemoveStartupLinks` (W57, as SYSTEM, errors
  only logged): each profile's (`ProfileList`) Startup `Killer Chicken
  9000.lnk`, the GUI's Open at sign-in (`test-msi.ps1` checks it goes).
  `MajorUpgrade` allows same/older (guard decides),
  removes the old after `afterInstallExecute`, so its uninstall never runs.
- Removal keeps `ProgramData\kc9k` and `%APPDATA%\kc9k\gui.json`. With a settings password, removal from Apps & features
  is refused (MSI can't type it): use `kc9k uninstall` as administrator.
- `KillerChicken9000-Setup.exe` (W61, `windows/setup/`): WiX Burn
  bundle (WixStdBA `rtfLicense`, `License.rtf`, no Options) whose chain
  is the MSI, so the MSI's guards and kc9k's words hold (an MSI error
  comes up in the bundle's message). UpgradeCode
  `97496182-a563-47bf-a624-d0fe71870efe`. The MSI's own Apps & features
  entry is hidden (MsiPackage not Visible); the bundle's entry removes it.
  `dotnet build windows/setup -p:MsiFile=… -p:Version=x.y.z`. Signing:
  `SignOutput` when sign.ps1's environment is set; the WiX targets
  `SignBundleEngine` then `SignBundle` call `sign.ps1` (Burn: engine
  first, then the whole).
- Version: `kc9k version` → `kc9k VERSION (os/arch)` (`-ldflags -X
  …/internal/cli.Version=1.2.3`, else "dev"; no access password). GUI:
  `-p:Version`, `-p:InformationalVersion`.
- Signing (owner's): `sign.ps1` signs both exes and the MSI when set,
  with signtool, one of two ways: a PFX (secrets `SIGNING_PFX_BASE64`/
  `SIGNING_PFX_PASSWORD`), or Azure Artifact Signing (secrets
  `AZURE_SIGNING_ENDPOINT`, `_ACCOUNT`, `_PROFILE` and the app
  registration's `AZURE_TENANT_ID`, `AZURE_CLIENT_ID`,
  `AZURE_CLIENT_SECRET`; Microsoft.Trusted.Signing.Client's dlib from
  nuget.org, timestamp.acs.microsoft.com), chosen when the account is set.
- Release (`windows-release.yml`): tag `v1.2.3` builds, signs, test-installs,
  publishes `KillerChicken9000-Setup-<v>.exe` and the MSI, each with `.sha256`
  (ProductVersion: numbers before `-`/`+`). `workflow_dispatch`: no publish.
  Testers' MSI: same run builds `kc9k.exe` with `-tags devmaster`
  (version `…-devmaster`) into `KillerChicken9000-<v>-devmaster.msi`,
  its own artifact, never attached to the release.
- CI (`installer` job, `test-msi.ps1 -A -B -Older -Newer`; builds 0.1.0
  ×2, 0.0.9, 0.2.0): full-UI install/removal via `MsiUi/` (presses
  Install/Yes/Next/Finish/OK, never Close); removal refused while locked;
  with block the installer on and a block locked: reinstall, older, repair
  refused; newer installs, block stays locked, one Apps & features entry;
  removal refused with kc9k's words. Signing checked with a throwaway
  self-signed certificate. Before it, `windows/setup/test-setup.ps1`:
  setup.exe (plain, then throwaway-signed) installs quietly, one Apps &
  features entry, removed by that entry's quiet command. Unchecked
  (win-vm): setup.exe's window by a person, a refusal's message in it.
