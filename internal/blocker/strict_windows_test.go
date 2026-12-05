package blocker

import (
	"strings"
	"testing"
)

// W60 (1): the earlier build's deny entries come out of a DACL as
// Windows prints it, in either form.
func TestStrictLegacyDeniesOut(t *testing.T) {
	cur := "D:(A;;CCLCSWRPWPDTLOCRRC;;;SY)(A;;CCDCLCSWRPWPDTLOCRSDRCWDWO;;;BA)"
	aces := strictDenies(serviceDenyMask, "")
	with := "D:" + strings.Join(aces, "") + cur[2:]
	if back := removeDenies(with, aces); canonicalSDDL(back) != canonicalSDDL(cur) {
		t.Errorf("not taken out: %s", back)
	}
	var canon string
	for _, a := range aces {
		canon += canonACE(a)
	}
	if back := removeDenies("D:"+canon+cur[2:], aces); canonicalSDDL(back) != canonicalSDDL(cur) {
		t.Errorf("printed form not taken out: %s", back)
	}
}

// W24: which processes strict mode closes as virtual machines.
func TestStrictVMProcesses(t *testing.T) {
	win := systemRoot()
	person := func(name, exe string) *winProc { return &winProc{Name: name, Exe: exe, UID: 1001} }
	cases := []struct {
		p    *winProc
		want bool
	}{
		{person("virtualboxvm", `C:\Program Files\Oracle\VirtualBox\VirtualBoxVM.exe`), true},
		{person("wsl", win+`\System32\wsl.exe`), true},
		{person("qemu-system-x86_64", `C:\qemu\qemu-system-x86_64.exe`), true},
		{person("bash", win+`\System32\bash.exe`), true},
		{person("bash", `C:\Program Files\Git\usr\bin\bash.exe`), false},
		{person("notepad", win+`\System32\notepad.exe`), false},
		{&winProc{Name: "vmwp", Exe: win + `\System32\vmwp.exe`, UID: -1, System: true}, true},
		{&winProc{Name: "dockerd", Exe: `C:\Program Files\Docker\dockerd.exe`, UID: -1, System: true}, false},
	}
	for _, c := range cases {
		if got := isVMProcess(c.p); got != c.want {
			t.Errorf("%s (%s): %v, want %v", c.p.Name, c.p.Exe, got, c.want)
		}
	}
}

// W25: a rule keeps its key name; another path or level gets another.
func TestSRPRuleNames(t *testing.T) {
	a := srpRuleName(srpRule{`C:\Users\me`, saferDisallow})
	if a != srpRuleName(srpRule{`c:\users\ME`, saferDisallow}) || !strings.HasPrefix(a, srpRulePrefix) || len(a) != 38 {
		t.Errorf("rule name %q", a)
	}
	if a == srpRuleName(srpRule{`C:\Users\me`, saferAllow}) || a == srpRuleName(srpRule{`C:\Users\you`, saferDisallow}) {
		t.Error("two rules share a name")
	}
	rules := srpRules([]string{`C:\Users\me\Games`})
	found := map[string]string{}
	for _, r := range rules {
		found[strings.ToLower(r.Path)] = r.Level
	}
	if found[`c:\users\me\games`] != saferAllow {
		t.Errorf("exempt folder not allowed: %v", found)
	}
	// W58: shortcuts open wherever they are; what they start is judged.
	if found["*.lnk"] != saferAllow || found["*.url"] != saferAllow {
		t.Errorf("shortcuts not unrestricted: %v", found)
	}
}
