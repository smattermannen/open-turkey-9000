# Constants, CLI runners, preferences, theme, card and pill helpers.
# Part of the GTK interface, loaded by gui/kc9k-gui.py into its one namespace
# (imports and every other part's names are there; see notes/gui.md).

# A15 (R-GUI-3): Enter presses a dialog's OK. Every dialog is run through
# Gtk.Dialog.run, so the default response and the entries' activates-default
# are set there, once, for all of them.
_OK_RESPONSES = (Gtk.ResponseType.OK, Gtk.ResponseType.ACCEPT, Gtk.ResponseType.YES, Gtk.ResponseType.APPLY)


def _entries(widget):
    if isinstance(widget, Gtk.Entry):
        yield widget
    if isinstance(widget, Gtk.Container):
        for child in widget.get_children():
            yield from _entries(child)


def enter_presses_ok(dialog):
    """Makes the dialog's OK (or Accept/Yes/Apply) its default and lets
    Enter in any of its entries press it."""
    for response in _OK_RESPONSES:
        button = dialog.get_widget_for_response(response)
        if button is not None:
            button.set_can_default(True)
            dialog.set_default_response(response)
            entries = list(_entries(dialog.get_content_area()))
            for entry in entries:
                entry.set_activates_default(True)
            if not entries:
                # Enter presses the focused button: with nothing to type,
                # that is OK (GTK would focus the first button, Cancel/No).
                button.grab_focus()
            return response
    return None


_dialog_run = Gtk.Dialog.run


def _run_with_enter(dialog):
    enter_presses_ok(dialog)
    return _dialog_run(dialog)


Gtk.Dialog.run = _run_with_enter

CLI = "kc9k"
REFRESH_SECONDS = 5
STATS_REFRESH_SECONDS = 30
# Pointer events for the charts' hover.
POINTER_EVENTS = Gdk.EventMask.POINTER_MOTION_MASK | Gdk.EventMask.LEAVE_NOTIFY_MASK

# Schedules added with one click: days, from, to.
# SPEC §4 Layout: the lock confirmation says what a lock leaves and takes.
LOCK_COLUMNS = (("Still yours", ("Add to it", "Make it stricter")),
                ("Waits for the unlock", ("Switch it off", "Remove or loosen anything")))

SCHEDULE_PRESETS = (
    ("Work hours", "weekdays", "09:00", "17:00"),
    ("Afternoons", "weekdays", "12:00", "17:00"),
    ("Evenings", "daily", "18:00", "23:00"),
    ("Weekends", "sat,sun", "00:00", "24:00"),
    ("Nights", "daily", "00:00", "06:00"),
)

# §4.2 (owner 2026-11-17): a block card dragged onto a mode.
BLOCK_TARGET = Gtk.TargetEntry.new("kc9k/block", Gtk.TargetFlags.SAME_APP, 0)

# §3.8, §4.8 (owner 2026-11-17): Frozen Chicken is a mode (db.FrozenChickenName),
# up to a week (R-FREEZE-3).
FROZEN_CHICKEN = "Frozen Chicken"
FREEZE_MAX = 7 * 86400

# §4.3 (owner 2026-11-17): an opened block is always a draft. These commands
# change what its Websites and Apps tabs show; run on the block opened on the
# Blocks page they go to its draft (made at the first change), and apply
# only with Save edits. For each: where the block's name is in the command.
DRAFT_EDITS = {
    "block": {sub: 2 for sub in ("add", "add-exception", "add-term", "add-keyword", "add-pattern",
                                 "remove-site", "remove-entry", "remove-exception", "threshold", "action",
                                 "add-app", "remove-app", "add-title", "remove-title", "import-list",
                                 "trigger", "why")},
    "list": {sub: 2 for sub in ("create", "rename", "delete", "add", "remove", "scope", "where", "action",
                                "threshold", "hits", "rate", "test", "import")} | {"copy": 4},
    "phrase-set": {sub: 2 for sub in ("create", "add", "remove", "change", "scope", "action", "threshold",
                                      "test", "rename", "delete", "import")},
    "social": 1,
    # Breaks & allowance and Bypass prevention (2026-11-21): kept in the
    # draft by the CLI and run at Save edits; "bypass" names the block by
    # --block (draft_position).
    "allowance": {"set": 2, "remove": 2},
    "pomodoro": {"set": 2, "off": 2},
    "break": {"reward": 2, "text": 2, "delay": 2},
    "bypass": {"set": "--block", "off": "--block"},
}
# Reading what those tabs show: the draft's, when there is one.
DRAFT_READS = {"block": {"export-list": 2}, "list": {"export": 2, "show": 2},
               "phrase-set": {"export": 2, "show": 2}}


