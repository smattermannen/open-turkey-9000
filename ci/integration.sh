#!/bin/bash
# Exercises the installed program on a disposable machine. It changes the
# clock, the firewall and /etc/hosts, so never run it on a computer you use.
set -uo pipefail

failures=0
# A command that waits (a prompt, a lock) fails after 120 s instead of
# hanging the job; each check says what it runs first, so a hang is named.
# timeout runs a program, not the shell builtin `command`: the wrapper's path
# is looked up once and exported with the function, for `bash -c` checks.
KC9K_BIN=$(command -v kc9k) || { echo "::error::kc9k is not installed"; exit 1; }
export KC9K_BIN
kc9k() { timeout 120 "$KC9K_BIN" "$@"; }
export -f kc9k
# A program of our own for the app checks: /bin/sleep may be the uutils
# multicall binary (Ubuntu 25.10 and on), which refuses to run under another
# name ("unknown program"), so a copy of it never runs and every "is killed"
# check would pass without proving anything. Built before strict mode makes
# /tmp noexec.
sleeper=$(mktemp -d)
cat > "$sleeper/main.go" <<'GO'
package main

import (
	"os"
	"strconv"
	"time"
)

func main() {
	seconds := 0.0
	if len(os.Args) > 1 {
		seconds, _ = strconv.ParseFloat(os.Args[1], 64)
	}
	time.Sleep(time.Duration(seconds * float64(time.Second)))
}
GO
(cd "$sleeper" && CGO_ENABLED=0 go build -o sleep main.go) || { echo "::error::can't build the sleeper"; exit 1; }
SLEEPER=$sleeper/sleep
"$SLEEPER" 0 || { echo "::error::the sleeper doesn't run"; exit 1; }
check() {
    local name=$1
    shift
    echo "RUN: $name"
    if "$@"; then
        echo "PASS: $name"
    else
        echo "::error::FAIL: $name"
        failures=$((failures + 1))
    fi
}
fails() { ! "$@"; }
ot() { kc9k "$@"; }
# within SECS CMD...: CMD succeeds within SECS seconds (the daemon's cycle
# is 5 s; the firewall is filled only there).
within() {
    local end=$((SECONDS + $1))
    shift
    until "$@"; do
        [ $SECONDS -ge $end ] && return 1
        sleep 1
    done
}
# The firewall: KC9K's own nftables table where nft is installed, else the
# KC9K chain jumped to from OUTPUT (blocker.applyAddresses).
if sudo sh -c 'command -v nft' >/dev/null; then
    firewall_on() { sudo nft list table inet kc9k >/dev/null 2>&1; }
    firewall_cut() { sudo nft delete table inet kc9k; }
else
    firewall_on() { sudo iptables -C OUTPUT -j KC9K 2>/dev/null; }
    firewall_cut() { sudo iptables -D OUTPUT -j KC9K; }
fi

check "sudo rule limited to group sudo" sudo grep -q '^%sudo ALL' /etc/sudoers.d/kc9k
check "daemon is running" systemctl is-active --quiet kc9k

