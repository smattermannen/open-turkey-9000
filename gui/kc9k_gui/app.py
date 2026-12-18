# Tray, the interface's CSS, the application.
# Part of the GTK interface, loaded by gui/kc9k-gui.py into its one namespace
# (imports and every other part's names are there; see notes/gui.md).

class Tray:
    """§4.10 tray: an icon with a menu (open, what is on, quit), through
    Ayatana AppIndicator or XApp's status icon, whichever the desktop has."""

    def __init__(self, app):
        self.app = app
        self.menu = Gtk.Menu()
        self.status = Gtk.MenuItem(label="Killer Chicken 9000", sensitive=False)
        open_item = Gtk.MenuItem(label="Open Killer Chicken 9000")
        open_item.connect("activate", lambda _i: app.activate())
        quit_item = Gtk.MenuItem(label="Quit the window")
        quit_item.connect("activate", lambda _i: app.quit())
        for item in (self.status, Gtk.SeparatorMenuItem(), open_item, quit_item):
            self.menu.append(item)
        self.menu.show_all()
        self.icon = None
        try:
            gi.require_version("AyatanaAppIndicator3", "0.1")
            from gi.repository import AyatanaAppIndicator3 as Indicator
            self.icon = Indicator.Indicator.new("kc9k", "security-high",
                                                Indicator.IndicatorCategory.APPLICATION_STATUS)
            self.icon.set_status(Indicator.IndicatorStatus.ACTIVE)
            self.icon.set_menu(self.menu)
            self.kind = "indicator"
        except (ImportError, ValueError):
            try:
                gi.require_version("XApp", "1.0")
                from gi.repository import XApp
                self.icon = XApp.StatusIcon()
                self.icon.set_icon_name("security-high")
                self.icon.set_primary_menu(self.menu)
                self.icon.set_secondary_menu(self.menu)
                self.kind = "xapp"
            except (ImportError, ValueError):
                self.kind = None

    def set_status(self, text):
        self.status.set_label(text)
        if self.kind == "xapp":
            self.icon.set_tooltip_text(text)
        elif self.kind == "indicator":
            self.icon.set_title(text)

    def remove(self):
        if self.kind == "indicator":
            from gi.repository import AyatanaAppIndicator3 as Indicator
            self.icon.set_status(Indicator.IndicatorStatus.PASSIVE)
        elif self.kind == "xapp":
            self.icon.set_visible(False)
        self.icon = None