def draft_position(args, table):
    """Where a block's name is in args by table (DRAFT_EDITS or DRAFT_READS),
    or None."""
    # Presets of lists (owner 2026-11-17): used into, or saved from, what the
    # Websites tab shows.
    if args[:2] == ["preset", "use"] and "--kind" in args and args[args.index("--kind") + 1:][:1] == ["lists"]:
        return 3 if table is DRAFT_EDITS else None
    if args[:3] == ["preset", "save", "lists"]:
        return 3 if table is DRAFT_READS else None
    if not args or args[0] not in table:
        return None
    where = table[args[0]]
    if isinstance(where, int):
        return where
    where = where.get(args[1]) if len(args) > 1 else None
    if isinstance(where, str):  # the block comes after this flag
        return args.index(where) + 1 if where in args else None
    return where


def draft_of_name(block):
    """The name of a block's draft (cli draftName)."""
    return block + " (draft)"

# The switches of 'kc9k option' (internal/enforce/options.go).
OPTIONS = (
    ("polite-close", "Ask blocked apps to close first",
     "A blocked app with a window is asked to close, so it can offer to save, and is "
     "closed for good a few seconds later if it is still open. Off: closed at once."),
)

# Browser settings (SPEC §4.10), in the order SPEC lists them.
BROWSER_OPTIONS = (
    # Owner 2026-12-15: one SafeSearch for every engine (kc9k browser
    # safesearch: Google, Bing, DuckDuckGo, YouTube Restricted Mode).
    ("safesearch", "SafeSearch", ""),
    ("force-search", "Force Google as the search engine", ""),
    ("web-only", "Web results only", ""),
    ("block-devtools", "Block developer tools", ""),
    ("no-private", "Disable private windows", ""),
)
SAFESEARCH_ENGINES = ("safesearch-google", "safesearch-bing", "safesearch-duckduckgo", "safesearch-youtube")

# Tamper protection settings (SPEC §4.10) that have a command: key, title,
# detail (none: labels only, owner 2026-12-16), command prefix ("on"/"off"
# is appended). Block unsupported browsers
# replaced the browser setting force-librewolf (decision 2026-11-14) and has
# its own lock.
TAMPER_SETTINGS = (
    ("clock", "Clock: ignore time and date changes", "", ("tamper", "clock")),
    ("task-managers", "Block task managers while locked", "", ("tamper", "task-managers")),
    ("private", "Close private windows and Tor", "", ("tamper", "private")),
    ("guest", "Close guest profiles", "", ("tamper", "guest")),
    ("extension-stop", "Close browsers if the extension stops", "", ("tamper", "extension-stop")),
    ("installer", "Block the installer", "", ("tamper", "installer")),
    ("inactive-tabs", "Block inactive tabs", "", ("tamper", "inactive-tabs")),
    ("embedded", "Block embedded content", "", ("tamper", "embedded")),
    ("file-urls", "Allow file:// blocking", "", ("tamper", "file-urls")),
    ("unsupported-browsers", "Block unsupported browsers", "", ("tamper", "unsupported-browsers")),
)

# Install notes for the supported browsers (SPEC §3.13), by ID.
BROWSER_INSTALL_NOTES = {
    "librewolf": "It is installed from LibreWolf's official repository through extrepo.",
    "chromium": "It is installed from Linux Mint's own repository.",
    "chrome": "Google's repository and its signing key are added, and Chrome is installed from it; "
              "it then updates with the rest of the system.",
}

