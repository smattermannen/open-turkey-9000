import json
"""GUI smoke test for lists without types (SPEC §3.2): the New list dialog
has the three scope boxes URL, title, text instead of a type question, and
every list card shows them. Builds kc9k into a scratch folder, points a
wrapper at a scratch database (KC9K_DB: no layers are ever applied), loads
gui/kc9k-gui.py as a module with CLI replaced and another application ID,
and never shows the window. Needs an X display.

    xvfb-run -a python3 ci/gui_lists_smoke.py
"""
import importlib.util, json, os, subprocess, sys, tempfile, time
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
S = tempfile.mkdtemp(prefix="kc9k-gui-")
W = os.path.join(S, "kc9k")
subprocess.run(["go", "build", "-o", os.path.join(S, "kc9k-bin"), "./cmd/kc9k"], cwd=ROOT, check=True,
               env=dict(os.environ, CGO_ENABLED="0", PATH="/usr/local/go/bin:" + os.environ["PATH"]))
with open(W, "w") as f:
    f.write(f'#!/bin/sh\nKC9K_DB={S}/t.db exec {S}/kc9k-bin "$@"\n')
os.chmod(W, 0o755)
def cli(*a):
    return subprocess.run([W, *a], capture_output=True, text=True)
r = cli("block", "create", "b"); assert r.returncode == 0, r.stderr
spec = importlib.util.spec_from_file_location("gui", os.path.join(ROOT, "gui", "kc9k-gui.py"))
gui = importlib.util.module_from_spec(spec); spec.loader.exec_module(gui)
gui.CLI = W
from gi.repository import Gtk, GLib
app = gui.App(); app.set_application_id("io.test.kc9klists"); app.register(None)
win = gui.Window(app)
win.extension_asked = True  # no install dialog in a test
def pump(cond, secs=15):
    end = time.time() + secs
    while time.time() < end and not cond():
        GLib.MainContext.default().iteration(False); time.sleep(0.01)
    assert cond(), "timeout"
fails = []
def check(ok, what):
    print(("ok   " if ok else "FAIL ") + what); ok or fails.append(what)
def all_widgets(root):
    out = [root]
    if isinstance(root, Gtk.Container):
        for child in root.get_children():
            out += all_widgets(child)
    return out


def settle():
    # Wait out a refresh already running (it may have read the state before
    # the last change), then read it afresh.
    pump(lambda: win.get_sensitive() and not win.busy)
    win.state = None; win.state_json = None; win.refresh(); pump(lambda: win.state is not None)
    win.show_block()
def lists():
    return {l["name"]: l for l in json.loads(cli("gui-state").stdout)["blocks"][0]["lists"]}
win.state = None; win.refresh(); pump(lambda: win.state is not None and "b" in win.blocks)
win.selected = "b"; win.show_block()

# The dialog: a name and three scope boxes named as SPEC §3.2 names them,
# URL ticked; no type question.
check([t for _, t in gui.LIST_PLACES] == ["URL", "Title", "Text"], "scope words: %s" % [t for _, t in gui.LIST_PLACES])
dialog, entry, checks = win.list_dialog("blacklist")
check(list(checks) == ["url", "title", "text", "ads"], "scope boxes, ads for blacklists: %s" % list(checks))
check(list(win.list_dialog("exceptions")[2]) == ["url", "title", "text"], "no ads box for exception lists")
check(checks["url"].get_active() and not checks["title"].get_active() and not checks["text"].get_active(), "URL ticked at first")
radios = []
def walk(w):
    if isinstance(w, Gtk.RadioButton):
        radios.append(w)
    if isinstance(w, Gtk.Container):
        for c in w.get_children():
            walk(c)
walk(dialog)
check(not radios, "no type question")
ok = dialog.get_widget_for_response(Gtk.ResponseType.OK)
check(not ok.get_sensitive(), "no name: OK off")
entry.set_text("Mixed")
check(ok.get_sensitive(), "a name: OK on")
for c in checks.values():
    c.set_active(False)
