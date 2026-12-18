"""GUI smoke test for the block list (§4.2, owner 2026-12-18): the Blocks
page opens on one row per block with its name, a line of what differs from
a plain block, and an on/off switch, or Locked in its place while locked;
the switch starts (without locks) and stops the block; the name opens the
block; Blocks in the sidebar comes back to the list. Clicks the real
widgets. Builds kc9k into a scratch folder, a wrapper with KC9K_DB =
scratch file, loads gui/kc9k-gui.py as a module with CLI replaced, another
application ID, never shows the main window. Needs an X display; run as a
normal user.

    xvfb-run -a python3 ci/gui_cards_smoke.py
"""
import importlib.util, json, os, subprocess, tempfile, time
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
S = tempfile.mkdtemp(prefix="kc9k-gui-")
W = os.path.join(S, "kc9k")
subprocess.run(["go", "build", "-o", os.path.join(S, "kc9k-bin"), "./cmd/kc9k"], cwd=ROOT, check=True,
               env=dict(os.environ, CGO_ENABLED="0", PATH="/usr/local/go/bin:" + os.environ["PATH"]))
with open(W, "w") as f:
    f.write(f'#!/bin/sh\nKC9K_DB={S}/t.db exec {S}/kc9k-bin "$@"\n')
os.chmod(W, 0o755)
os.environ["XDG_CONFIG_HOME"] = os.path.join(S, "config")


def cli(*a):
    return subprocess.run([W, *a], capture_output=True, text=True)


for a in (["block", "create", "plain"], ["block", "add", "plain", "reddit.com"],
          ["block", "create", "work"], ["block", "add", "work", "youtube.com"],
          ["schedule", "add", "work", "--days", "weekdays", "--from", "09:00", "--to", "17:00"],
          ["break", "reward", "work", "10m", "--per", "1h"],
          ["block", "create", "night"], ["block", "add", "night", "netflix.com"]):
    r = cli(*a); assert r.returncode == 0, (a, r.stderr)

spec = importlib.util.spec_from_file_location("gui", os.path.join(ROOT, "gui", "kc9k-gui.py"))
gui = importlib.util.module_from_spec(spec); spec.loader.exec_module(gui)
gui.CLI = W
from gi.repository import Gtk, GLib  # noqa: E402
app = gui.App(); app.set_application_id("io.test.kc9kcardssmoke"); app.register(None)
win = gui.Window(app)
win.extension_asked = True
fails, msgs, dialogs = [], [], []
win.message = lambda text, *a, **k: msgs.append(text)


def check(ok, what):
    print(("ok   " if ok else "FAIL ") + what)
    ok or fails.append(what)


def pump(cond, secs=30):
    end = time.time() + secs
    while time.time() < end and not cond():
        GLib.MainContext.default().iteration(False); time.sleep(0.01)
    assert cond(), "timeout"


def settle():
    pump(lambda: win.get_sensitive() and not win.busy)
    for _ in range(40):
        GLib.MainContext.default().iteration(False); time.sleep(0.005)
    win.state = None; win.state_json = None; win.refresh(); pump(lambda: win.state is not None)
    for _ in range(20):
        GLib.MainContext.default().iteration(False); time.sleep(0.005)


def widgets(root):
    out = [root]
    if isinstance(root, Gtk.Container):
        for child in root.get_children():
            out += widgets(child)
    return out


def cards():
    """{name: (card, texts, buttons by text)} from the page as it is."""
    out = {}
    for c in win.block_cards.get_children():
        texts = [w.get_text() for w in widgets(c) if isinstance(w, Gtk.Label)]
        buttons = {}
        for b in (w for w in widgets(c) if isinstance(w, Gtk.Button)):
            label = b.get_label() or " ".join(w.get_text() for w in widgets(b) if isinstance(w, Gtk.Label))
            buttons[label] = b
        name = next((b.get_label() for b in (w for w in widgets(c) if isinstance(w, Gtk.Button))
                     if b.get_style_context().has_class("kc9k-card-name")), None)
        if name:
            out[name] = (c, texts, buttons)
    return out


def active(name):
    return next(b for b in json.loads(cli("gui-state").stdout)["blocks"] if b["name"] == name)["active"]


