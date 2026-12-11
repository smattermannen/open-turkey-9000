# Website

- Covers: `website/` (`index.html`, `privacy.html`, `style.css`, `icon.svg`)
- SPEC: §4.16, §4.17, §6 2026-12-11
- Connects to: [install-windows](install-windows.md) (setup.exe), [install](install.md) (`.deb`), [license](license.md), [browsers](browsers.md) (the Chrome Web Store listing's privacy policy URL)

## Code

- Static files, no build step, no requests to other hosts (system fonts,
  no scripts, no analytics), so the site itself sends nothing anywhere.
  Hosted on the owner's own host (not GitHub): upload the folder as it is.
- Downloads are relative: `downloads/KillerChicken9000-Setup.exe` (copy of
  the release's `KillerChicken9000-Setup-<v>.exe`) and
  `downloads/kc9k_amd64.deb` (the release's `.deb`), each with its
  `.sha256` beside it (the page says so).
- Contact address `beta@example.com` (index and privacy) is a stand-in
  until the owner gives theirs; replace every occurrence.
- `privacy.html` is the program's, extension's and site's policy; its URL
  is the one the Chrome Web Store listing asks for (`2.17`).
- Claims follow SPEC and the notes: Windows browsers (LibreWolf now,
  Chrome/Edge after `2.17`), strict mode = no administrators (§6
  2026-12-05 later), Safe Mode recovery, what leaves the computer
  (DNS, clock check, winget, account later). Changing one of those
  changes the page in the same commit.
- Checked with Playwright (Chromium) at 1280, 720 and 390 px, light and
  dark: no sideways scroll, no console errors.
- Not yet: KC9K account sign-in (§4.16, after `2.10` on Windows), Android
  download (§7), the paid extras' table (§7 "Paid extras").
