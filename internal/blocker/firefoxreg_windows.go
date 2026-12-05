package blocker

// firefoxreg_windows.go — the Firefox family's policies on Windows, by the
// registry alone (ROADMAP W26, W60 (5)): each reads
// HKLM\SOFTWARE\Policies\Mozilla\<its name>, Firefox's and LibreWolf's
// keys here; KC9K's policies.json (ProgramData) is mirrored into both as
// Firefox reads its Group Policy: objects as keys, lists as keys of values
// "1", "2"…, booleans and whole numbers as DWORDs, text as strings. No
// installation folder is written (a fork reading neither key is an
// unsupported browser). Only the policies KC9K wrote are taken out again
// (ProgramData\kc9k\firefox-registry.json lists them); others' stay. The
// earlier build's distribution\policies.json copies are removed.

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/smattermannen/kc9k/internal/platform"
	"golang.org/x/sys/windows/registry"
)

// firefoxRegKeys are the policy keys of Firefox and LibreWolf; a variable
// for tests.
var firefoxRegKeys = []string{`SOFTWARE\Policies\Mozilla\Firefox`, `SOFTWARE\Policies\Mozilla\LibreWolf`}

var firefoxRegOwnedPath = filepath.Join(platform.DataDir, "firefox-registry.json")

// mirrorFirefoxPolicy puts KC9K's policies.json (none: its policies out)
// into the registry.
func mirrorFirefoxPolicy() error {
	data, err := os.ReadFile(firefoxPolicyPath)
	if os.IsNotExist(err) {
		data, err = nil, nil
	}
	if err != nil {
		return err
	}
	removeOldFirefoxCopies()
	return syncFirefoxRegistry(data)
}