real_run = Gtk.Dialog.run
Gtk.Dialog.run = lambda d: (dialogs.append(d.get_title() or type(d).__name__), Gtk.ResponseType.CANCEL)[1]
win.get_child().show_all()  # as the app shows it (a stack only switches to shown pages); the window stays hidden
settle()
check(win.blocks_stack.get_visible_child_name() == "cards", "the Blocks page opens on the list")
shown = cards()
check(sorted(shown) == ["night", "plain", "work"], "a row per block: %s" % sorted(shown))
texts = shown["work"][1]
# SPEC §4.2 (owner 2026-12-18): one line of what differs from a plain block;
# nothing when plain.
check(any("Breaks: 10 min every hour" in t for t in texts), "its breaks: %s" % texts)
check(shown["plain"][1] == ["plain"] or shown["plain"][1] == [], "a plain block shows only its name: %s" % shown["plain"][1])

# The switch starts and stops a block.
win.card_switches["plain"].set_active(True); settle()
check(active("plain"), "switched on")
win.card_switches["plain"].set_active(False); settle()
check(not active("plain"), "switched off")

# Locked: Locked in the switch's place; it can't be stopped from the list.
r = cli("start", "night", "--for", "1h", "--yes"); assert r.returncode == 0, r.stderr
settle()
shown = cards()
check("Locked" in shown["night"][1] and "night" not in win.card_switches,
      "a locked block shows Locked, no switch: %s" % shown["night"][1])

# The name opens the block.
cards()["plain"][2]["plain"].clicked(); settle()
check(win.selected == "plain" and win.blocks_stack.get_visible_child_name() == "detail", "the name opens the block")
win.nav.emit("row-activated", win.nav_rows["blocks"]); settle()
check(win.blocks_stack.get_visible_child_name() == "cards", "Blocks in the sidebar comes back to the list")
Gtk.Dialog.run = real_run

# §4.2 (owner 2026-11-17, later): nothing on a card but its parts (no ⋯
# menu); deleting an opened block comes back to the list, never to another
# block; a refused delete leaves it open.
check(not any(isinstance(w, Gtk.MenuButton) for w in widgets(win.block_cards)), "the cards have no ⋯ menu")
r = cli("block", "create", "gone"); assert r.returncode == 0, r.stderr
settle()
win.confirm = lambda *a, **k: True
win.open_block("gone"); settle()
win.delete_block(None); settle()
check("gone" not in win.blocks and win.blocks_stack.get_visible_child_name() == "cards" and win.selected != "plain",
      "deleted, the page comes back to the block list: %s %s" % (win.blocks_stack.get_visible_child_name(), win.selected))
win.open_block("night"); settle()
msgs.clear()
win.delete_block(None); settle()
check("night" in win.blocks and win.blocks_stack.get_visible_child_name() == "detail" and win.selected == "night",
      "refused (it is locked), the block stays open: %s" % msgs)

# D1 (owner 2026-11-20): the bar from "← All blocks" to the Start/Stop row
# stays put; only the tabs scroll.
def inside(widget, ancestor):
    while widget is not None:
        if widget is ancestor:
            return True
        widget = widget.get_parent()
    return False


win.open_block("plain"); settle()
check(inside(win.block_tabs, win.detail_scroll), "the tabs scroll")
check(not any(inside(w, win.detail_scroll) for w in (win.title_label, win.draft_bar, win.start_button, win.more_menu[0])),
      "the top bar (title, Save edits, Start, ⋯) stays outside the scrolled part")
check(not isinstance(win.detail.get_parent(), Gtk.Viewport), "the page itself does not scroll")
# SPEC §4 Layout (owner 2026-12-18): the block view's tabs.
tabs = [win.block_tabs.get_tab_label_text(win.block_tabs.get_nth_page(n)) for n in range(win.block_tabs.get_n_pages())]
check(tabs == ["Websites", "Apps", "Schedule", "Breaks", "Protection"], "the block's tabs: %s" % tabs)
win.open_block("plain", "Breaks & allowance"); settle()
check(win.shown_tab() == "Breaks", "Breaks & allowance opens the Breaks tab: %s" % win.shown_tab())

# D2 (owner 2026-11-20): Start runs at once, no lock dialog; then it is Add locks….
cli("stop", "plain"); settle()
win.open_block("plain"); settle()
check(win.start_button.get_label() == "Start", "an off block's button is Start: %s" % win.start_button.get_label())
dialogs.clear()
real_run, Gtk.Dialog.run = Gtk.Dialog.run, lambda d: (dialogs.append(d.get_title()), Gtk.ResponseType.CANCEL)[1]
win.start_button.clicked(); settle()
Gtk.Dialog.run = real_run
check(not dialogs and win.blocks["plain"]["active"], "Start starts it at once, no dialog: %s" % dialogs)
check(win.start_button.get_label() == "Add locks…", "once on: Add locks…")
check(not win.blocks["plain"].get("held"), "started without locks")