# What a blacklist does to the pages it matches; any combination.
SITE_ACTIONS = (
    ("block", "Block page"),
    ("greyscale", "Greyscale"),
    ("no-images", "Block images"),
    ("mute", "Mute sound"),
    ("no-video", "Stop and hide video"),
    ("dark", "Dark page"),
    ("no-downloads", "Cancel downloads"),
    ("redirect", "Open another page"),
    ("image", "Show a picture"),
    ("close-tab", "Close the tab"),
    ("close-browser", "Close the browser"),
    ("logout", "Log out"),
    ("shutdown", "Shut down"),
    ("monk", "Monk mode"),
    ("mode", "Run a mode, locked"),
    ("custom", "Custom action"),
)

# Actions with settings: what to ask for when one is ticked.
PARAM_ACTIONS = ("redirect", "image", "logout", "shutdown", "monk", "mode", "custom")

# What bypass prevention can do, mildest first.
CONSEQUENCES = (
    ("warning", "Show a warning"),
    ("close-tab", "Close the tab that tripped it"),
    ("close-browser", "Close the browser"),
    ("lock-screen", "Lock the screen"),
    ("logout", "Log out"),
    ("shutdown", "Shut down"),
    ("monk", "Monk mode"),
    ("mode", "Run a mode, locked, for"),
    ("custom", "Custom action"),
)


def fmt_minutes(minutes):
    """30 min, 2 h, 1 h 30 min."""
    hours, rest = divmod(int(minutes), 60)
    if not hours:
        return f"{rest} min"
    return f"{hours} h" + (f" {rest} min" if rest else "")


# What bypass detection can count (db.Detectors).
DETECTORS = (
    ("page", "Blocked pages"),
    ("search", "Blocked pages opened from a search"),
    ("app", "Closed apps"),
    ("title", "Windows closed for their title"),
    ("browser", "Browsers closed for lacking the extension"),
    ("workaround", "Sites reached another way (proxies, mirrors, download tools)"),
    ("tamper", "Tampering (daemon restarted, clock moved)"),
    ("access", "Wrong access passwords"),
)
# Consequences that take a time, and whether they need one.
TIMED = {"lock-screen": True, "logout": False, "shutdown": False, "monk": True, "mode": True}
NEPSIS_MAX_COUNT = 1000  # db.MaxNepsisCount


# Where a list looks.
# A list's scope boxes (SPEC §3.2).
LIST_PLACES = (
    ("url", "URL"),
    ("title", "Title"),
    ("text", "Text"),
)
# §3.9 ad trigger: blacklists and clusters can also look at the ad networks
# a page loads (entries: ad network domains, or the ad groups below, chosen
# with check boxes). Not phrase sets or exception lists.
AD_PLACE = ("ads", "Ads")
AD_GROUPS = (("general", "General ad networks"), ("gambling", "Gambling ads"), ("crypto", "Crypto ads"), ("adult", "Adult"))


# Helpers -----------------------------------------------------------------

def fmt_seconds(seconds):
    """A remaining time, rounded to minutes: '69 days 10 h', '2 h 5 min',
    '3 min' (days past a day, so a long timer lock reads as one)."""
    seconds = int(seconds)
    if seconds >= 86400:
        days, rest = divmod(seconds, 86400)
        hours = rest // 3600
        return f"{days} day{'s' if days != 1 else ''}" + (f" {hours} h" if hours else "")
    hours, rest = divmod(seconds, 3600)
    return f"{hours} h {rest // 60} min" if hours else f"{max(rest // 60, 1)} min"




def run_cli(args, secret=None, timeout=120):
    """Return (ok, output) for one command."""
    try:
        result = subprocess.run(
            [CLI, *args], input=secret if secret else "",
            capture_output=True, text=True, timeout=timeout,
        )
    except (OSError, subprocess.TimeoutExpired) as error:
        return False, str(error)
    return result.returncode == 0, (result.stdout + result.stderr).strip()


# Typed fields read by the CLI (R-GUI-1, W60 (12)): lengths, numbers, times
# and list entries go to `kc9k gui-parse` as typed, which says what's wrong
# or gives the value, its words and its argument, as for the Windows GUI.
# Answers are kept per text and clock.
_PARSED = {}
COULD_NOT_READ = "Killer Chicken 9000 couldn't read this field (kc9k gui-parse didn't answer)."