# The interface's own look, on top of the GTK theme (R-GUI-3): notes under
# fields, red for what is wrong, small rounded preset buttons.
APP_CSS = b"""
.kc9k-note { font-size: 0.9em; opacity: 0.8; }
label.error, .kc9k-note.error { color: @error_color; opacity: 1; }
entry.error { border-color: @error_color; }
button.kc9k-chip { padding: 2px 10px; min-height: 0; border-radius: 999px; font-size: 0.9em; }
.kc9k-field-label { font-weight: bold; }

/* Pages: a title, then cards (SPEC 4 Layout: system colours only;
   @theme_selected_bg_color is the theme's accent; shades of it for states;
   cards lift by a soft shadow, no gradients). */
.kc9k-page-title { font-size: 1.75em; font-weight: 700; }

/* A block's tabs (SPEC 4 Layout): a row of soft pills, the shown one raised. */
notebook.kc9k-tabs > header { background-color: transparent; border: none; box-shadow: none; padding: 0 0 6px 0; }
notebook.kc9k-tabs > header tab { border: none; border-radius: 8px; padding: 6px 14px; margin: 0 2px;
  min-height: 0; box-shadow: none; transition: background-color 120ms ease; }
notebook.kc9k-tabs > header tab label { font-weight: 500; color: alpha(@theme_fg_color, 0.75); }
notebook.kc9k-tabs > header tab:hover { background-color: alpha(@theme_fg_color, 0.05); }
notebook.kc9k-tabs > header tab:checked { background-color: @theme_base_color;
  box-shadow: 0 1px 2px alpha(black, 0.08); }
notebook.kc9k-tabs > header tab:checked label { color: @theme_fg_color; font-weight: 600; }
notebook.kc9k-tabs > stack { background-color: transparent; }
.kc9k-page-subtitle { opacity: 0.7; }
.kc9k-section-title { font-weight: 600; font-size: 0.95em; opacity: 0.75; }
.kc9k-card {
  background-color: @theme_base_color;
  border: 1px solid alpha(@theme_fg_color, 0.06);
  border-radius: 14px;
  padding: 16px 18px;
  box-shadow: 0 1px 2px alpha(black, 0.05), 0 4px 14px alpha(black, 0.05);
}
.kc9k-card.kc9k-tight { padding: 4px 0; }
.kc9k-card.kc9k-hero { padding: 24px 26px; border-radius: 18px;
  background-color: mix(@theme_base_color, @theme_selected_bg_color, 0.09); }
.kc9k-card.kc9k-clickable { transition: border-color 120ms ease; }
.kc9k-card.kc9k-clickable:hover { border-color: alpha(@theme_selected_bg_color, 0.5); }

/* Rows inside a card: a list of things, each row clickable. */
list.kc9k-rows { background-color: transparent; }
list.kc9k-rows row { padding: 13px 18px; border-bottom: 1px solid alpha(@theme_fg_color, 0.06);
  transition: background-color 120ms ease; }
list.kc9k-rows row:last-child { border-bottom: none; }
list.kc9k-rows row:hover { background-color: alpha(@theme_fg_color, 0.03); }

/* The block list (SPEC 4.2): one row per block. */
button.kc9k-link { padding: 2px 6px; min-height: 0; border-radius: 6px; font-weight: 600;
  color: @theme_selected_bg_color; }
button.kc9k-link:hover { background-color: alpha(@theme_selected_bg_color, 0.10); }
button.kc9k-card-name { padding: 0 4px; min-height: 0; font-size: 1.05em; font-weight: 600; }
label.kc9k-card-name { font-size: 1.15em; font-weight: 700; }
.kc9k-card.kc9k-rowcard { padding: 0; }
.kc9k-rowcard > .kc9k-row { padding: 12px 18px 12px 14px; border-bottom: 1px solid alpha(@theme_fg_color, 0.06);
  transition: background-color 120ms ease; }
.kc9k-rowcard > .kc9k-row:last-child { border-bottom: none; }
.kc9k-rowcard > .kc9k-row:hover { background-color: alpha(@theme_fg_color, 0.03); }
.kc9k-row-meta { opacity: 0.65; font-size: 0.9em; margin-left: 5px; }
.kc9k-row.kc9k-block-off button.kc9k-card-name { opacity: 0.8; }

/* Status pills: shades of the accent; a lock is protection, not an error. */
.kc9k-pill { border-radius: 999px; padding: 2px 10px; font-weight: 600; font-size: 0.85em; }
.kc9k-pill.on { background-color: alpha(@theme_selected_bg_color, 0.14);
  color: mix(@theme_selected_bg_color, @theme_fg_color, 0.35); }
.kc9k-pill.locked { background-color: alpha(@theme_selected_bg_color, 0.14);
  color: mix(@theme_selected_bg_color, @theme_fg_color, 0.35); }
.kc9k-pill.lifted { background-color: alpha(@theme_fg_color, 0.08); color: alpha(@theme_fg_color, 0.8); }
.kc9k-pill.off { background-color: alpha(@theme_fg_color, 0.08); color: alpha(@theme_fg_color, 0.75); }
.kc9k-pill.warn { background-color: alpha(@warning_color, 0.18); color: mix(@warning_color, @theme_fg_color, 0.45); }

/* The overview's state word and its tiles (buttons drawn as cards). */
.kc9k-status { font-weight: 600; font-size: 0.9em; color: mix(@theme_selected_bg_color, @theme_fg_color, 0.35); }
button.kc9k-tile { background-image: none; background-color: @theme_base_color; border-radius: 14px;
  border: 1px solid alpha(@theme_fg_color, 0.06); padding: 18px 20px; text-shadow: none;
  box-shadow: 0 1px 2px alpha(black, 0.05), 0 4px 14px alpha(black, 0.05); transition: border-color 120ms ease; }
button.kc9k-tile:hover { border-color: alpha(@theme_selected_bg_color, 0.5); }
button.kc9k-tile:active { background-color: mix(@theme_base_color, @theme_fg_color, 0.04); }
.kc9k-tile-title { font-weight: 600; }

/* Big numbers on the overview. */
.kc9k-stat-value { font-size: 1.9em; font-weight: 700; }
.kc9k-stat-label { opacity: 0.7; font-size: 0.9em; }
.kc9k-hero-title { font-size: 1.8em; font-weight: 700; }

/* The sidebar: the shown page's row raised like a card. */
.kc9k-sidebar { background-color: alpha(@theme_fg_color, 0.035); }
.kc9k-sidebar row { padding: 9px 12px; border-radius: 8px; margin: 2px 10px;
  transition: background-color 120ms ease; }
.kc9k-sidebar row:hover { background-color: alpha(@theme_fg_color, 0.05); }
.kc9k-sidebar row:selected { background-color: @theme_base_color; color: @theme_fg_color;
  box-shadow: 0 1px 2px alpha(black, 0.08); }
.kc9k-sidebar row:selected label { color: @theme_fg_color; font-weight: 600; }
.kc9k-sidebar row:selected image { color: @theme_selected_bg_color; }
.kc9k-brand { font-weight: 700; font-size: 1.05em; }
frame.kc9k-listcard > border { border-radius: 14px; border: 1px solid alpha(@theme_fg_color, 0.06);
  background-color: @theme_base_color; box-shadow: 0 1px 2px alpha(black, 0.05), 0 4px 14px alpha(black, 0.05); }
button.kc9k-list-head { padding: 8px 6px; border-radius: 8px; }
button.kc9k-list-head:checked { background-color: transparent; box-shadow: none; }
button.kc9k-list-head:hover { background-color: alpha(@theme_fg_color, 0.04); }
button.kc9k-chip { background-image: none; background-color: alpha(@theme_fg_color, 0.05); border: none;
  box-shadow: none; text-shadow: none; border-radius: 999px; padding: 4px 14px; min-height: 0;
  transition: background-color 120ms ease; }
button.kc9k-chip:hover { background-color: alpha(@theme_selected_bg_color, 0.14); }
button.kc9k-chip:active { background-color: alpha(@theme_selected_bg_color, 0.22); }
.kc9k-lock-col { font-weight: 600; font-size: 0.85em; color: mix(@theme_selected_bg_color, @theme_fg_color, 0.35); }
button.kc9k-help { padding: 0 6px; min-height: 0; min-width: 0; border-radius: 999px; }

/* The grip under a list: drag to make it taller. */
.kc9k-grip { min-height: 10px; margin-top: -4px; }
.kc9k-grip-line { min-width: 36px; min-height: 3px; border-radius: 2px;
  background-color: alpha(@theme_fg_color, 0.25); }
.kc9k-grip:hover .kc9k-grip-line { background-color: alpha(@theme_selected_bg_color, 0.9); }
"""