check(not ok.get_sensitive() and win.list_create_args("blacklist", entry, checks) is None, "no box: OK off")
checks["url"].set_active(True); checks["text"].set_active(True)
args = win.list_create_args("blacklist", entry, checks)
check(args == ["list", "create", "b", "Mixed", "--url", "--text", "--no-action"], "command: %s" % args)
dialog.destroy()
win.run(args); settle()
l = lists().get("Mixed")
check(l is not None and l["where"] == ["url", "text"] and "type" not in l, "list made: %s" % l)
check(l is not None and not l["actions"], "owner 2026-12-15: a new list has no action ticked: %s" % (l or {}).get("actions"))
r = cli("list", "add", "b", "Mixed", "example.net"); check(r.returncode == 0, "an entry: " + r.stderr)
settle()
asked_idle = []
win.ask_no_action = lambda name, idle: asked_idle.append((name, idle)) or False
win.finish_draft("save")
check(asked_idle and asked_idle[-1][0] == "b" and "Mixed" in asked_idle[-1][1], "saving with no action asks: %s" % asked_idle)
# Owner 2026-12-16: "Don't show again" is per blacklist or phrase set.
del win.ask_no_action
real_run = gui.Gtk.Dialog.run
def tick_and_save(dialog):
    for list_name, tick in win.no_action_ticks:
        tick.set_active(list_name == "Mixed")
    return gui.Gtk.ResponseType.OK
gui.Gtk.Dialog.run = tick_and_save
win.finish_draft("save"); settle()
gui.Gtk.Dialog.run = real_run
check([n for n, _t in win.no_action_ticks] == asked_idle[-1][1], "one Don't show again per list: %s" % [n for n, _t in win.no_action_ticks])
check("b\tMixed" in win.get_application().prefs.get("no_action_quiet", []), "kept for that list")
win.ask_no_action = lambda name, idle: asked_idle.append((name, idle)) or False
asked_idle.clear()
win.finish_draft("save"); settle()
check(not any("Mixed" in idle for _n, idle in asked_idle), "not asked again for Mixed: %s" % asked_idle)
r = cli("list", "create", "b", "Other", "--url", "--no-action"); check(r.returncode == 0, r.stderr)
r = cli("list", "add", "b", "Other", "other.example"); check(r.returncode == 0, r.stderr)
settle(); asked_idle.clear()
win.finish_draft("save")
check(asked_idle and asked_idle[-1][1] == ["Other"], "another list still asks: %s" % asked_idle)
r = cli("list", "delete", "b", "Other"); check(r.returncode == 0, r.stderr)
win.get_application().prefs.pop("no_action_quiet")
gui.save_prefs(win.get_application().prefs)  # the file too: a later run starts asking again
settle()
del win.ask_no_action
r = cli("list", "action", "b", "Mixed", "block", "on"); check(r.returncode == 0, "block ticked: " + r.stderr)
# One list holds a site and words (§3.2).
r = cli("list", "add", "b", "Mixed", "reddit.com", "*casino*", "long cat"); check(r.returncode == 0, "mixed entries: " + r.stderr)

dialog, entry, checks = win.list_dialog("exceptions")
entry.set_text("Spared"); checks["url"].set_active(False); checks["title"].set_active(True)
args = win.list_create_args("exceptions", entry, checks)
check(args == ["list", "create", "b", "Spared", "--title", "--exceptions"], "exception list command: %s" % args)
dialog.destroy()
win.run(args); settle()
check(lists().get("Spared", {}).get("where") == ["title"], "exception list made")

# Every card shows the three boxes, the default lists too; blacklists also Ads (§3.9).
for name in ("Blocked", "Exceptions", "Mixed", "Spared"):
    card = next(c for c in win.list_cards.values() if isinstance(c, gui.ListCard) and not isinstance(c, gui.PhraseSetCard)
                and c.data["name"] == name)
    want = ["url", "title", "text"] + ([] if card.is_exceptions else ["ads"])
    check(list(card.place_checks) == want and
          [n for n, c in card.place_checks.items() if c.get_active()] == card.data["where"], "%s card boxes" % name)