def gui_parse(*requests):
    """The CLI's answers (dicts: problem, or value, arg, words, entries) for
    fields given as dicts (kind, text, min, max, zero, bare, why_max)."""
    clock = "24" if CLOCK_24 else "12"
    keys = [clock + json.dumps(r, sort_keys=True) for r in requests]
    missing = {k: r for k, r in zip(keys, requests) if k not in _PARSED}
    if missing:
        ok, out = run_cli(["gui-parse", "--clock", clock], json.dumps(list(missing.values())) + "\n", timeout=30)
        try:
            answers = json.loads(out[out.index("["):]) if ok else None
        except ValueError:
            answers = None
        if not isinstance(answers, list) or len(answers) != len(missing):
            answers = [{"problem": COULD_NOT_READ}] * len(missing)
        if len(_PARSED) > 2000:
            _PARSED.clear()
        _PARSED.update(zip(missing, answers))
    return [_PARSED[k] for k in keys]


def parse_clock(text, end=False):
    """Minutes after midnight in a typed time of day as the CLI reads it
    ('18:00', '6:30 pm'; end: 24:00 and 12:00 AM are midnight, 1440), or
    None."""
    answer = gui_parse({"kind": "end" if end else "time", "text": text or ""})[0]
    return None if answer.get("problem") else answer.get("value", 0)


def words_args():
    """gui-state words its sentences by the clock and first weekday shown
    (W60 (12): the CLI words them, R-GUI-1)."""
    return ["--clock", "24" if CLOCK_24 else "12", "--first-day", "sunday" if FIRST_DAY == 6 else "monday"]


def words(item, key):
    """A sentence gui-state worded for a block ('words')."""
    return (item.get("words") or {}).get(key) or ""


def pills_of(block):
    """A block's pills as gui-state words them: (text, kind)."""
    return [(p["text"], p["kind"]) for p in (block.get("words") or {}).get("pills") or []]


def cli_with_access(passwords, args, secret=None, timeout=120):
    """run_cli with the access passwords given so far as the first lines of
    standard input, announced with --access-lines."""
    if not passwords:
        return run_cli(args, secret, timeout)
    return run_cli(["--access-lines", str(len(passwords)), *args],
                   "".join(p + "\n" for p in passwords) + (secret or ""), timeout)


AREA_TITLES = {"app": "Killer Chicken 9000", "dashboard": "Overview", "blocks": "Blocks",
               "device": "Frozen Chicken", "stats": "Statistics", "settings": "Settings"}
AREAS = list(AREA_TITLES)


def heading(text, size="large"):
    label = Gtk.Label(xalign=0)
    label.set_markup(f"<span size='{size}' weight='bold'>{GLib.markup_escape_text(text)}</span>")
    return label


def show_if(widget, on):
    """Owner 2026-12-15: a button that can't be used is not shown (not
    greyed out); the window's show_all leaves a hidden one hidden."""
    widget.set_no_show_all(not on)
    widget.set_visible(on)


def gone():
    """Where an explanation was: nothing (owner 2026-12-15, no explaining
    texts in the app)."""
    return Gtk.Box(no_show_all=True)


def dim(text, wrap=True):
    label = Gtk.Label(label=text, xalign=0, wrap=wrap)
    label.get_style_context().add_class("dim-label")
    return label


CHALLENGE_MIN, CHALLENGE_MAX, CHALLENGE_DEFAULT = 1, 5000, 300
CHALLENGE_TIMEOUT = 6 * 3600  # seconds a challenge window may stay open (5000 characters: about an hour)

# Appearance is a preference of whoever runs the interface, so it lives in
# their own config, not in the KC9K database.
PREFS_PATH = os.path.join(os.environ.get("XDG_CONFIG_HOME") or os.path.expanduser("~/.config"),
                          "kc9k", "gui.json")
THEMES = (("system", "Same as the system"), ("light", "Light"), ("dark", "Dark"))
# §4.10 Wallpaper default (owner 2026-11-17), as `kc9k wallpaper default` takes it.
WALLPAPER_DEFAULTS = (("latest", "Latest wallpaper"), ("circadian", "Circadian rhythm"), ("custom", "Custom"))
THEME_DIRS = ("/usr/share/themes", os.path.expanduser("~/.themes"),
              os.path.expanduser("~/.local/share/themes"))