# A6, R-LOCK-6/7/12: locks added to a running block, in the order given;
# the row names them in the unlock order, the pills follow the unlock
# order, and a timer lock added behind them says it counts from then.
for a in (["block", "create", "layers"], ["block", "add", "layers", "example.org"], ["start", "layers"]):
    r = cli(*a); assert r.returncode == 0, (a, r.stderr)
r = subprocess.run([W, "start", "layers", "--password-stdin", "--yes"], input="pw\n", capture_output=True, text=True)
assert r.returncode == 0, r.stderr
r = cli("start", "layers", "--lock", "--lock-chars", "5", "--yes"); assert r.returncode == 0, r.stderr
settle()
check("Password lock · Text lock" in cards()["layers"][1],
      "the row names its locks in the unlock order: %s" % cards()["layers"][1])
pills = [t for t, kind in gui.pills_of(win.blocks["layers"]) if kind == "locked"]
check(pills == ["Password lock", "Text lock"], "pills in the unlock order: %s" % pills)
lines = []
win.lock_dialog = lambda *a, **k: ([(["--for", "3m"], "timer lock for 3 minutes (it can't be stopped until then)")], [], "")
win.confirm_lock = lambda locks, *a, **k: (lines.extend(locks), True)[1]
win.selected = "layers"; win.add_locks(None); settle()
check(lines and "counting from when the locks before it are unlocked" in lines[0],
      "behind other locks, a timer lock counts from their unlocking: %s" % lines)
layers = next(b for b in json.loads(cli("gui-state").stdout)["blocks"] if b["name"] == "layers")
order = layers.get("lock_order")
check(order == ["password", "text", "timer"], "added last: %s" % order)
summary = gui.words(layers, "summary")
check("unlock order: password lock → text lock → timer lock" in summary, "the unlock order named: %s" % summary)
waits = gui.waiting_words([(["--for", "1h"], "timer lock for 1 hour (x)"), (["--restart"], "restart lock, until the computer restarts"),
                           (["--password-stdin"], "password lock"), (["--restart"], "restart lock, until the computer restarts")])
check(waits[0][1] == "timer lock for 1 hour (x)" and waits[1][1].endswith("until the computer restarts")
      and "after the locks before it" in waits[3][1],
      "only behind a lock other than a timer lock: %s" % waits)

# R-LOCK-5, §4.6: a text lock's challenge is the command's own window; the
# GUI only runs the command and opens no terminal.
cli("start", "plain", "--lock", "--lock-chars", "20", "--yes"); settle()
win.selected = "plain"; win.show_block()
ran, popen = [], gui.subprocess.Popen
gui.subprocess.Popen = lambda *a, **k: ran.append(("terminal", a))
real_run = win.run
win.run = lambda args, secret=None, then=None, timeout=120: ran.append((args, timeout))
win.unlock_block(None)
win.run, gui.subprocess.Popen = real_run, popen
check(ran == [(["unlock", "plain"], gui.CHALLENGE_TIMEOUT)], "Unlock runs the command for the challenge: %s" % ran)

# SPEC §4 Layout (owner 2026-12-18): the lock confirmation is plain: no
# warning sign; what stays yours and what waits for the unlock; Lock.
seen = []
real_run = Gtk.Dialog.run
Gtk.Dialog.run = lambda d: (seen.append((d.get_property("message-type"),
                                         [w.get_text() for w in widgets(win.lock_columns) if isinstance(w, Gtk.Label)],
                                         [b.get_label() for b in d.get_action_area().get_children()])),
                            Gtk.ResponseType.CANCEL)[1]
answer = type(win).confirm_lock(win, ["block 'plain': timer lock for 1 hour"])
Gtk.Dialog.run = real_run
check(not answer and seen and seen[0][0] == Gtk.MessageType.OTHER, "a plain dialog, cancelled: %s" % seen)
check(seen and "Still yours" in seen[0][1] and "Waits for the unlock" in seen[0][1] and "Lock" in seen[0][2],
      "it says what stays and what waits, and Lock: %s" % seen)

win.destroy()
print("FAILED: " + ", ".join(fails) if fails else "all passed")
raise SystemExit(1 if fails else 0)
