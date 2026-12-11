package cli

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/smattermannen/kc9k/internal/license"
)

// licenseOn makes this test's computer one that needs a key (Windows,
// §4.17) and gives the program a public key of the test's own.
func licenseOn(t *testing.T) ed25519.PrivateKey {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	oldApplies, oldPub := licenseApplies, license.PublicKeyHex
	licenseApplies, license.PublicKeyHex = true, hex.EncodeToString(pub)
	t.Cleanup(func() { licenseApplies, license.PublicKeyHex = oldApplies, oldPub })
	return priv
}

// §4.17: a key is entered from standard input (the GUI's way) or as an
// argument, checked, kept, and said; gui-state carries the same words. A
// wrong key is refused and the kept one stays.
func TestLicenseActivate(t *testing.T) {
	notTerminal(t)
	d := testDB(t)
	priv := licenseOn(t)
	if out := capture(t, "license"); !strings.Contains(out, "No license key") {
		t.Errorf("no key: %q", out)
	}
	key := license.Issue(priv, license.Lifetime, 7, time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC))
	out := runWithStdin(t, "  "+strings.ToLower(key), "license", "activate")
	if !strings.Contains(out, "Lifetime license (key 7, issued 11 December 2026).") {
		t.Errorf("activate: %q", out)
	}
	if out := capture(t, "license"); out != "Lifetime license (key 7, issued 11 December 2026).\n" {
		t.Errorf("status: %q", out)
	}
	var state struct {
		License     string `json:"license"`
		LicenseKeys bool   `json:"license_keys"`
	}
	if err := json.Unmarshal([]byte(capture(t, "gui-state")), &state); err != nil {
		t.Fatal(err)
	}
	if state.License != "Lifetime license (key 7, issued 11 December 2026)." || !state.LicenseKeys {
		t.Errorf("gui-state: %+v", state)
	}

	_, other, _ := ed25519.GenerateKey(rand.Reader)
	if err := runCLI(t, "license", "activate", license.Issue(other, license.Lifetime, 8, time.Now())); err == nil || !strings.Contains(err.Error(), "not valid") {
		t.Errorf("someone else's key: %v", err)
	}
	if err := runCLI(t, "license", "activate", "nonsense"); err == nil || !strings.Contains(err.Error(), "not a Killer Chicken 9000 license key") {
		t.Errorf("nonsense: %v", err)
	}
	if v, _ := d.GetSetting(settingLicenseKey); !strings.EqualFold(v, key) {
		t.Errorf("a refused key replaced the kept one: %q", v)
	}
	mustRun(t, "license", "activate", license.Issue(priv, license.Lifetime, 9, time.Now()))
	if out := capture(t, "license"); !strings.Contains(out, "key 9") {
		t.Errorf("a second key replaces the first: %q", out)
	}

	// A build that no longer accepts the kept key (another public key: as a
	// withdrawn one) says so, rather than pretending there is none.
	license.PublicKeyHex = hex.EncodeToString(other.Public().(ed25519.PublicKey))
	if out := capture(t, "license"); !strings.Contains(out, "doesn't count") {
		t.Errorf("a key that no longer counts: %q", out)
	}
}

// §4.17: Linux needs no key; entering one says so and keeps nothing. The
// key is never asked an access password for, and never goes into a
// project (device-specific).
func TestLicenseLinuxAndProject(t *testing.T) {
	notTerminal(t)
	d := testDB(t)
	priv := licenseOn(t)
	key := license.Issue(priv, license.Lifetime, 1, time.Now())
	if err := runWith(t, 0, []string{"pass-one"}, "access", "set", "settings"); err != nil {
		t.Fatal(err)
	}
	if err := runWith(t, 0, []string{key}, "license", "activate"); err != nil {
		t.Fatalf("an access password was asked: %v", err)
	}
	out, err := captureStdout(func() error { return runWith(t, 1, []string{"pass-one"}, "project", "export") })
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToUpper(out), strings.ToUpper(key[5:20])) || strings.Contains(out, "license") {
		t.Error("the license key went into a backup")
	}

	licenseApplies = false
	if out := capture(t, "license"); !strings.Contains(out, "Linux needs no license key") {
		t.Errorf("Linux: %q", out)
	}
	_ = d.SetSetting(settingLicenseKey, "")
	if err := runCLI(t, "license", "activate", key); err == nil || !strings.Contains(err.Error(), "Linux needs no license key") {
		t.Errorf("Linux activate: %v", err)
	}
	if v, _ := d.GetSetting(settingLicenseKey); v != "" {
		t.Errorf("Linux kept a key: %q", v)
	}
}
