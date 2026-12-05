package blocker

// netcut_windows.go — monk mode's physical cut, which Windows doesn't
// have (SPEC §6 2026-12-05, later; ROADMAP W60 (3)): the WFP cut
// (firewall_windows.go) alone blocks the network (R-MONK-2). Wi-Fi and the
// wired adapters are left as they are; places see Wi-Fi through the
// Native Wifi API (enforce/wifi_windows.go).

// WifiRadio: monk mode never switches Wi-Fi here (known false).
func WifiRadio() (on, known bool) { return false, false }

// SetWifiRadio does nothing.
func SetWifiRadio(on bool) error { return nil }

// EthernetLinks: none switched here.
func EthernetLinks() map[string]bool { return nil }

// SetLink does nothing.
func SetLink(name string, up bool) error { return nil }