// syncFirefoxRegistry mirrors policies.json's content (nil: none) into the
// registry.
func syncFirefoxRegistry(policyJSON []byte) error {
	var owned []string
	if data, err := os.ReadFile(firefoxRegOwnedPath); err == nil {
		_ = json.Unmarshal(data, &owned)
	}
	policies, err := firefoxPolicies(policyJSON)
	if err != nil {
		return err
	}
	names := make([]string, 0, len(policies))
	for name := range policies {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, keyPath := range firefoxRegKeys {
		if err := syncFirefoxKey(keyPath, owned, names, policies); err != nil {
			return err
		}
	}
	if len(names) == 0 {
		if err := os.Remove(firefoxRegOwnedPath); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	data, _ := json.Marshal(names)
	return os.WriteFile(firefoxRegOwnedPath, data, 0o600)
}

// firefoxPolicies is policies.json's "policies" (nil document: none).
func firefoxPolicies(policyJSON []byte) (map[string]any, error) {
	if policyJSON == nil {
		return nil, nil
	}
	var root map[string]any
	if err := json.Unmarshal(policyJSON, &root); err != nil {
		return nil, err
	}
	policies, _ := root["policies"].(map[string]any)
	return policies, nil
}

func syncFirefoxKey(keyPath string, owned, names []string, policies map[string]any) error {
	if len(names) == 0 && len(owned) == 0 {
		return nil
	}
	k, _, err := registry.CreateKey(registry.LOCAL_MACHINE, keyPath, registry.ALL_ACCESS)
	if err != nil {
		return fmt.Errorf("policy key %s: %w", keyPath, err)
	}
	defer k.Close()
	for _, name := range owned {
		if _, keep := policies[name]; !keep {
			_ = k.DeleteValue(name)
			_ = deleteRegTree(k, name)
		}
	}
	for _, name := range names {
		if firefoxRegHas(k, name, policies[name]) {
			continue
		}
		_ = k.DeleteValue(name)
		_ = deleteRegTree(k, name)
		if err := writeFirefoxReg(k, name, policies[name]); err != nil {
			return fmt.Errorf("%s policy %s: %w", keyPath, name, err)
		}
	}
	return nil
}

// firefoxRegistryHas reports whether every key holds KC9K's policies.
func firefoxRegistryHas(policyJSON []byte) bool {
	policies, err := firefoxPolicies(policyJSON)
	if err != nil {
		return false
	}
	for _, keyPath := range firefoxRegKeys {
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, keyPath, registry.QUERY_VALUE|registry.ENUMERATE_SUB_KEYS)
		if err != nil {
			return len(policies) == 0
		}
		for name, v := range policies {
			if !firefoxRegHas(k, name, v) {
				k.Close()
				return false
			}
		}
		k.Close()
	}
	return true
}

// firefoxRegHas reports whether k holds v under name as writeFirefoxReg
// writes it (a list's extra entries count as a difference).
func firefoxRegHas(k registry.Key, name string, v any) bool {
	switch v := v.(type) {
	case bool:
		n, _, err := k.GetIntegerValue(name)
		return err == nil && (n == 1) == v && n <= 1
	case float64:
		if v == math.Trunc(v) && v >= 0 && v <= math.MaxUint32 {
			n, _, err := k.GetIntegerValue(name)
			return err == nil && n == uint64(v)
		}
		s, _, err := k.GetStringValue(name)
		return err == nil && s == strconv.FormatFloat(v, 'f', -1, 64)
	case string:
		s, _, err := k.GetStringValue(name)
		return err == nil && s == v
	case nil:
		return true
	case []any:
		sub, err := registry.OpenKey(k, name, registry.QUERY_VALUE|registry.ENUMERATE_SUB_KEYS)
		if err != nil {
			return false
		}
		defer sub.Close()
		if info, err := sub.Stat(); err != nil || int(info.ValueCount+info.SubKeyCount) != len(v) {
			return false
		}
		for i, e := range v {
			if !firefoxRegHas(sub, strconv.Itoa(i+1), e) {
				return false
			}
		}
		return true
	case map[string]any:
		sub, err := registry.OpenKey(k, name, registry.QUERY_VALUE|registry.ENUMERATE_SUB_KEYS)
		if err != nil {
			return false
		}
		defer sub.Close()
		for key, e := range v {
			if !firefoxRegHas(sub, key, e) {
				return false
			}
		}
		return true
	}
	return false
}

// oldFirefoxDirs are where the earlier build put policies.json copies.
var oldFirefoxDirs = func() []string {
	var out []string
	for _, base := range []string{programFilesDir(), programFilesX86Dir()} {
		for _, name := range []string{"Mozilla Firefox", "Firefox Developer Edition", "Firefox Nightly", "LibreWolf", "Waterfox", "Floorp", "Zen Browser"} {
			out = append(out, filepath.Join(base, name))
		}
	}
	users, _ := filepath.Glob(filepath.Join(os.Getenv("SystemDrive")+`\`, "Users", "*", "AppData", "Local", "Mozilla Firefox"))
	return append(out, users...)
}

// removeOldFirefoxCopies removes the earlier build's copies: a
// distribution\policies.json naming KC9K's extension.
func removeOldFirefoxCopies() {
	for _, dir := range oldFirefoxDirs() {
		path := filepath.Join(dir, "distribution", "policies.json")
		data, err := os.ReadFile(path)
		if err != nil || !strings.Contains(string(data), `"blocker@kc9k"`) {
			continue
		}
		if err := os.Remove(path); err != nil {
			continue
		}
		_ = os.Remove(filepath.Dir(path)) // only if empty
	}
}

// writeFirefoxReg writes one value as Firefox's Group Policy reader reads it.
func writeFirefoxReg(k registry.Key, name string, v any) error {
	switch v := v.(type) {
	case bool:
		n := uint32(0)
		if v {
			n = 1
		}
		return k.SetDWordValue(name, n)
	case float64:
		if v == math.Trunc(v) && v >= 0 && v <= math.MaxUint32 {
			return k.SetDWordValue(name, uint32(v))
		}
		return k.SetStringValue(name, strconv.FormatFloat(v, 'f', -1, 64))
	case string:
		return k.SetStringValue(name, v)
	case nil:
		return nil
	case []any:
		sub, _, err := registry.CreateKey(k, name, registry.ALL_ACCESS)
		if err != nil {
			return err
		}
		defer sub.Close()
		for i, e := range v {
			if err := writeFirefoxReg(sub, strconv.Itoa(i+1), e); err != nil {
				return err
			}
		}
		return nil
	case map[string]any:
		sub, _, err := registry.CreateKey(k, name, registry.ALL_ACCESS)
		if err != nil {
			return err
		}
		defer sub.Close()
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			if err := writeFirefoxReg(sub, key, v[key]); err != nil {
				return err
			}
		}
		return nil
	}
	return fmt.Errorf("value of type %T", v)
}

// distributionPolicyFiles: none on Windows, where the registry carries the
// policies.
func distributionPolicyFiles() []string { return nil }