# SPEC §4 Layout (owner 2026-12-18): the block's first lists show
# collapsed; one added while it is open shows open; the row opens a list;
# Rename… and Delete… are behind ⋯.
by_name = {c.data["name"]: c for c in win.list_cards.values()}
check(not by_name["Blocked"].body.get_reveal_child() and by_name["Mixed"].body.get_reveal_child(),
      "first lists collapsed, an added one open")
by_name["Blocked"].header.clicked()
check(by_name["Blocked"].body.get_reveal_child(), "the row opens the list")
menu = [b.get_label() for b in by_name["Blocked"].more_menu[1].get_child().get_children()]
check(menu == ["Rename…", "Delete…"], "⋯ holds Rename… and Delete…: %s" % menu)
card = next(c for c in win.list_cards.values() if isinstance(c, gui.ListCard) and c.data.get("name") == "Blocked")
card.place_checks["title"].set_active(True); settle()
check(lists()["Blocked"]["where"] == ["url", "title"], "Blocked ticks title from its card")
# §3.9: Ads shows the ad groups (none ticked at first); a ticked group is
# an entry, kept out of the entries list.
card = next(c for c in win.list_cards.values() if isinstance(c, gui.ListCard) and c.data.get("name") == "Blocked")
check(not card.ad_row.get_visible(), "no ad groups without Ads")
card.place_checks["ads"].set_active(True); settle()
card = next(c for c in win.list_cards.values() if isinstance(c, gui.ListCard) and c.data.get("name") == "Blocked")
check(card.ad_row.get_visible() and not any(c.get_active() for c in card.ad_checks.values()), "Ads shows the ad groups, none ticked")
card.ad_checks["gambling"].set_active(True); settle()
card = next(c for c in win.list_cards.values() if isinstance(c, gui.ListCard) and c.data.get("name") == "Blocked")
check("gambling" in lists()["Blocked"]["entries"] and card.ad_checks["gambling"].get_active(), "an ad group ticked: %s" % lists()["Blocked"]["entries"])
check("gambling" not in [r[0] for r in card.entries.store], "the group isn't listed as an entry")
card.ad_checks["gambling"].set_active(False); settle()
check("gambling" not in lists()["Blocked"]["entries"], "an ad group unticked")
card = next(c for c in win.list_cards.values() if isinstance(c, gui.ListCard) and c.data.get("name") == "Blocked")
card.place_checks["ads"].set_active(False); settle()
# §3.9 rate from the card of a text list: saved through 'kc9k list rate'.
card = next(c for c in win.list_cards.values() if isinstance(c, gui.ListCard) and c.data.get("name") == "Mixed")
card.rates["block"].set_value(2.5); win.finish_draft("save"); settle()
rate = [a for a in lists()["Mixed"]["actions"] if a["action"] == "block"][0].get("rate")
check(rate == 25, "rate saved from the card: %s" % rate)
# §3.11 block password: contents hidden until it is typed.
r = subprocess.run([W, "block", "password", "b", "set"], input="open1\n", capture_output=True, text=True)
check(r.returncode == 0, "block password set: " + r.stderr)
settle(); win.show_block()
check(win.hidden_bar.get_visible() and not any(l["entries"] for l in win.blocks["b"]["lists"]), "hidden block shows no entries")
win.block_passwords["b"] = "open1"; settle(); win.show_block()
check(not win.hidden_bar.get_visible() and any(l["entries"] for l in win.blocks["b"]["lists"]), "revealed with its password")
# §4.3: select several entries and remove them; double-click to edit one.
card = next(c for c in win.list_cards.values() if isinstance(c, gui.ListCard) and c.data.get("name") == "Mixed")
card.entries.reveal()
sel = card.entries.view.get_selection()
sel.unselect_all(); sel.select_path(Gtk.TreePath(0)); sel.select_path(Gtk.TreePath(1))
before = list(card.data["entries"])
card.entries._remove(None); settle(); win.show_block()
after = [l for l in win.blocks["b"]["lists"] if l["name"] == "Mixed"][0]["entries"]
check(len(after) == len(before) - 2, "two entries removed at once: %s -> %s" % (before, after))
card = next(c for c in win.list_cards.values() if isinstance(c, gui.ListCard) and c.data.get("name") == "Mixed")
card.entries.reveal()
if len(card.entries.store):
    first = card.entries.store[0][0]
    card.entries._edit(card.entries.view, Gtk.TreePath(0), None); settle()
    check(card.entries.entry.get_text() == first, "double-click moves the entry into the box: %r" % card.entries.entry.get_text())