# GitHub's runner runs from its user's home (/home/runner/...): strict mode
# closes a person's programs running from /home (CloseNoexecPrograms), the
# runner too, and the job is lost. Its folders are exempt, as a person's
# own tools would be.
if [ -n "${GITHUB_ACTIONS:-}" ]; then
    echo "::notice::programs of $(id -un): $(for p in $(pgrep -u "$(id -u)"); do readlink "/proc/$p/exe"; done 2>/dev/null | sort -u | tr '\n' ' ')"
    for pid in $(pgrep -u "$(id -u)"); do
        exe=$(readlink "/proc/$pid/exe" 2>/dev/null) || continue
        case "$exe" in /home/* | /tmp/* | /var/tmp/* | /dev/shm/*) ;; *) continue ;; esac
        dir=$(dirname "$exe")
        [ "$(basename "$dir")" = bin ] && dir=$(dirname "$dir")
        echo "$dir"
    done | sort -u | while read -r dir; do
        echo "::notice::strict mode exempt folder (the runner's): $dir"
        kc9k strict exempt add "$dir" || echo "::error::can't exempt $dir"
    done
fi

ot block create strictblock
ot block add strictblock example.dev
ot strict on --for 90s --yes # its own lock: else it turns off any time
started=$(date +%s)
ot start strictblock --for 90s --yes
echo "::notice::start took $(($(date +%s) - started))s"
for _ in $(seq 1 30); do sudo -n true 2>/dev/null || break; sleep 1; done
check "strict mode denies sudo" fails sudo -n true
cp "$SLEEPER" /tmp/otportable
chmod +x /tmp/otportable
check "portable programs can't start" fails /tmp/otportable 0
check "kc9k still works in strict mode" kc9k status
check "strict mode can't be turned off" fails kc9k strict off
for _ in $(seq 1 120); do sudo -n true 2>/dev/null && break; sleep 1; done
check "sudo returns after the lock" sudo -n true
check "portable programs start again" /tmp/otportable 0
check "strict mode turns off" kc9k strict off
ot stop strictblock

ot block create sites
ot block add-site sites example.com
ot start sites
check "hosts entry" grep -q 'example.com' /etc/hosts
check "firewall" within 15 firewall_on
check "browser policy" sudo test -f /etc/opt/chrome/policies/managed/kc9k.json
check "chrome extension policy" sudo grep -q force_installed /etc/opt/chrome/policies/managed/kc9k-setup.json
check "chrome update manifest" sh -c 'curl -fs http://127.0.0.1:47613/chrome/update.xml | grep -q codebase'

firewall_cut
check "daemon restores the firewall" within 15 firewall_on

sudo sed -i '/example.com/d' /etc/hosts
sleep 8
check "daemon restores hosts entry" grep -q 'example.com' /etc/hosts

check "gui-state is JSON" bash -c 'kc9k gui-state | python3 -m json.tool >/dev/null'
check "import cannot read root files" fails kc9k block import /etc/shadow

ot stop sites
sleep 8
check "stop clears hosts" fails grep -q 'example.com' /etc/hosts

cp "$SLEEPER" /tmp/otsleep
ot block create apps
ot block add-app apps otsleep
ot start apps
/tmp/otsleep 60 &
pid=$!
# The daemon's cycle kills it (5 s); a fixed wait raced it once.
alive() { kill -0 "$1" 2>/dev/null; }
check "blocked app is killed" within 20 fails alive "$pid"
alive "$pid" && ps -o pid,ppid,user,stat,comm,args -p "$pid" # what wasn't killed
ot stop apps

ot tamper clock on
ot block create locked
ot block add-site locked example.org
ot start locked --for 1m --yes
check "time lock refuses stop" fails kc9k stop locked
sudo systemctl stop systemd-timesyncd 2>/dev/null
sudo date -s "@$(($(date +%s) + 7200))" >/dev/null
check "time lock ignores a clock moved forward" fails kc9k stop locked
sudo date -s "@$(($(date +%s) - 7200))" >/dev/null
sleep 65
check "time lock ends after real time" kc9k stop locked

ot block create daily
ot block add-site daily example.net
ot quota set daily 2m
# An allowance without a session limit opens by itself (§3.6): its apps
# and sites aren't cut off the moment it is set.
check "an allowance opens by itself" fails grep -q 'example.net' /etc/hosts
ot quota end daily
check "ending the session turns the block on" grep -q 'example.net' /etc/hosts
ot quota start daily --for 15s
check "session opens the block" fails grep -q 'example.net' /etc/hosts
sleep 25
check "block returns after the session" grep -q 'example.net' /etc/hosts
# Allowance counts only use (R-BREAK-1): nothing blocked was in front with
# input here (no desktop), so the session spent nothing.
check "an unused session spends no allowance (R-BREAK-1)" bash -c 'kc9k gui-state | python3 -c "import json,sys; b=[x for x in json.load(sys.stdin)[\"blocks\"] if x[\"name\"]==\"daily\"][0]; sys.exit(0 if b[\"quota_used\"] == 0 and not b[\"quota_open\"] else 1)"'
ot quota set daily 10m
check "a raise on an unlocked block applies at once (R-LOCK-10)" bash -c 'kc9k gui-state | python3 -c "import json,sys; b=[x for x in json.load(sys.stdin)[\"blocks\"] if x[\"name\"]==\"daily\"][0]; sys.exit(0 if b[\"quota_limit\"]==600 else 1)"'

ot block create race
ot block add-site race example.edu
ot quota set race 10m
ot quota end race
for i in 1 2 3 4 5 6 7 8 9 10 11 12; do
    ot quota start race
    sleep 1.7
    check "session $i survives a daemon cycle" fails grep -q 'example.edu' /etc/hosts
    ot quota end race
    sleep 1.7
    check "block $i stays on" grep -q 'example.edu' /etc/hosts
done

ot block create lists
ot block add lists reddit.com 'reddit.com/r/funny' '*.zzz' example.info
ot block add-exception lists reddit.com/r/programming
# Patterns reach the policy only while embedded content is blocked (§4.10 tamper protection).
ot tamper embedded on
ot start lists
CR=/etc/opt/chrome/policies/managed/kc9k.json
check "exception reaches Chromium" sudo grep -q 'reddit.com/r/programming' "$CR"
check "wildcard reaches Chromium" sudo grep -q '"zzz"' "$CR"
check "excepted domain leaves hosts" fails grep -q ' reddit.com' /etc/hosts
check "other domain stays in hosts" grep -q 'example.info' /etc/hosts
check "blocked export" bash -c 'kc9k block export-list lists blocked | grep -qx "\*.zzz"'
check "exceptions export" bash -c 'kc9k block export-list lists exceptions | grep -qx reddit.com/r/programming'
printf 'a.example.com\n# comment\nb.example.com/path\n' > /tmp/blocked.txt
printf 'c.example.com\n' > /tmp/exceptions.txt
ot block create lists2
check "import blocked" kc9k block import-list lists2 blocked /tmp/blocked.txt
check "import exceptions" kc9k block import-list lists2 exceptions /tmp/exceptions.txt
check "imports stay separate" bash -c '[ "$(kc9k block export-list lists2 blocked | wc -l)" = 2 ] && kc9k block export-list lists2 exceptions | grep -qx c.example.com && ! kc9k block export-list lists2 exceptions | grep -q a.example.com'
ot start lists --for 1h --yes
check "exception refused while locked" fails kc9k block add-exception lists example.info
check "removing an exception stays allowed" kc9k block remove-exception lists reddit.com/r/programming

ot block create pw
ot block add pw example.pw
echo hemligt | ot start pw --password-stdin --yes
check "password lock refuses stop" fails kc9k stop pw
check "wrong password refused" fails bash -c 'echo fel | kc9k unlock pw'
check "right password unlocks" bash -c 'echo hemligt | kc9k unlock pw'

ot block create rs
ot block add rs example.rs
ot start rs --restart --yes
check "restart lock refuses stop" fails kc9k stop rs

ot block create dl
ot block add dl example.dl
ot start dl --delay 1m --yes
check "delay lock refuses stop" fails kc9k stop dl
ot unlock dl </dev/null
check "the delay keeps the block locked" fails kc9k stop dl
check "delay keeps the block on" grep -q 'example.dl' /etc/hosts
sleep 65
check "stop works after the delay" kc9k stop dl
check "stop ends the block" within 10 fails grep -q 'example.dl' /etc/hosts

mkdir -p /tmp/otdir
cp "$SLEEPER" /tmp/otdir/anything
ot block create folder
check "system folder refused" fails kc9k block add-app folder /usr/bin/
ot block add-app folder /tmp/otdir/
ot start folder
/tmp/otdir/anything 60 &
pid=$!
check "program in a blocked folder is killed" within 20 fails alive "$pid"

ot block duplicate folder folder2
check "duplicate copies lists" bash -c 'kc9k block info folder2 | grep -q otdir'
ot block rename folder2 folder3
check "rename works" bash -c 'kc9k block info folder3 | grep -q otdir'

ot block create pm
ot block add pm example.pm
ot pomodoro set pm 10s 30s
ot start pm
sleep 18
check "Pomodoro break opens the block" fails grep -q 'example.pm' /etc/hosts
sleep 29
check "Pomodoro work blocks again" grep -q 'example.pm' /etc/hosts
ot pomodoro off pm

echo secret1 | ot password set
ot block create pwtest
ot block add pwtest example.pw
check "plain start needs no settings password" kc9k start pwtest </dev/null
check "stop needs the settings password" fails kc9k stop pwtest </dev/null
check "wrong settings password refused" fails bash -c 'echo wrong | kc9k stop pwtest'
check "a lock needs no settings password" bash -c "echo lockpw | kc9k start pwtest --password-stdin --yes"
check "unlock takes both passwords" bash -c "printf 'secret1\nlockpw\n' | kc9k unlock pwtest"
check "loosening an edit needs it" fails kc9k block remove-site pwtest example.pw </dev/null
check "status shows the settings password" bash -c 'kc9k status | grep -q "Settings password: on"'
echo secret1 | ot password remove

later=$(date -d '+6 hours' +%H:%M); laterend=$(date -d '+6 hours 30 minutes' +%H:%M)
if [ "$later" \< "$laterend" ]; then
    check "freeze schedule needs confirmation" fails kc9k freeze schedule add --from "$later" --to "$laterend"
    ot freeze schedule add --days daily --from "$later" --to "$laterend" --mode logout --yes
    check "freeze schedule listed" bash -c 'kc9k freeze schedule list | grep -q logout'
    check "a far-off freeze schedule can be removed" kc9k freeze schedule remove 1
fi
soon=$(date -d '+1 hour' +%H:%M); soonend=$(date -d '+1 hour 30 minutes' +%H:%M)
if [ "$soon" \< "$soonend" ]; then
    ot freeze schedule add --days daily --from "$soon" --to "$soonend" --lock-lead 2h --yes
    check "a freeze schedule within its lock's lead time can't be removed" fails kc9k freeze schedule remove 1
    check "uninstall refused before a scheduled freeze" fails sudo kc9k-bin prepare-uninstall
fi

check "unknown freeze mode rejected" fails kc9k freeze --for 1m --mode nap --yes
check "short freeze rejected" fails kc9k freeze --for 10s --yes
check "freeze needs confirmation" fails kc9k freeze --for 1m
ot freeze --for 2m --yes
check "freeze recorded" bash -c 'kc9k gui-state | python3 -c "import json,sys; sys.exit(0 if json.load(sys.stdin)[\"freeze_seconds\"] > 0 else 1)"'
check "uninstall refused during freeze" fails sudo kc9k-bin prepare-uninstall

echo "Failures: $failures"
exit "$failures"