LOGIN_DESKTOP = os.path.join(os.environ.get("XDG_CONFIG_HOME") or os.path.expanduser("~/.config"),
                             "autostart", "kc9k-gui.desktop")


def load_prefs():
    try:
        with open(PREFS_PATH) as f:
            prefs = json.load(f)
        return prefs if isinstance(prefs, dict) else {}
    except (OSError, ValueError):
        return {}


def save_prefs(prefs):
    try:
        os.makedirs(os.path.dirname(PREFS_PATH), exist_ok=True)
        with open(PREFS_PATH, "w") as f:
            json.dump(prefs, f)
    except OSError:
        pass  # the choice still applies until the interface closes


def theme_file(name, css):
    """Whether the GTK 3 theme `name` is installed with the stylesheet `css`."""
    if name == "Adwaita":
        return True  # built into GTK, with a dark variant
    return any(os.path.isfile(os.path.join(d, name, "gtk-3.0", css)) for d in THEME_DIRS)


def themed(base, dark):
    """The theme name and prefer-dark flag that make `base` light or dark.
    Themes with a dark stylesheet (gtk-dark.css) switch with the flag; others,
    like Mint-Y-Dark-Aqua, come as separate light and dark themes."""
    if dark:
        if theme_file(base, "gtk-dark.css") or "dark" in base.lower():
            return base, True
        parts = base.split("-")
        for i in range(len(parts), 0, -1):
            candidate = "-".join(parts[:i] + ["Dark"] + parts[i:])
            if theme_file(candidate, "gtk.css"):
                return candidate, True
        return "Adwaita", True
    for token in ("-Darker", "-Dark", "-dark"):
        candidate = base.replace(token, "", 1)
        if token in base and theme_file(candidate, "gtk.css"):
            return candidate, False
    return base, False


class Theme:
    """Applies the light, dark or system appearance to the whole interface."""

    def __init__(self):
        self.settings = Gtk.Settings.get_default()
        self.system = (self.settings.props.gtk_theme_name,
                       self.settings.props.gtk_application_prefer_dark_theme)

    def apply(self, choice, darkness=None):
        name, dark = self.system if choice not in ("light", "dark") else themed(self.system[0], choice == "dark")
        self.settings.props.gtk_theme_name = name
        self.settings.props.gtk_application_prefer_dark_theme = dark
        self.set_darkness(darkness if choice == "dark" else None)

    def set_darkness(self, darkness):
        """§4.10: with the dark theme, the background from dark grey (0) to
        black (100); None leaves the theme's own."""
        screen = Gdk.Screen.get_default()
        if screen is None:
            return
        if getattr(self, "css", None) is not None:
            Gtk.StyleContext.remove_provider_for_screen(screen, self.css)
            self.css = None
        if darkness is None:
            return
        level = round(48 * (100 - max(0, min(100, darkness))) / 100)
        self.css = Gtk.CssProvider()
        self.css.load_from_data(
            f"window, .background {{ background-color: rgb({level},{level},{level}); }}".encode())
        Gtk.StyleContext.add_provider_for_screen(screen, self.css, Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION)
        self.level = level  # for tests


def set_switch(switch, value):
    """Show a switch's real state, also after a refused change (set_state alone
    is a no-op when the state didn't change, leaving the knob where it was)."""
    switch.set_active(value)
    switch.set_state(value)


def section(title, *children, help=None, plain=False):
    """A titled group of widgets: the title, then the widgets on a card
    (R-GUI-3: grouped, aligned, not a wall). help puts the long explanation
    behind a ? button; plain leaves the card out (for a list that has its
    own frame)."""
    box = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=8)
    title_label = heading(title, "medium")
    if help:
        row = Gtk.Box(spacing=6)
        row.pack_start(title_label, False, False, 0)
        row.pack_start(help_button(help), False, False, 0)
        box.pack_start(row, False, False, 0)
        box.kc9k_title = title_label
    else:
        box.pack_start(title_label, False, False, 0)
    inner = box if plain else card()
    for child in children:
        inner.pack_start(child, False, False, 0)
    if not plain:
        box.pack_start(inner, False, False, 0)
    return box