# §4.3 import from KC9K: copy another block's list in (the dialog ticked).
r = cli("block", "create", "src"); r = cli("block", "add", "src", "copied.example")
r = cli("list-preset", "create", "pre"); r = cli("list-preset", "add", "pre", "preset.example"); settle()
real_run = Gtk.Dialog.run
labels = []
def tick_all(dialog):
    for child in dialog.get_content_area().get_children():
        if isinstance(child, Gtk.CheckButton):
            labels.append(child.get_label())
            if "src" in child.get_label():
                child.set_active(True)
    return Gtk.ResponseType.OK
Gtk.Dialog.run = tick_all
win.selected = "b"; win.import_from_kc9k("b", "Blocked"); settle()
Gtk.Dialog.run = real_run
# §3.14: a list preset is called so, never a cluster.
check("List preset: pre" in labels and not any("luster" in l for l in labels), "import sources named by the glossary: %s" % labels)
check("copied.example" in [l for l in win.blocks["b"]["lists"] if l["name"] == "Blocked"][0]["entries"], "imported from another block")

# §3.6 autostart from the block page.
win.selected = "b"; win.autostarts.on_add(["at 08:00 mon-fri"]); settle(); win.show_block()
check(win.blocks["b"]["autostarts"] == ["at 08:00 weekdays"], "autostart added: %s" % win.blocks["b"].get("autostarts"))
win.autostarts.on_remove("at 08:00 weekdays", 1); settle()
check(win.blocks["b"]["autostarts"] == [], "autostart removed")
# §3.6 delay break from the Breaks section.
win.selected = "b"; win.delay_break_check.set_active(True); win.delay_break_minutes.set_value(10)
win.delay_wait_minutes.set_value(30); win.finish_draft("save"); settle(); win.show_block()
check(win.blocks["b"].get("delay_break") == 600 and win.blocks["b"].get("delay_wait") == 1800, "delay break saved")
# §4.10 Blocked page: the block's see why, saved with Save edits.
win.selected = "b"; check(win.see_why.get_active(), "see why on by default")
win.see_why.set_active(False); check(win.blocks["b"].get("see_why") is True, "see why waits for Save edits")
win.finish_draft("save"); settle(); win.show_block()
check(win.blocks["b"].get("see_why") is False and not win.see_why.get_active(), "see why off saved")
# §3.6 allowance per week, refilled at 04:00, from the block page.
win.selected = "b"; win.quota_switch.set_active(True); win.quota_minutes.set_value(300); win.quota_per.set_active_id("week")
win.quota_refill.set_text("04:00"); win.finish_draft("save"); settle(); win.show_block()
blk = win.blocks["b"]
check(blk["quota_limit"] == 18000 and blk.get("quota_period") == "week" and blk.get("quota_refill") == "04:00",
      "allowance per week saved: %s %s %s" % (blk["quota_limit"], blk.get("quota_period"), blk.get("quota_refill")))
# R-LOCK-6 in the GUI: the user moves the second lock up.
real_run = Gtk.Dialog.run
def move_up(dialog):
    win.lock_order_dialog[1](1)  # first row down = second row up
    return Gtk.ResponseType.OK
