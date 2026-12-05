package blocker

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// DesktopHotkey is one shortcut to put on the desktop.
type DesktopHotkey struct {
	ID      int
	Accel   string // GTK accelerator, e.g. <Primary><Alt>s
	Name    string // shown in Cinnamon's keyboard settings
	Command string
}

var modifierNames = map[string]string{
	"ctrl": "<Primary>", "control": "<Primary>", "primary": "<Primary>",
	"alt": "<Alt>", "shift": "<Shift>",
	"super": "<Super>", "win": "<Super>", "meta": "<Super>",
}

var keyName = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// namedKeys are the named keys by their lower-case spellings (a few
// common aliases too), each with its GTK name, so "return", "Enter" and
// "Return" are one key (W59: Windows took only GTK's exact spelling).
var namedKeys = func() map[string]string {
	m := map[string]string{
		"enter": "Return", "esc": "Escape", "del": "Delete", "ins": "Insert", "backspace": "BackSpace",
		"pageup": "Page_Up", "pgup": "Page_Up", "pagedown": "Page_Down", "pgdn": "Page_Down",
		"printscreen": "Print", "prtsc": "Print", "scrolllock": "Scroll_Lock", "dot": "period",
		"equals": "equal", "backquote": "grave", "quote": "apostrophe",
	}
	for _, n := range []string{"space", "Return", "Escape", "Tab", "BackSpace", "Home", "End", "Insert",
		"Delete", "Page_Up", "Page_Down", "Up", "Down", "Left", "Right", "Print", "Pause", "Scroll_Lock",
		"Menu", "comma", "period", "minus", "equal", "semicolon", "slash", "grave", "bracketleft",
		"backslash", "bracketright", "apostrophe", "KP_Multiply", "KP_Add", "KP_Subtract", "KP_Decimal",
		"KP_Divide", "KP_0", "KP_1", "KP_2", "KP_3", "KP_4", "KP_5", "KP_6", "KP_7", "KP_8", "KP_9"} {
		m[strings.ToLower(n)] = n
	}
	return m
}()

// platformKeyProblem says why this system can't have a key (its GTK
// name), nil when it can; nil itself where every key goes (Linux: GTK
// knows its own names). Windows sets it: a key it can't register is
// refused when the hotkey is added, not found later.
var platformKeyProblem func(key string) error

var functionKey = regexp.MustCompile(`^F([1-9]|1[0-9]|2[0-4])$`)

// ParseAccel turns "ctrl+alt+s" (or "Super+F9") into a GTK accelerator
// ("<Primary><Alt>s"). A key needs at least one modifier, except the
// function keys F1 to F24, so a hotkey doesn't swallow ordinary typing.
func ParseAccel(text string) (string, error) {
	parts := strings.Split(strings.TrimSpace(text), "+")
	if len(parts) == 0 || strings.TrimSpace(parts[len(parts)-1]) == "" {
		return "", fmt.Errorf("give keys like ctrl+alt+s or super+F9")
	}
	var mods []string
	seen := map[string]bool{}
	for _, p := range parts[:len(parts)-1] {
		m, ok := modifierNames[strings.ToLower(strings.TrimSpace(p))]
		if !ok {
			return "", fmt.Errorf("unknown modifier %q (use ctrl, alt, shift or super)", strings.TrimSpace(p))
		}
		if !seen[m] {
			seen[m] = true
			mods = append(mods, m)
		}
	}
	sort.SliceStable(mods, func(i, j int) bool { return modifierOrder(mods[i]) < modifierOrder(mods[j]) })
	key := strings.TrimSpace(parts[len(parts)-1])
	if !keyName.MatchString(key) {
		return "", fmt.Errorf("invalid key %q", key)
	}
	if len(key) == 1 {
		key = strings.ToLower(key)
	} else if upper := strings.ToUpper(key); functionKey.MatchString(upper) {
		key = upper
	} else if named, ok := namedKeys[strings.ToLower(key)]; ok {
		key = named
	}
	if platformKeyProblem != nil {
		if err := platformKeyProblem(key); err != nil {
			return "", err
		}
	}
	if len(mods) == 0 && !functionKey.MatchString(key) {
		return "", fmt.Errorf("a hotkey needs ctrl, alt, shift or super (only F1 to F24 work alone)")
	}
	return strings.Join(mods, "") + key, nil
}

func modifierOrder(m string) int {
	return strings.Index("<Primary><Alt><Shift><Super>", m)
}