def card(*children, spacing=10, kind=""):
    """A rounded, bordered box (R-GUI-3: cards, not boxes in boxes)."""
    box = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=spacing)
    box.get_style_context().add_class("kc9k-card")
    if kind:
        box.get_style_context().add_class(kind)
    for child in children:
        box.pack_start(child, False, False, 0)
    return box


def switch_section(title, switch, fields, *children):
    """A card whose title carries an on/off switch; fields show only while
    it is on (owner 2026-12-15: nothing shown that can't be used)."""
    box = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=8)
    head = Gtk.Box(spacing=8)
    head.pack_start(heading(title, "medium"), False, False, 0)
    head.pack_end(switch, False, False, 0)
    box.pack_start(head, False, False, 0)
    inner = card()
    for widget in (*fields, *children):
        inner.pack_start(widget, False, False, 0)
    box.pack_start(inner, False, False, 0)

    def shown(*_args):
        inner.set_no_show_all(not switch.get_active())
        inner.set_visible(switch.get_active())
        if switch.get_active():
            inner.show_all()
    switch.connect("notify::active", shown)
    box.connect("map", shown)
    return box


def help_button(text):
    """Was a ? with a longer explanation: none now (owner 2026-12-15)."""
    button = gone()
    button.kc9k_text = text  # for tests
    return button


def pill(text, kind="off"):
    """A status pill: on, locked, lifted, off or warn."""
    label = Gtk.Label(label=text)
    label.get_style_context().add_class("kc9k-pill")
    label.get_style_context().add_class(kind)
    return label


def page_header(box, title, subtitle="", help=None):
    """A page's title (R-GUI-3); subtitle and help are no longer shown
    (owner 2026-12-15: no explaining texts)."""
    head = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=2)
    top = Gtk.Box(spacing=8)
    label = Gtk.Label(label=title, xalign=0)
    label.get_style_context().add_class("kc9k-page-title")
    top.pack_start(label, False, False, 0)
    if help:
        top.pack_start(help_button(help), False, False, 0)
    head.pack_start(top, False, False, 0)
    box.pack_start(head, False, False, 0)
    return head


def pill_row(pills):
    row = Gtk.Box(spacing=6)
    for text, kind in pills:
        row.pack_start(pill(text, kind), False, False, 0)
    return row


PAGE_WIDTH = 900  # SPEC §4 Layout: content in a narrow centred column


class Clamp(Gtk.Box):
    """A vertical box whose children get at most PAGE_WIDTH pixels, centred.
    Only the size-allocate vfunc is overridden (never a container's
    forall, see WrapBox)."""

    def __init__(self, **kw):
        super().__init__(orientation=Gtk.Orientation.VERTICAL, **kw)

    def do_size_allocate(self, alloc):
        inner = Gdk.Rectangle()
        inner.width = min(alloc.width, PAGE_WIDTH)
        inner.x = alloc.x + (alloc.width - inner.width) // 2
        inner.y, inner.height = alloc.y, alloc.height
        Gtk.Box.do_size_allocate(self, inner)
        self.set_allocation(alloc)


def page_box():
    box = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=22,
                  margin_start=32, margin_end=32, margin_top=28, margin_bottom=32)
    clamp = Clamp()
    clamp.pack_start(box, True, True, 0)
    scroll = Gtk.ScrolledWindow(hscrollbar_policy=Gtk.PolicyType.NEVER)
    scroll.add(clamp)
    return scroll, box


NOTICE_KINDS = (
    ("window-start", "A window opens"),
    ("window-end", "A window closes"),
    ("timer-end", "A timer lock ends"),
    ("pomodoro", "Pomodoro work or rest begins"),
    ("allowance", "An allowance runs out"),
    ("app-blocked", "A blocked app was closed"),
)

# What a blocked page shows in its corner (kc9k notifications page, §4.10
# Blocked page), least to most.
PAGE_SHOWS = (
    ("nothing", "Nothing"),
    ("blocked", "Blocked"),
    ("why", "Blocked, See why"),
    ("found", "Blocked, See why and what was found"),
)