Gtk.Dialog.run = move_up
got = win.choose_lock_order([(["--for", "5m"], "timer lock"), (["--lock"], "text lock")])
Gtk.Dialog.run = real_run
check(got is not None and [f[0] for f, _t in got] == ["--lock", "--for"], "unlock order chosen: %s" % got)
# W57: the order only; the confirmation words it once (waiting_words).
check([t for _f, t in got] == ["text lock", "timer lock"], "the order's words unchanged: %s" % got)
# §4.5 schedule grid: click a window to copy it to another day; drag to move.
r = cli("block", "create", "grid"); r = cli("block", "add", "grid", "grid.example")
r = cli("schedule", "add", "grid", "--days", "mon", "--from", "09:00", "--to", "10:00"); settle()
win.selected = "grid"; win.show_block()
def tick_tuesday(dialog):
    checks, _start, _end, _break = win.window_dialog
    checks[1 << 2].set_active(True)  # Tuesday
    return Gtk.ResponseType.OK
Gtk.Dialog.run = tick_tuesday
win.edit_window_from_calendar(0); settle(); settle()
Gtk.Dialog.run = real_run
check(win.blocks["grid"]["schedules"] == ["mon,tue 09:00-10:00"], "window copied to Tuesday: %s" % win.blocks["grid"]["schedules"])
w = win.blocks["grid"]["schedule_windows"][0]
win.move_window_from_calendar(0, w["days"], w["start"] + 60, w["end"] + 60); settle(); settle()
check(win.blocks["grid"]["schedules"] == ["mon,tue 10:00-11:00"], "window moved an hour: %s" % win.blocks["grid"]["schedules"])
# §4.5: other blocks' windows are greyed behind the selected block's.
win.selected = "b"; win.show_block()
check(any(w["start"] == 600 for w in win.calendar.others), "other block's window greyed: %s" % win.calendar.others)
# §3.2 affected users: gui-state lists the accounts; choosing them all is "all".
check(isinstance(win.state.get("accounts"), list) and win.blocks["b"].get("users") == [], "accounts and users in state")
win.choose_block_users(None, list(win.state["accounts"]))
settle()
check(win.users_button.get_label() == "Users: all", "users button: %s" % win.users_button.get_label())
# §4.3 (owner 2026-11-17): an opened block is always a draft: its first edit
# makes the draft (no Edit as draft), nothing applies before Save edits, the
# block itself stays selected and the draft never shows in the list.
def entries_of(name):
    out = subprocess.run([W, "gui-state", "--reveal", name], input="open1\n", capture_output=True, text=True).stdout
    b = next(b for b in json.loads(out)["blocks"] if b["name"] == name)
    return [e for l in b["lists"] for e in l["entries"]]
check(not hasattr(win, "draft_button"), "no Edit as draft button")
win.get_child().show_all()  # as the app shows it (a stack only switches to shown pages); the window stays hidden
win.open_block("b"); settle(); win.show_block()
check(not win.draft_bar.get_visible(), "no unsaved edits yet")
win.run(["block", "add", "b", "drafted.example"]); settle(); settle(); win.show_block()
check(win.selected == "b" and win.draft_bar.get_visible() and "Save edits" in
      [w.get_label() for w in win.draft_bar.get_children() if isinstance(w, Gtk.Button)],
      "the first edit makes the draft, and Save edits shows: %s" % win.selected)
check("b (draft)" not in [r.block_name for r in win.block_list.get_children()], "draft not in the block list")
check("drafted.example" in entries_of("b (draft)") and "drafted.example" not in entries_of("b"), "nothing applies before save")
check(any("drafted.example" in (c.data.get("entries") or []) for c in win.list_cards.values()),
      "the Websites tab shows the draft's entries")
check(next(b for b in json.loads(cli("gui-state").stdout)["blocks"] if b["name"] == "b (draft)").get("hidden"), "the draft keeps the block password")
win.run(["block", "add", "b", "second.example"]); settle(); settle()
check("second.example" in entries_of("b (draft)") and "second.example" not in entries_of("b"), "a later edit goes to the same draft")
win.blocks_stack.set_visible_child_name("cards"); settle()
check(any(isinstance(w, Gtk.Label) and w.get_text() == "Unsaved edits" for w in all_widgets(win.block_cards)),
      "the block's card says it has unsaved edits")
