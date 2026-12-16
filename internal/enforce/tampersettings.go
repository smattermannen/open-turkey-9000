// tampersettings.go — the tamper protection settings of §4.10 that change
// what the guard, the extension and the installer do (SPEC §4.10, decided
// 2026-11-21 By Opus):
//
//   - guest: guest browsing off in every browser and no guest session at
//     the desktop's login screen (off by default, like private);
//   - extension-stop: close browsers if the extension stops; on by default
//     (what KC9K always did). Off, browsers without it are closed only
//     while anything is locked (§3.4, R-LOCK-9), not for an active block;
//   - installer: while anything is locked, reinstalling or going back to an
//     older version is refused too (removal always is, R-LOCK-9); off by
//     default;
//   - inactive-tabs: background tabs are blocked at once; on by default.
//     Off, a tab open in the background is judged when it is switched to;
//   - embedded: a blocked site inside another page gets the block page; off
//     by default (owner 2026-12-16; on until then). Off, the extension
//     leaves frames alone (hosts and the firewall still block whole
//     domains).
package enforce

import (
	"log"
	"time"

	"github.com/smattermannen/kc9k/internal/db"
)

// The settings, stored "on"/"off".
const (
	SettingTamperGuest     = "tamper.guest"
	SettingExtensionStop   = "tamper.extension-stop"
	SettingTamperInstaller = "tamper.installer"
	SettingInactiveTabs    = "tamper.inactive-tabs"
	SettingEmbedded        = "tamper.embedded"
)

// tamperDefaultOn are the settings that were always on before they were
// settings: unset means on (principle 7: behaviour changes are settings,
// not new defaults).
var tamperDefaultOn = map[string]bool{SettingExtensionStop: true, SettingInactiveTabs: true}

// settingEmbeddedDefault marks that keepEmbeddedUnderLock ran once.
const settingEmbeddedDefault = "tamper.embedded-default-off"

// keepEmbeddedUnderLock runs once, after block embedded content became off
// by default (owner 2026-12-16): left unset while anything is locked, it
// was on and the lock keeps it so (turning it off is refused while
// anything is locked, R-LOCK-9), so it is written on.
func keepEmbeddedUnderLock(d *db.DB, now time.Time, trusted int64) {
	if v, err := d.GetSetting(settingEmbeddedDefault); err == nil && v == "done" {
		return
	}
	if v, err := d.GetSetting(SettingEmbedded); err != nil {
		return
	} else if v == "" {
		locked, err := AnyLock(d, now, trusted)
		if err != nil {
			return
		}
		if locked {
			if err := d.SetSetting(SettingEmbedded, "on"); err != nil {
				log.Printf("daemon: tamper embedded: %v", err)
				return
			}
		}
	}
	if err := d.SetSetting(settingEmbeddedDefault, "done"); err != nil {
		log.Printf("daemon: tamper embedded: %v", err)
	}
}

// TamperOn reports whether a tamper protection setting stored as on/off is
// on, its default when unset.
func TamperOn(d *db.DB, key string) bool {
	v, err := d.GetSetting(key)
	if err != nil {
		return tamperDefaultOn[key]
	}
	switch v {
	case "on":
		return true
	case "off":
		return false
	}
	return tamperDefaultOn[key]
}

// TamperDefaultOn reports whether a setting is on when never set.
func TamperDefaultOn(key string) bool { return tamperDefaultOn[key] }