# How much an action's notification says (kc9k notifications action), and
# the actions that can notify nothing (action-<kind>), owner 2026-12-16.
ACTION_SHOWS = (
    ("nothing", "Nothing"),
    ("title", "What is done"),
    ("why", "What is done and why"),
    ("found", "What is done, why and what was found"),
)
ACTION_NOTICE_KINDS = (
    ("warning", "Warning"),
    ("close-browser", "Close browser"),
    ("lock-screen", "Lock screen"),
    ("logout", "Log out"),
    ("shutdown", "Shut down"),
    ("monk", "Monk mode"),
    ("mode", "Mode"),
)


def theme_colors(widget):
    """Accent, text and faint (grid) colors from the GTK theme, as RGBA tuples,
    so charts follow the light or dark theme."""
    ctx = widget.get_style_context()
    fg = ctx.get_color(Gtk.StateFlags.NORMAL)
    found, accent = ctx.lookup_color("theme_selected_bg_color")
    if not found:
        found, accent = ctx.lookup_color("accent_bg_color")
    accent = (accent.red, accent.green, accent.blue, 1.0) if found else (0.2, 0.5, 0.8, 1.0)
    text = (fg.red, fg.green, fg.blue, 1.0)
    return accent, text, (fg.red, fg.green, fg.blue, 0.62), (fg.red, fg.green, fg.blue, 0.12)


def rounded_rect(cr, x, y, width, height, radius=4):
    """A rectangle with all four corners rounded."""
    radius = max(min(radius, width / 2, height / 2), 0)
    cr.new_sub_path()
    cr.arc(x + width - radius, y + radius, radius, -0.5 * math.pi, 0)
    cr.arc(x + width - radius, y + height - radius, radius, 0, 0.5 * math.pi)
    cr.arc(x + radius, y + height - radius, radius, 0.5 * math.pi, math.pi)
    cr.arc(x + radius, y + radius, radius, math.pi, 1.5 * math.pi)
    cr.close_path()


def rounded_top_bar(cr, x, y, width, height, radius=4):
    """A bar with rounded data end (top) and a flat baseline."""
    radius = min(radius, width / 2, height)
    cr.move_to(x, y + height)
    cr.line_to(x, y + radius)
    cr.arc(x + radius, y + radius, radius, math.pi, 1.5 * math.pi)
    cr.arc(x + width - radius, y + radius, radius, 1.5 * math.pi, 2 * math.pi)
    cr.line_to(x + width, y + height)
    cr.close_path()


def rounded_end_bar(cr, x, y, width, height, radius=4):
    """A horizontal bar with a rounded data end (right) and a flat baseline."""
    radius = min(radius, height / 2, width)
    cr.move_to(x, y)
    cr.line_to(x + width - radius, y)
    cr.arc(x + width - radius, y + radius, radius, 1.5 * math.pi, 2 * math.pi)
    cr.arc(x + width - radius, y + height - radius, radius, 0, 0.5 * math.pi)
    cr.line_to(x, y + height)
    cr.close_path()


def block_meta(block):
    """SPEC 4.2: what differs from a plain block, in a line: lifted now, its
    windows (or Automated), its breaks, its lock kinds; empty when plain."""
    parts = []
    if block.get("active") and not block.get("enabled"):
        parts.append("Lifted now")
    if not block.get("continuous", True):
        windows = (block.get("words") or {}).get("windows") or []
        parts.append(windows[0] + (f" +{len(windows) - 1}" if len(windows) > 1 else "") if windows else "Automated")
    breaks = words(block, "breaks")
    if breaks and breaks != "No breaks":
        parts.append(breaks)
    parts += [t for t, kind in pills_of(block) if kind in ("locked", "warn")]
    return " · ".join(parts)


def rows_look(box, filled):
    """A box of rows drawn as one card while it holds any (SPEC 4 Layout)."""
    for kind in ("kc9k-card", "kc9k-rowcard"):
        if filled:
            box.get_style_context().add_class(kind)
        else:
            box.get_style_context().remove_class(kind)