win.open_block("b"); settle()
win.finish_draft("save"); settle()
check("drafted.example" in entries_of("b") and "second.example" in entries_of("b") and win.selected == "b"
      and "b (draft)" not in win.blocks, "Save edits applies the draft")
# Leaving with unsaved edits asks: Cancel stays, Discard drops them.
win.run(["block", "add", "b", "third.example"]); settle(); settle()
win.ask_unsaved = lambda name: None
win.leave_block(); settle()
check(win.blocks_stack.get_visible_child_name() == "detail" and "b (draft)" in win.blocks, "Cancel stays with the edits")
win.ask_unsaved = lambda name: "cancel"
win.leave_block(); settle()
check(win.blocks_stack.get_visible_child_name() == "cards" and "b (draft)" not in win.blocks
      and "third.example" not in entries_of("b"), "Discard drops them and goes back to the list")
# §4.3 (2026-11-21): the Breaks & allowance and Bypass prevention tabs are
# drafted too: their buttons keep the setting in the draft (said in the
# tab) and Save edits applies it.
def block_state(name):
    return next(b for b in json.loads(cli("gui-state").stdout)["blocks"] if b["name"] == name)
win.open_block("b"); settle()
win.quota_switch.set_active(True); win.quota_minutes.set_value(45); settle(); settle(); win.show_block()
check(win.has_edits() and block_state("b").get("quota_limit") != 45 * 60, "an allowance typed in waits for Save edits: %s" % block_state("b").get("quota_limit"))
check(win.quota_minutes.minutes == 45, "a state read keeps what was typed")
win.run(["bypass", "set", "--block", "b", "--count", "3", "--within", "10m", "--then", "warning"]); settle(); settle(); win.show_block()
check(win.nepsis_kept_label.get_visible() and not (block_state("b").get("nepsis") or {}).get("steps"),
      "bypass prevention waits too, said in its tab: %r" % win.nepsis_kept_label.get_text())
win.finish_draft("save"); settle(); win.show_block()
check(block_state("b").get("quota_limit") == 45 * 60 and (block_state("b").get("nepsis") or {}).get("steps")
      and not win.quota_kept_label.get_visible(), "Save edits applies them")
cli("allowance", "end", "b")  # set opens a session itself now (A21): start one anew
win.start_quota(None); settle()
check("b (draft)" not in win.blocks, "an allowance session starts at once, no draft")
cli("allowance", "end", "b"); cli("allowance", "remove", "b")
# Away from the block (another page), a command for it applies at once.
win.stack.set_visible_child_name("dashboard")
win.run(["block", "add", "b", "direct.example"]); settle()
check("direct.example" in entries_of("b") and "b (draft)" not in win.blocks, "outside the block's page: at once")

# Principle 9 (owner 2026-12-16, editing was slow): a list of 100,000
# entries takes one added or removed entry by changing that row alone;
# every kind of change leaves exactly the new items, filter included.
el = gui.EditableList("", "", lambda v: None, lambda v, n: None, search=True)
big = ["site%d.example" % i for i in range(100000)]
el.set_items(big)
def timed(items):
    t = time.time(); el.set_items(items); return time.time() - t
rounds = []
for i in range(3):
    rounds.append(timed(big[:50000] + ["new%d.example" % i] + big[50000:]))
    rounds.append(timed(big))
check(min(rounds) < 0.05, "one entry in 100,000: fastest change %.0f ms" % (1000 * min(rounds)))
for case in (big[:10] + ["x"] + big[10:], big[1:], big[:-1], ["a", "b"], ["a", "b"] + big[:700], big[:3] + ["q"] * 600, [], big):
    el.set_items(case)
    check([r[0] for r in el.store] == case and el.items == case, "the store holds the items (%d)" % len(case))
el.search.set_text("site99999")
el._search(el.search)
check([r[0] for r in el.view.get_model()] == ["site99999.example"], "the filter still finds after a refill")
print("FAILED:" if fails else "ALL OK", fails)
sys.exit(1 if fails else 0)
