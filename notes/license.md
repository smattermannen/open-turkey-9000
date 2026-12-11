# License keys

- Covers: `internal/license/` (`license.go`, `publickey.go`), `cmd/kc9k-license/`, `cli/license.go`, gui-state's `license`/`license_keys`, the Windows GUI's Settings › About license row (`SettingsPage.cs` `EnterLicense`)
- SPEC: §4.17, principle 6, §6 2026-12-11, §7 "Paid extras"
- Connects to: [db-project](db-project.md) (the key is a plain setting, outside projects), [sync](sync.md) (never synced), [gui-windows](gui-windows.md)

## Keys

- Ed25519. 72 bytes: version 1, kind (`'L'` lifetime), serial (uint32),
  issued day (uint16, days since 1970), signature over
  `"kc9k-license-v1"` + those 8 bytes. Text: `KC9K-` + base32 (no
  padding) in groups of six (~120 characters, pasted, not typed).
  Reading forgives case, spaces, line breaks, dashes, the prefix.
- The program holds only the public key (`ownerPublicKey`,
  `publickey.go`; empty: every key refused with "can't check license
  keys"). `license.PublicKeyHex` is a variable for tests.
- `withdrawn` (`license.go`): serials of leaked keys, refused from the
  build listing them. No online activation (SPEC §6 2026-12-11).
- Unknown kinds are refused ("not a key"): a newer build's kinds need a
  newer program.

## Owner's tool (`cmd/kc9k-license`, never shipped)

- `go run ./cmd/kc9k-license keygen ~/kc9k-license.key`: once; writes the
  private seed (hex, 0600, never overwrites) and prints the public key
  for `publickey.go`. The private key never goes in the repository or CI.
- `go run ./cmd/kc9k-license issue ~/kc9k-license.key --from 1 --count 50`:
  `serial<TAB>key` lines; each key checked before printing; warns when
  the private key doesn't match `publickey.go`. Who got which serial is
  the owner's own record.

## CLI

- `kc9k license`: the license in words; `kc9k license activate [KEY]`
  (stdin without KEY, the GUI's way): checked, then kept in setting
  `license_key` (replaces the earlier; a refused key keeps the old).
  Re-checked at each read, so a withdrawn key says it "doesn't count".
- `licenseApplies` = Windows (§4.17); on Linux status says no key is
  needed and `activate` refuses, keeping nothing.
- Access-exempt (decides nothing about blocks). Not in projects or
  backups (they copy named settings), not cleared by Download all
  (`syncclear.go` prefixes).
- Paid extras: none yet (§7); nothing checks the license. When they come,
  a missing key only refuses switching an extra on, never switches off.

## Windows GUI

Settings › About: `License` (the CLI's words), and with `license_keys`
the `LicenseKey` box and `LicenseEnter` (key on stdin, box cleared after).
UI test `AboutEntersALicenseKey` (fake kc9k: stdin checked, not args).

Tests: `internal/license/license_test.go`, `cli/license_test.go`.