class App(Gtk.Application):
    def __init__(self):
        super().__init__(application_id="io.github.kc9k.Gui")
        self.prefs = {}
        self.theme = None
        self.tray = None

    def set_tray(self, on):
        """§4.10: with the tray on, closing the window keeps the app (and
        its icon) running."""
        if on and self.tray is None:
            self.tray = Tray(self)
            self.hold()
        elif not on and self.tray is not None:
            self.tray.remove()
            self.tray = None
            self.release()

    def do_startup(self):
        Gtk.Application.do_startup(self)
        self.prefs = load_prefs()
        global FIRST_DAY
        FIRST_DAY = 6 if self.prefs.get("first_day") == "sunday" else 0
        global CLOCK_24
        CLOCK_24 = self.prefs.get("clock_24", True)
        self.theme = Theme()
        self.theme.apply(self.prefs.get("theme", "system"), self.prefs.get("darkness"))
        screen = Gdk.Screen.get_default()
        if screen is not None:
            self.css = Gtk.CssProvider()
            self.css.load_from_data(APP_CSS)
            Gtk.StyleContext.add_provider_for_screen(screen, self.css, Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION)
        if self.prefs.get("tray"):
            self.set_tray(True)

    def do_activate(self):
        window = self.get_active_window() or Window(self)
        window.show_all()
        window.present()
