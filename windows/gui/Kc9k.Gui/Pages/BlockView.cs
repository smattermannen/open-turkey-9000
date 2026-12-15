// §4.3 an opened block (gui/kc9k-gui.py show_block and its tabs): the part
// from "← All blocks" to the Start/Stop/… row stays put, only the tabs below
// scroll (owner 2026-11-20, D1). The block is always a draft: what its tabs
// change goes to the draft (the controller moves those commands) and applies
// with Save edits; Start, Stop, Unlock, Extend and taking a break apply at once.
using System.Globalization;
using Kc9k.Core;
using TriggerAction = Kc9k.Core.TriggerAction;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Controls;
using Microsoft.UI.Xaml.Controls.Primitives;

namespace Kc9k.Gui;

public sealed class BlockView
{
    readonly MainWindow window;
    readonly BlocksPage page;
    readonly TextBlock title = Ui.Text("", "Kc9kPageTitle", wrap: false).Id("PageTitle");
    readonly WrapPanel pills = new() { HorizontalSpacing = 6 };
    readonly TextBlock summary = Ui.Dim("");
    readonly InfoBar modeBar, hiddenBar, draftBar;
    readonly Button startButton, stopButton, unlockButton, extendButton, automationButton;
    readonly MenuFlyoutItem usersItem, deleteItem;
    // The tabs wrap onto more lines when narrow (no sideways scroll, W54).
    readonly WrapPanel tabs = new() { HorizontalSpacing = 4, VerticalSpacing = 4 };
    string tabShown = "", lastTab = "websites";
    readonly ScrollViewer tabScroll = new() { HorizontalScrollBarVisibility = ScrollBarVisibility.Disabled, VerticalScrollBarVisibility = ScrollBarVisibility.Auto };
    readonly Dictionary<string, (ToggleButton Item, UIElement View)> tabViews = [];
    Block? block;
    GuiState? state;

    // Websites
    readonly ToggleSwitch testSwitch, seeWhy;
    readonly Dictionary<string, StackPanel> listBoxes = [];
    readonly Dictionary<string, ListCard> listCards = [];
    readonly Dictionary<string, PhraseSetCard> phraseCards = [];
    readonly StackPanel socialBox = Ui.Column(4);
    readonly Dictionary<string, CheckBox> socialChecks = [];
    readonly Expander socialExpander;
    readonly Button socialApplyAll;

    // Apps
    readonly EditableList apps, titles;
    readonly TriggerEditor appTriggers, titleTriggers;

    // Breaks & allowance
    readonly TextBlock quotaKept = Ui.Text("");
    readonly DurationField quotaTime, workTime, breakTime, longTime, rewardTime, rewardPer, rewardKeepTime, relockTime, delayBreakTime, delayWaitTime;
    readonly ComboBox quotaPer, rewardKeep;
    readonly ClockField quotaRefill;
    readonly NumberField quotaSessions, longEvery;
    readonly CheckBox longCheck, relockCheck, delayBreakCheck;
    readonly Button quotaStart, quotaEnd, breakStart, breakEnd, delayRequest;
    readonly ToggleSwitch quotaSwitch, pomodoroSwitch, rewardSwitch;
    readonly Button breaksButton, bypassButton;

    // §4.3 (owner 2026-12-15): every field of the block is saved by Save
    // edits only. A changed group of fields waits here until then.
    readonly Dictionary<string, (Func<string> Snapshot, Func<Task<List<List<string>>?>> Args)> watched = [];
    readonly Dictionary<string, string> filled = [];
    readonly List<string> pending = [];
    bool filling;
    readonly TextBlock quotaLabel = Ui.Dim(""), breakLabel = Ui.Dim("");

    // Bypass prevention
    readonly TextBlock nepsisLabel = Ui.Text(""), nepsisKept = Ui.Text("");
    readonly Button nepsisOff;

    public string Name { get; private set; } = "";
    public UIElement View { get; }
    Controller C => window.Controller;

    public BlockView(MainWindow window, BlocksPage page)
    {
        this.window = window;
        this.page = page;
        var back = Ui.Link("← All blocks", () => page.ShowCards(), "BackToBlocks");
        modeBar = new InfoBar { Severity = InfoBarSeverity.Informational, IsClosable = false, IsOpen = false }.Named("Mode", "BlockModeBar");
        modeBar.ActionButton = Ui.Button("Open the mode", () => { if (block is not null) page.OpenMode(block.Mode); }, "OpenItsMode");
        modeBar.Content = Ui.Button("Take it out", () => { if (block is not null) _ = C.Run(["mode", "take-out", block.Name]); }, "TakeOutOfMode").Tip("It gets its own automation back");
        hiddenBar = new InfoBar { Severity = InfoBarSeverity.Informational, IsClosable = false, IsOpen = false, Message = "Its lists, apps and window titles are hidden by its block password." }.Named("Hidden contents", "HiddenBar");
        hiddenBar.ActionButton = Ui.Button("Show contents…", () => _ = Reveal(), "RevealBlock");
        draftBar = new InfoBar { Severity = InfoBarSeverity.Warning, IsClosable = false, IsOpen = false, Title = "Unsaved edits" }.Named("Unsaved edits", "DraftBar");
        draftBar.ActionButton = Ui.Button("Save edits", () => _ = FinishDraft("save"), "SaveEdits", accent: true);
        draftBar.Content = Ui.Button("Discard", () => _ = FinishDraft("cancel"), "DiscardEdits");

        startButton = Ui.Button("Start", () => _ = Start(), "BlockStart", accent: true, glyph: Glyphs.Play);
        stopButton = Ui.Button("Stop", () => { if (block is not null) _ = C.Run(["stop", block.Name]); }, "BlockStop", glyph: Glyphs.Stop);
        unlockButton = Ui.Button("Unlock…", () => { if (block is not null) _ = Unlock(window, block); }, "BlockUnlock", glyph: Glyphs.Unlock);
        extendButton = Ui.Button("Extend timer…", () => _ = ExtendTimer(), "BlockExtend", glyph: Glyphs.Timer);
        automationButton = Ui.Button("Automation", () => page.OpenAutomation(Name), "BlockAutomation", glyph: Glyphs.Clock);
        breaksButton = Ui.Button("Breaks & allowance", () => SelectTab("breaks"), "BlockBreaks", glyph: Glyphs.Timer);
        bypassButton = Ui.Button("Bypass prevention", () => SelectTab("bypass"), "BlockBypass");
        var more = new MenuFlyout();
        MenuFlyoutItem Item(string text, string glyph, Func<Task> act)
        {
            var i = new MenuFlyoutItem { Text = text, Icon = new FontIcon { Glyph = glyph } };
            i.Click += (_, _) => _ = act();
            more.Items.Add(i);
            return i;
        }
        Item("Rename…", Glyphs.Rename, Rename);
        Item("Duplicate…", Glyphs.Copy, Duplicate);
        Item("Save as block preset…", Glyphs.Save, SaveTemplate);
        usersItem = Item("Users: all", "\uE716", ChooseUsers);
        more.Items.Add(new MenuFlyoutSeparator());
        deleteItem = Item("Delete…", Glyphs.Delete, Delete);
        var moreButton = new Button { Content = new FontIcon { Glyph = Glyphs.More, FontSize = 14 }, Flyout = more }
            .Named("More: rename, duplicate, block preset, users, delete", "BlockMore").Tip("More");
        var actions = Ui.Side(Ui.Wrap(6, startButton, stopButton, unlockButton, extendButton, automationButton, breaksButton, bypassButton), moreButton);
        actions.MainMin = 120;
        actions.SideAtTop = true;

        // Websites tab ---------------------------------------------------
        testSwitch = Ui.Switch("Test mode", false, on => { if (block is not null) _ = C.Run(["list", "test", block.Name, on ? "on" : "off"]); }, "KeywordTest");
        var websites = Ui.Column(16,
            Ui.Wrap(6,
                Ui.Button("Save lists as preset…", () => _ = SavePreset("lists"), "SaveListsPreset"),
                Ui.Button("Add lists from a preset…", () => _ = FromPreset("lists"), "UseListsPreset")),
            Ui.Card(Ui.SettingRow("Test mode", "", testSwitch)));
        socialApplyAll = Ui.Button("Apply all", () => _ = C.Run(["social", Name, "all", "on"]), "SocialApplyAll");
        socialExpander = new Expander
        {
            Header = "Social media", HorizontalAlignment = HorizontalAlignment.Stretch, HorizontalContentAlignment = HorizontalAlignment.Stretch,
            Content = Ui.Column(8, socialApplyAll, socialBox),
        }.Named("Social media", "Social");
        foreach (var (kind, heading, label, detail) in new[]
                 {
                     ("blacklist", "Blacklists", "New blacklist…", ""),
                     ("exceptions", "Exceptions", "New exception list…", ""),
                     ("phrases", "Phrase sets", "New phrase set…", ""),
                 })
        {
            if (kind == "exceptions") websites.Children.Add(socialExpander);
            var create = Ui.Button(label, () => _ = CreateList(kind), "New_" + kind, glyph: Glyphs.Add);
            websites.Children.Add(Ui.Side(Ui.Heading(heading), create));
            if (detail.Length > 0) websites.Children.Add(Ui.Dim(detail));
            listBoxes[kind] = Ui.Column(12);
            websites.Children.Add(listBoxes[kind]);
        }
        // §4.10 Blocked page: whether it may say why, for this block.
        seeWhy = Ui.Switch("See why on the blocked page", true, _ => { }, "SeeWhy");
        websites.Children.Add(Ui.Card(Ui.SettingRow("See why on the blocked page", "", seeWhy)));

        // Apps tab -------------------------------------------------------
        apps = new EditableList("Apps and folders", "Discord.exe  steam.exe  C:\\Games\\",
            values => Cmd("add-app", values), (value, _) => Cmd("remove-app", [value]),
            () => ImportFile(["block", "import-list", Name, "apps"]),
            () => Files.Export(window, ["block", "export-list", Name, "apps"], Name + " apps"),
            searchBox: true, multi: true, id: "Apps");
        titles = new EditableList("Window titles", "YouTube  Twitch",
            values => Cmd("add-title", values), (value, _) => Cmd("remove-title", [value]),
            () => ImportFile(["block", "import-list", Name, "titles"]),
            () => Files.Export(window, ["block", "export-list", Name, "titles"], Name + " titles"),
            searchBox: true, hidden: true, multi: true, id: "Titles");
        appTriggers = new TriggerEditor(window, "apps", "close", "Close the app", "When one of these apps runs:");
        titleTriggers = new TriggerEditor(window, "titles", "close", "Close the window", "When a window with one of these titles is open:");
        var appsTab = Ui.Column(16,
            Ui.Wrap(6,
                Ui.Button("Choose from installed apps…", () => _ = PickApps(), "PickApps", glyph: Glyphs.App),
                Ui.Button("Add a folder…", () => _ = PickFolder(), "PickAppFolder"),
                Ui.Button("Add a program file…", () => _ = PickFile(), "PickAppFile")),
            apps, Ui.Card(appTriggers), titles, Ui.Card(titleTriggers));

        // Breaks & allowance tab ------------------------------------------
        quotaKept.Visibility = Visibility.Collapsed;
        quotaTime = new DurationField(new DurationRule { Minimum = 60, Maximum = 86400 }, 1800, width: 110);
        quotaTime.Named("Allowance time", "QuotaTime");
        quotaPer = Combo("Allowance period", "QuotaPer", ("day", "per day"), ("week", "per week"), ("month", "per month"), ("rolling", "per 24 hours, rolling"), ("window", "per window"));
        quotaPer.SelectionChanged += (_, _) => quotaTime.SetLimits(60, Key(quotaPer) switch { "week" => 7 * 86400, "month" => 31 * 86400, _ => 86400 });
        quotaRefill = new ClockField(0);
        quotaRefill.Named("Allowance refill time", "QuotaRefill");
        quotaSessions = new NumberField(0, 0, 100, "0: any number", width: 70);
        quotaSessions.Named("Allowance sessions", "QuotaSessions");
        quotaStart = Ui.Button("Start a session", () => Simple(["allowance", "start"]), "QuotaStart");
        quotaEnd = Ui.Button("End session", () => Simple(["allowance", "end"]), "QuotaEnd");
        quotaSwitch = OnOff("Allowance", "QuotaOn");
        var allowance = SwitchSection("Allowance", quotaSwitch,
            Ui.Column(10, Form("Time", quotaTime, quotaPer, Ui.Text("refill at"), quotaRefill), Form("Sessions", quotaSessions)),
            Ui.Wrap(6, quotaStart, quotaEnd), quotaLabel);

        workTime = new DurationField(new DurationRule { Minimum = 60, Maximum = 86400 }, 25 * 60, width: 100);
        workTime.Named("Pomodoro work", "PomodoroWork");
        breakTime = new DurationField(new DurationRule { Minimum = 60, Maximum = 86400 }, 5 * 60, width: 100);
        breakTime.Named("Pomodoro break", "PomodoroBreak");
        longCheck = new CheckBox { MinWidth = 0 }.Named("Long break", "PomodoroLongOn");
        longTime = new DurationField(new DurationRule { Minimum = 60, Maximum = 86400 }, 15 * 60, width: 100);
        longTime.Named("Long break length", "PomodoroLong");
        longEvery = new NumberField(4, 2, 20, width: 70);
        longEvery.Named("Long break every so many work periods", "PomodoroEvery");
        pomodoroSwitch = OnOff("Pomodoro", "PomodoroOn");
        var pomodoro = SwitchSection("Pomodoro", pomodoroSwitch,
            Ui.Column(10, Form("Work", workTime, Ui.Text("then a break of"), breakTime),
                Form("Long break", longCheck, longTime, Ui.Text("every"), longEvery, Ui.Text("work periods"))));

        rewardTime = new DurationField(new DurationRule { Minimum = 60, Maximum = 4 * 3600 }, 600, width: 100);
        rewardTime.Named("Reward: break earned", "RewardTime");
        rewardPer = new DurationField(new DurationRule { Minimum = 300, Maximum = 86400 }, 3600, width: 100);
        rewardPer.Named("Reward: for every so much blocking", "RewardPer");
        rewardKeep = Combo("Keep the reward", "RewardKeep", ("one", "up to one break"), ("window", "until the window ends"), ("day", "until the day ends"),
            ("week", "until the week ends"), ("month", "until the month ends"), ("time", "for a time after it is earned:"));
        rewardKeepTime = new DurationField(new DurationRule { Minimum = 3600 }, 7 * 86400, width: 100);
        rewardKeepTime.Named("Keep each part for", "RewardKeepTime");
        rewardKeep.SelectionChanged += (_, _) => rewardKeepTime.Visibility = Key(rewardKeep) == "time" ? Visibility.Visible : Visibility.Collapsed;
        rewardKeepTime.Visibility = Visibility.Collapsed;
        breakStart = Ui.Button("Take a break now", () => Simple(["break", "start"]), "BreakStart");
        breakEnd = Ui.Button("End break", () => Simple(["break", "end"]), "BreakEnd");
        rewardSwitch = OnOff("Reward", "RewardOn");
        var reward = SwitchSection("Reward", rewardSwitch,
            Ui.Column(10, Form("Earn", rewardTime, Ui.Text("of break for every"), rewardPer, Ui.Text("of blocking")),
                Form("Keep it", rewardKeep, rewardKeepTime)),
            Ui.Wrap(6, breakStart, breakEnd), breakLabel);

        relockCheck = new CheckBox { Content = "Unlocking gives a break of", MinWidth = 0 }.Named("Text break", "RelockOn");
        relockTime = new DurationField(new DurationRule { Minimum = 60, Maximum = 4 * 3600 }, 300, width: 100);
        relockTime.Named("Text break length", "RelockTime");
        delayBreakCheck = new CheckBox { Content = "Delay break of", MinWidth = 0 }.Named("Delay break", "DelayBreakOn");
        delayBreakTime = new DurationField(new DurationRule { Minimum = 60, Maximum = 4 * 3600 }, 600, width: 100);
        delayBreakTime.Named("Delay break length", "DelayBreakTime");
        delayWaitTime = new DurationField(new DurationRule { Minimum = 60, Maximum = 86400 }, 1800, width: 100);
        delayWaitTime.Named("Delay break wait", "DelayWaitTime");
        delayRequest = Ui.Button("Request break", () => Simple(["break", "request"]), "DelayRequest");
        var keepLocks = Ui.Section("Breaks that keep the locks",
            Form("Text break", relockCheck, relockTime, Ui.Text("then the block is back with its locks")),
            Form("Delay break", delayBreakCheck, delayBreakTime, Ui.Text("after waiting"), delayWaitTime, delayRequest));
        relockCheck.Click += (_, _) => ShowChecked();
        delayBreakCheck.Click += (_, _) => ShowChecked();
        longCheck.Click += (_, _) => ShowChecked();
        var breaksTab = SubView("Breaks & allowance", quotaKept, allowance, pomodoro, reward, keepLocks);

        Watch("allowance", QuotaArgs, quotaSwitch, quotaTime, quotaPer, quotaRefill, quotaSessions);
        Watch("pomodoro", PomodoroArgs, pomodoroSwitch, workTime, breakTime, longCheck, longTime, longEvery);
        Watch("reward", RewardArgs, rewardSwitch, rewardTime, rewardPer, rewardKeep, rewardKeepTime);
        Watch("relock", RelockArgs, relockCheck, relockTime);
        Watch("delay", DelayBreakArgs, delayBreakCheck, delayBreakTime, delayWaitTime);
        Watch("see_why", SeeWhyArgs, seeWhy);

        // Bypass prevention tab -----------------------------------------
        nepsisKept.Visibility = Visibility.Collapsed;
        nepsisOff = Ui.Button("Turn off…", () => _ = NepsisOff(), "BlockNepsisOff");
        var bypassTab = SubView("Bypass prevention",
            Ui.Card(nepsisLabel), nepsisKept,
            Ui.Wrap(6, Ui.Button("Change…", () => _ = ChangeNepsis(), "BlockNepsisChange", accent: true), nepsisOff));

        foreach (var (key, label, content) in new (string, string, UIElement)[]
                 {
                     ("websites", "Websites", websites), ("apps", "Apps", appsTab),
                     ("breaks", "Breaks & allowance", breaksTab), ("bypass", "Bypass prevention", bypassTab),
                 })
        {
            var item = new ToggleButton { Content = label, Tag = key }.Named(label, "Tab_" + key);
            item.Click += (_, _) => SelectTab(key);
            // Owner 2026-12-15: Breaks & allowance and Bypass prevention open
            // from the block's buttons, beside Automation, not as tabs.
            if (key is "websites" or "apps") tabs.Children.Add(item);
            tabViews[key] = (item, content);
        }
        SelectTab("websites");
        tabs.Named("Tabs of the block", "BlockTabs");

        var top = Ui.Column(8, back, title, pills, summary, modeBar, hiddenBar, draftBar, actions);
        top.Padding = Ui.PagePadding(double.PositiveInfinity, 20, 0);
        // W54: the full width beside the sidebar, as every page.
        // The head stays put while it takes at most half the height; taller
        // (a short window, large text) it scrolls by itself, so the tabs and
        // their content are always shown under it.
        var head = new ScrollViewer
        {
            Content = top,
            HorizontalScrollBarVisibility = ScrollBarVisibility.Disabled,
            VerticalScrollBarVisibility = ScrollBarVisibility.Auto,
        };
        var grid = new Grid();
        var headRow = new RowDefinition { Height = GridLength.Auto };
        grid.SizeChanged += (_, e) =>
        {
            top.Padding = Ui.PagePadding(e.NewSize.Width, 20, 0);
            var pad = Ui.PagePadding(e.NewSize.Width, 8, 0);
            tabs.Margin = new Thickness(pad.Left, pad.Top, pad.Right, 0);
            headRow.MaxHeight = Math.Max(120, e.NewSize.Height / 2);
        };
        grid.RowDefinitions.Add(headRow);
        grid.RowDefinitions.Add(new RowDefinition { Height = GridLength.Auto });
        grid.RowDefinitions.Add(new RowDefinition { Height = new GridLength(1, GridUnitType.Star) });
        grid.Children.Add(head);
        tabs.Margin = new Thickness(32, 8, 32, 0);
        Grid.SetRow(tabs, 1);
        grid.Children.Add(tabs);
        Grid.SetRow(tabScroll, 2);
        grid.Children.Add(tabScroll);
        View = grid;
    }

    Grid? pad;

    /// <summary>The tab area: one padded grid whose only child is the tab shown.
    /// A view is detached from any parent first (WinUI throws 0x800F1000 when an
    /// element still has one).</summary>
    UIElement Pad(UIElement content)
    {
        if (pad is null)
        {
            pad = new Grid { Padding = Ui.PagePadding(tabScroll.ActualWidth > 0 ? tabScroll.ActualWidth : double.PositiveInfinity, 12) };
            pad.SizeChanged += (_, e) => pad.Padding = Ui.PagePadding(e.NewSize.Width, 12);
        }
        pad.Children.Clear();
        Detach(content);
        pad.Children.Add(content);
        return pad;
    }

    static void Detach(UIElement e)
    {
        switch ((e as FrameworkElement)?.Parent)
        {
            case Panel p: p.Children.Remove(e); break;
            case Border b: b.Child = null; break;
            case ContentControl c: c.Content = null; break;
        }
    }

    static ComboBox Combo(string name, string id, params (string Key, string Title)[] items)
    {
        var c = new ComboBox { MinWidth = 180 }.Named(name, id);
        foreach (var (k, t) in items) c.Items.Add(new ComboBoxItem { Content = t, Tag = k });
        c.SelectedIndex = 0;
        return c;
    }

    static string Key(ComboBox c) => (c.SelectedItem as ComboBoxItem)?.Tag as string ?? "";

    static void Select(ComboBox c, string key)
    {
        foreach (var i in c.Items.OfType<ComboBoxItem>())
            if ((string)i.Tag == key) c.SelectedItem = i;
    }

    static UIElement Form(string label, params UIElement[] fields)
    {
        var g = new Grid { ColumnSpacing = 12 };
        g.ColumnDefinitions.Add(new ColumnDefinition { Width = new GridLength(110) });
        g.ColumnDefinitions.Add(new ColumnDefinition { Width = new GridLength(1, GridUnitType.Star) });
        var l = Ui.Text(label);
        l.Margin = new Thickness(0, 6, 0, 0);
        g.Children.Add(l);
        var w = Ui.Wrap(8, fields);
        foreach (var f in fields) if (f is FrameworkElement fe) fe.VerticalAlignment = VerticalAlignment.Top;
        foreach (var f in fields) if (f is TextBlock t) t.Margin = new Thickness(0, 6, 0, 0);
        Grid.SetColumn(w, 1);
        g.Children.Add(w);
        return g;
    }

    static ToggleSwitch OnOff(string name, string id) =>
        new ToggleSwitch { OnContent = "", OffContent = "", MinWidth = 0 }.Named(name, id);

    /// <summary>A titled card whose fields show only while its switch is on.</summary>
    static StackPanel SwitchSection(string title, ToggleSwitch on, UIElement fields, params UIElement[] rest)
    {
        void Show() => fields.Visibility = on.IsOn ? Visibility.Visible : Visibility.Collapsed;
        on.Toggled += (_, _) => Show();
        Show();
        var card = Ui.Column(10, fields);
        foreach (var r in rest) card.Children.Add(r);
        return Ui.Column(8, Ui.Side(Ui.Heading(title), on), Ui.Card(card));
    }

    /// <summary>Breaks & allowance and Bypass prevention: shown instead of the
    /// tabs, with a way back.</summary>
    StackPanel SubView(string heading, params UIElement[] children)
    {
        var p = Ui.Column(20, Ui.Link("← Back to the block", () => SelectTab(lastTab), "BackToBlock_" + heading.Split(' ')[0]), Ui.Heading(heading));
        foreach (var c in children) p.Children.Add(c);
        return p;
    }

    /// <summary>Fields that depend on a tick show only while it is ticked.</summary>
    void ShowChecked()
    {
        static Visibility V(bool on) => on ? Visibility.Visible : Visibility.Collapsed;
        relockTime.Visibility = V(relockCheck.IsChecked == true);
        delayBreakTime.Visibility = delayWaitTime.Visibility = V(delayBreakCheck.IsChecked == true);
        longTime.Visibility = longEvery.Visibility = V(longCheck.IsChecked == true);
    }

    void Watch(string key, Func<Task<List<List<string>>?>> args, params FrameworkElement[] fields)
    {
        string Snapshot() => string.Join("\u0001", fields.Select(f => f switch
        {
            CheckedField c => c.Text,
            ToggleSwitch t => t.IsOn ? "1" : "0",
            CheckBox c => c.IsChecked == true ? "1" : "0",
            ComboBox c => Key(c),
            _ => "",
        }));
        watched[key] = (Snapshot, args);
        foreach (var f in fields)
            switch (f)
            {
                case CheckedField c: c.Changed += () => Edited(key); break;
                case ToggleSwitch t: t.Toggled += (_, _) => Edited(key); break;
                case CheckBox c: c.Click += (_, _) => Edited(key); break;
                case ComboBox c: c.SelectionChanged += (_, _) => Edited(key); break;
            }
    }

    void Edited(string key)
    {
        if (filling || block is null) return;
        if (watched[key].Snapshot() == filled.GetValueOrDefault(key)) pending.Remove(key);
        else if (!pending.Contains(key)) pending.Add(key);
        ShowDraftBar();
    }

    bool Held(string key) => pending.Contains(key);
    public bool IsPending(string key) => pending.Contains(key);

    readonly Dictionary<string, Func<Task<List<List<string>>?>>> external = [];

    /// <summary>A card's changed fields (null: back as saved), saved with Save edits.</summary>
    public void FormEdit(string key, Func<Task<List<List<string>>?>>? args)
    {
        if (block is null) return;
        if (args is null)
        {
            pending.Remove(key);
            external.Remove(key);
        }
        else
        {
            external[key] = args;
            if (!pending.Contains(key)) pending.Add(key);
        }
        ShowDraftBar();
    }

    /// <summary>Whether the opened block has edits not saved yet.</summary>
    public bool HasEdits => pending.Count > 0 || block?.Draft.Length > 0;

    void ShowDraftBar()
    {
        var editing = block is not null && HasEdits;
        draftBar.IsOpen = editing;
        draftBar.Message = editing && block!.Held ? "What would weaken it while it is locked is refused, and named." : "";
    }

    public void Open(string name, string? tab)
    {
        if (name != Name)
        {
            pending.Clear();
            filled.Clear();
            external.Clear();
        }
        Name = name;
        SelectTab(tab is not null && tabViews.ContainsKey(tab) ? tab : "websites");
    }

    /// <summary>Shows a tab; its button stays pressed (a second press keeps it).</summary>
    void SelectTab(string key)
    {
        foreach (var (k, (item, _)) in tabViews) item.IsChecked = k == key;
        if (key is "websites" or "apps") lastTab = key;
        tabs.Visibility = key is "websites" or "apps" ? Visibility.Visible : Visibility.Collapsed;
        if (tabShown == key) return;
        tabShown = key;
        var padded = Pad(tabViews[key].View);
        if (!ReferenceEquals(tabScroll.Content, padded)) tabScroll.Content = padded;
    }

    Task Cmd(string command, IReadOnlyList<string> values) => C.Run(CliArgs.Typed(["block", command, Name], values));

    void Simple(List<string> args)
    {
        // Name the block: second place, or after the subcommand.
        if (args.Count >= 3 && args[2] == "") args[2] = Name;
        else args.Insert(2, Name);
        _ = C.Run(args);
    }

    /// <summary>Shows the opened block; false when it is gone (deleted elsewhere).</summary>
    public bool Update(GuiState s)
    {
        filling = true;
        try { return Fill(s); }
        finally
        {
            filling = false;
            foreach (var (key, w) in watched)
                if (!pending.Contains(key)) filled[key] = w.Snapshot();
            ShowChecked();
            ShowDraftBar();
        }
    }

    bool Fill(GuiState s)
    {
        state = s;
        var b = s.FindBlock(Name);
        if (b is null) return false;
        block = b;
        title.Text = b.Name;
        pills.Children.Clear();
        foreach (var p in b.Words.Pills) pills.Children.Add(Ui.Pill(p.ToPill()));
        summary.Text = b.Words.Summary;
        usersItem.Text = "Users: " + (b.Users.Count > 0 ? string.Join(", ", b.Users) : "all");
        usersItem.Visibility = s.Accounts.Count > 1 || b.Users.Count > 0 ? Visibility.Visible : Visibility.Collapsed;
        hiddenBar.IsOpen = b.Hidden;
        var content = (b.Draft.Length > 0 ? s.FindBlock(b.Draft) : null) ?? b;
        modeBar.IsOpen = b.InMode;
        modeBar.Message = b.InMode ? $"In the mode {b.Mode}." : "";
        automationButton.Visibility = Ui.Shown(!b.InMode);

        UpdateLists(content);
        apps.SetItems(content.Apps, b.Name);
        titles.SetItems(content.Titles, b.Name);
        appTriggers.SetActions(b.Name, content.Triggers.GetValueOrDefault("apps") ?? [new TriggerAction { Name = "close" }]);
        titleTriggers.SetActions(b.Name, content.Triggers.GetValueOrDefault("titles") ?? [new TriggerAction { Name = "close" }]);
        Ui.Set(testSwitch, content.KeywordTest);
        if (!Held("see_why")) Ui.Set(seeWhy, content.SeeWhy);
        UpdateSocial(s, content);
        UpdateBreaks(b, content);

        startButton.Content = Ui.Row(8, Ui.Icon(b.Active ? Glyphs.Lock : Glyphs.Play, 14), new TextBlock { Text = b.Active ? "Add locks…" : "Start" });
        Microsoft.UI.Xaml.Automation.AutomationProperties.SetName(startButton, b.Active ? "Add locks" : "Start");
        // §3.4: unlocking lifts locks (a delay lock starts counting down) and
        // leaves the block on; stopping needs every lock lifted.
        // Owner 2026-12-15: a button shows only when it can be used.
        stopButton.Visibility = Ui.Shown(b.Active && !b.Held);
        unlockButton.Visibility = Ui.Shown((b.CharLocked || b.PasswordLocked || (b.DelaySeconds > 0 && b.DelayLeft == 0)) && b.LockSeconds == 0 && !b.RestartLocked);
        extendButton.Visibility = Ui.Shown(b.Active && b.LockOrder.Contains("timer"));
        deleteItem.Visibility = Ui.Shown(!b.Active && !b.Held);

        nepsisLabel.Text = content.Words.Nepsis;
        nepsisOff.Visibility = content.Nepsis.IsOn ? Visibility.Visible : Visibility.Collapsed;
        // §4.3: settings of these two tabs kept in the draft until Save edits.
        var kept = b.DraftKept.Concat(content.DraftKept).Distinct().ToList();
        Kept(quotaKept, kept.Where(k => !k.StartsWith("Bypass prevention")).ToList());
        Kept(nepsisKept, kept.Where(k => k.StartsWith("Bypass prevention")).ToList());
        return true;
    }

    static void Kept(TextBlock label, List<string> items)
    {
        label.Text = items.Count > 0 ? "Not saved yet (applies with Save edits): " + string.Join("; ", items) : "";
        label.Visibility = items.Count > 0 ? Visibility.Visible : Visibility.Collapsed;
    }

    /// <summary>The lists and phrase sets of what the tabs show, keeping the
    /// cards of those still there (by name, so the draft taking over keeps
    /// what is being typed).</summary>
    void UpdateLists(Block content)
    {
        var wanted = content.Lists.ToDictionary(l => (l.IsExceptions ? "e:" : "b:") + l.Name.ToLowerInvariant());
        foreach (var key in listCards.Keys.Where(k => !wanted.ContainsKey(k)).ToList())
        {
            var card = listCards[key];
            ((Panel)card.Parent).Children.Remove(card);
            listCards.Remove(key);
        }
        foreach (var l in content.Lists)
        {
            var key = (l.IsExceptions ? "e:" : "b:") + l.Name.ToLowerInvariant();
            if (listCards.TryGetValue(key, out var card)) card.Update(l);
            else
            {
                card = new ListCard(window, () => Name, l);
                listCards[key] = card;
                listBoxes[l.IsExceptions ? "exceptions" : "blacklist"].Children.Add(card);
            }
        }
        var sets = content.PhraseSets.ToDictionary(p => p.Name.ToLowerInvariant());
        foreach (var key in phraseCards.Keys.Where(k => !sets.ContainsKey(k)).ToList())
        {
            var card = phraseCards[key];
            ((Panel)card.Parent).Children.Remove(card);
            phraseCards.Remove(key);
        }
        foreach (var p in content.PhraseSets)
        {
            var key = p.Name.ToLowerInvariant();
            if (phraseCards.TryGetValue(key, out var card)) card.Update(p);
            else
            {
                card = new PhraseSetCard(window, () => Name, p);
                phraseCards[key] = card;
                listBoxes["phrases"].Children.Add(card);
            }
        }
        if (listBoxes["phrases"].Children.Count == 0) listBoxes["phrases"].Children.Add(Ui.Dim("No phrase sets."));
        else if (listBoxes["phrases"].Children.Count > 1 && listBoxes["phrases"].Children[0] is TextBlock) listBoxes["phrases"].Children.RemoveAt(0);
    }

    void UpdateSocial(GuiState s, Block content)
    {
        if (socialChecks.Count == 0)
        {
            string? site = null;
            foreach (var p in s.SocialPresets)
            {
                if (p.Site != site)
                {
                    site = p.Site;
                    socialBox.Children.Add(Ui.Strong(site));
                }
                var check = new CheckBox { Content = p.Title }.Named($"{p.Site}: {p.Title}", "Social_" + p.Name.Replace(':', '_'));
                var name = p.Name;
                check.Click += (_, _) => _ = C.Run(["social", Name, name, check.IsChecked == true ? "on" : "off"]);
                socialChecks[p.Name] = check;
                socialBox.Children.Add(check);
            }
        }
        foreach (var (name, check) in socialChecks) check.IsChecked = content.Social.Contains(name);
        var count = socialChecks.Keys.Count(content.Social.Contains);
        socialExpander.Header = "Social media" + (count > 0 ? $" · {Words.Plural(count, "setting")} on" : "");
        socialApplyAll.Visibility = Ui.Shown(count < socialChecks.Count);
    }

    void UpdateBreaks(Block b, Block content)
    {
        if (!Held("reward")) rewardSwitch.IsOn = content.BreakAllowance > 0;
        if (content.BreakAllowance > 0 && !Held("reward"))
        {
            rewardTime.SetSeconds(content.BreakAllowance);
            rewardPer.SetSeconds(content.BreakPer);
            var keep = content.BreakKeep.Length > 0 ? content.BreakKeep : "one";
            if (keep.All(char.IsDigit))
            {
                rewardKeepTime.SetSeconds(long.Parse(keep, CultureInfo.InvariantCulture));
                keep = "time";
            }
            Select(rewardKeep, keep);
        }
        var paused = b.PausedSeconds;
        breakStart.Visibility = Ui.Shown(b.Active && content.BreakAllowance > 0 && b.BreakBalance >= 60 && paused == 0);
        breakEnd.Visibility = Ui.Shown(paused > 0);
        var text = paused > 0 ? $"On a break for {Words.Seconds(paused)} more."
            : content.BreakAllowance > 0 ? $"Reward: {content.BreakAllowance / 60} min per {content.BreakPer / 60} min of blocking. Earned: {b.BreakBalance / 60} min."
            : "";
        if (content.Relock > 0) text += $" Unlocking gives a break of {content.Relock / 60} min.";
        if (b.DelayBreakIn > 0) text += $" Its delay break begins in {Words.Seconds(b.DelayBreakIn)}.";
        breakLabel.Text = text.Trim();
        if (!Held("delay"))
        {
            delayBreakCheck.IsChecked = content.DelayBreak > 0;
            if (content.DelayBreak > 0)
            {
                delayBreakTime.SetSeconds(content.DelayBreak);
                delayWaitTime.SetSeconds(content.DelayWait);
            }
        }
        if (!Held("relock"))
        {
            relockCheck.IsChecked = content.Relock > 0;
            if (content.Relock > 0) relockTime.SetSeconds(content.Relock);
        }
        delayRequest.Visibility = Ui.Shown(content.DelayBreak > 0 && b.DelayBreakIn == 0 && paused == 0);
        if (!Held("pomodoro")) pomodoroSwitch.IsOn = content.PomodoroOn > 0;
        if (content.PomodoroOn > 0 && !Held("pomodoro"))
        {
            workTime.SetSeconds(content.PomodoroOn);
            breakTime.SetSeconds(content.PomodoroOff);
            longCheck.IsChecked = content.PomodoroLong > 0;
            if (content.PomodoroLong > 0)
            {
                longTime.SetSeconds(content.PomodoroLong);
                longEvery.Text = content.PomodoroEvery.ToString(CultureInfo.InvariantCulture);
            }
        }
        var limit = content.QuotaLimit;
        // §3.6: without a session limit an allowance opens by itself; only
        // counted sessions are started and ended by hand.
        quotaStart.Visibility = Ui.Shown(limit > 0 && content.QuotaSessions > 0 && !b.QuotaOpen && b.QuotaUsed < limit);
        quotaEnd.Visibility = Ui.Shown(content.QuotaSessions > 0 && b.QuotaOpen);
        if (!Held("allowance")) quotaSwitch.IsOn = limit > 0;
        if (limit > 0 && !Held("allowance"))
        {
            Select(quotaPer, content.QuotaPeriod.Length > 0 ? content.QuotaPeriod : "day");
            quotaRefill.Text = content.QuotaRefill.Length > 0 ? content.QuotaRefill : "00:00";
            quotaSessions.Text = content.QuotaSessions.ToString(CultureInfo.InvariantCulture);
            quotaTime.SetSeconds(limit);
        }
        quotaLabel.Text = limit > 0
            ? $"Used this {(content.QuotaPeriod.Length > 0 ? content.QuotaPeriod : "day")}: {b.QuotaUsed / 60} of {limit / 60} min"
              + (content.QuotaSessions > 0 ? $" · sessions {b.QuotaSessionsUsed} of {content.QuotaSessions}" : "")
              + (b.QuotaOpen ? " · session open" : "")
            : "";
        quotaLabel.Visibility = Ui.Shown(limit > 0);
        breakLabel.Visibility = Ui.Shown(text.Length > 0);
    }

    static bool IsInside(DependencyObject focus, DependencyObject container)
    {
        for (var d = focus; d is not null; d = Microsoft.UI.Xaml.Media.VisualTreeHelper.GetParent(d))
            if (ReferenceEquals(d, container)) return true;
        return false;
    }

    // Commands of the block's menu (apply at once) ------------------------

    async Task Start()
    {
        if (block is null) return;
        // §4.3 (owner 2026-11-20, D2): Start applies at once, without locks;
        // once on, the same button is Add locks….
        if (block.Active) await AddLocks(window, block);
        else await C.Run(["start", block.Name]);
    }

    /// <summary>The lock dialog: locks for a block, which starts it if it is off.</summary>
    public static async Task AddLocks(MainWindow window, Block b)
    {
        // R-LOCK-7: a running block takes any kind of lock, after the ones on.
        var picker = new LockPicker("stop", "stopped", LockSpec.AllKinds, relockAny: true, id: "AddLocks");
        var asked = await LockDialogs.Ask(window, b.Active ? $"Add locks to {b.Name}" : $"Start {b.Name} with locks",
            b.Active ? "New locks come after the ones already on, unlocked last. A kind it already has is a second lock of that kind, after the others. A lock that is on is never changed."
                : "It starts with the locks below. Once on, a lock is never changed; more can be added.",
            "Add locks", picker, needLock: true);
        if (asked is not var (chosen, relock, secret) || chosen.Count == 0) return;
        // R-LOCK-6: locks unlock one at a time in the order of their flags.
        if (chosen.Count > 1)
        {
            var ordered = await LockDialogs.ChooseOrder(window, chosen);
            if (ordered is null) return;
            chosen = ordered;
        }
        var (flags, lines) = LockDialogs.Lines($"block '{b.Name}'", chosen, relock, b.LockOrder); // behind the locks it has
        var (ok, _) = await window.Controller.Dialogs.ConfirmLock(lines);
        if (!ok) return;
        await window.Controller.Run(["start", b.Name, .. flags, "--yes"], secret.Length > 0 ? secret + "\n" : null);
    }

    public static async Task Unlock(MainWindow window, Block b)
    {
        var c = window.Controller;
        if (!b.CharLocked)
        {
            if (b.PasswordLocked)
            {
                var password = await c.Dialogs.AskText($"Unlock {b.Name}", "Enter the block's password.", password: true);
                if (!string.IsNullOrEmpty(password))
                    await c.Run(["unlock", b.Name], password + "\n", then: o => c.Dialogs.Message(o, "Unlocked"));
            }
            else if (b.DelaySeconds > 0 && b.DelayLeft == 0) // only a delay lock: unlocking starts its countdown
                await c.Run(["unlock", b.Name], then: o => c.Dialogs.Message(o, "Unlocking"));
            else if (b.LockSeconds > 0)
                await c.Dialogs.Message($"{b.Name} is timer-locked for {Words.Seconds(b.LockSeconds)} more: it can't be unlocked before then.", "Locked");
            return;
        }
        // R-LOCK-5: the command opens its own challenge window and reads the
        // keys typed there; the GUI only runs it.
        await c.Run(["unlock", b.Name], then: o => c.Dialogs.Message(o, "Unlocked"), timeout: TimeSpan.FromHours(6));
    }

    /// <summary>§3.4, §4.6: extends the block's timer lock (kc9k extend).</summary>
    async Task ExtendTimer()
    {
        if (block is null) return;
        var spec = new LockSpec(["timer"], "stopped") { Timer = TimerMode.For, TimerText = "30m" };
        var field = new TimerLockField(spec, allowNone: false, id: "Extend");
        var body = Ui.Column(10, Ui.Gone(), field);
        if (!await C.Dialogs.Ask($"Extend the timer lock of {block.Name}", body, "Extend", () => spec.TimerProblem() is null, w => field.Changed += w)) return;
        var flags = spec.TimerFlags();
        if (flags.Count == 0) return;
        var what = flags[0] == "--for" ? $"{spec.TimerRule.Describe(spec.TimerText)} more" : $"until {Words.Date(spec.Until()!.Value)}";
        var (ok, _) = await C.Dialogs.ConfirmLock([$"block '{block.Name}': timer lock extended, {what}"]);
        if (ok) await C.Run(["extend", block.Name, .. flags, "--yes"]);
    }

    /// <summary>§4.3: Save edits saves everything changed in the block, the
    /// waiting fields first; Discard drops it all.</summary>
    public async Task<bool> FinishDraft(string how)
    {
        if (block is null) return true;
        var name = block.Name;
        if (how == "save" && !Prefs.Current.NoActionOk.Contains(name))
        {
            var shown = C.State?.FindBlock(name + " (draft)") ?? C.State?.FindBlock(name) ?? block;
            List<string> idle = [.. shown.Lists.Where(l => !l.IsExceptions && l.Entries.Count > 0 && l.Actions.Count == 0).Select(l => l.Name),
                .. shown.PhraseSets.Where(p => p.Phrases.Count > 0 && p.Actions.Count == 0).Select(p => p.Name)];
            if (idle.Count > 0)
            {
                var (ok, never) = await C.Dialogs.AskNoAction(name, idle);
                if (!ok) return false;
                if (never)
                {
                    Prefs.Current.NoActionOk.Add(name);
                    Prefs.Current.Save();
                }
            }
        }
        if (how == "save")
        {
            foreach (var key in pending.ToList())
            {
                var commands = await (watched.TryGetValue(key, out var w) ? w.Args : external[key])();
                if (commands is null) return false;
                foreach (var c in commands)
                    if (!await C.Run(c)) return false;
                pending.Remove(key);
                external.Remove(key);
            }
        }
        else
        {
            pending.Clear();
            filled.Clear();
            external.Clear();
        }
        if (C.State?.FindBlock(name) is { Draft.Length: > 0 }) return await C.Run(["block", "draft", name, how]);
        C.Refresh();
        return true;
    }

    async Task Reveal()
    {
        var password = await C.Dialogs.AskText($"Show '{Name}'", "Its block password.", password: true);
        if (string.IsNullOrEmpty(password)) return;
        C.Session.BlockPasswords[Name] = password;
        var (s, _, _) = await C.Session.ReadStateAsync();
        if (s?.FindBlock(Name) is not { Hidden: false })
        {
            C.Session.BlockPasswords.Remove(Name);
            await C.Dialogs.Message("Wrong block password.", "Not shown");
            return;
        }
        C.Refresh();
    }

    async Task Rename()
    {
        var name = await C.Dialogs.AskText("Rename block", initial: Name);
        if (string.IsNullOrEmpty(name) || name == Name) return;
        var old = Name;
        // W57: its block password goes with it (forgotten after the read
        // if the rename is refused: no block of that name opens with it).
        if (C.Session.BlockPasswords.TryGetValue(old, out var password)) C.Session.BlockPasswords[name] = password;
        if (await C.Run(CliArgs.Typed(["block", "rename", old], name))) Name = name;
    }

    async Task Duplicate()
    {
        var name = await C.Dialogs.AskText("Duplicate block", "Name of the copy.");
        if (!string.IsNullOrEmpty(name)) await C.Run(CliArgs.Typed(["block", "duplicate", Name], name));
    }

    async Task SaveTemplate()
    {
        var name = await C.Dialogs.AskText("Save as block preset", "A name for a copy of this block, to make new blocks from.", initial: Name);
        if (!string.IsNullOrEmpty(name)) await C.Run(CliArgs.Typed(["block-preset", "save", Name], name));
    }

    /// <summary>§3.2: tick the accounts the block applies to; all (or none) means every account.</summary>
    async Task ChooseUsers()
    {
        if (block is null || state is null) return;
        var current = block.Users;
        var checks = state.Accounts.Select(a => new CheckBox { Content = a, IsChecked = current.Count == 0 || current.Contains(a) }.Named(a, "User_" + a)).ToList();
        var body = Ui.Column(6, Ui.Text("For some accounts only, its websites are blocked in their browsers by the extension and its apps closed in their sessions. Fewer accounts weakens the block, so it isn't possible while it is locked."));
        foreach (var c in checks) body.Children.Add(c);
        if (!await C.Dialogs.Ask($"Who does {block.Name} apply to?", body)) return;
        var chosen = checks.Where(c => c.IsChecked == true).Select(c => (string)c.Content).ToList();
        if (chosen.Count == 0 || state.Accounts.All(chosen.Contains)) await C.Run(["block", "users", block.Name, "all"]);
        else await C.Run(["block", "users", block.Name, .. chosen]);
    }

    /// <summary>§4.2: deleted, the page comes back to the block list; refused, the block stays open.</summary>
    async Task Delete()
    {
        var name = Name;
        var edits = block?.Draft.Length > 0 ? " Its unsaved edits are dropped too." : "";
        if (await C.Dialogs.Confirm($"Delete {name}?", "The block and its lists are removed." + edits, "Delete", destructive: true))
            await C.Run(["block", "remove", name], then: _ => { page.ShowCardsAfterDelete(); return Task.CompletedTask; });
    }

    // Websites tab -----------------------------------------------------------

    async Task CreateList(string kind)
    {
        if (kind == "phrases")
        {
            await CreatePhraseSet();
            return;
        }
        var entry = new TextBox().Named("List name", "NewListName");
        var checks = new Dictionary<string, CheckBox>();
        var boxes = Ui.Wrap(12);
        IEnumerable<(string Key, string Title)> places = kind == "exceptions" ? Tables.ListPlaces : [.. Tables.ListPlaces, Tables.AdPlace];
        foreach (var (key, label) in places)
        {
            checks[key] = new CheckBox { Content = label, IsChecked = key == "url", MinWidth = 0 }.Named(label, "NewListWhere_" + key);
            boxes.Children.Add(checks[key]);
        }
        var body = Ui.Column(10, Ui.Text("A name, and where it looks. Sites (reddit.com), URL entries and patterns (*casino*) match the URL; words (long cat) match words in the URL, title or text. One list can hold both."), entry, boxes);
        bool Valid() => entry.Text.Trim().Length > 0 && checks.Values.Any(c => c.IsChecked == true);
        if (!await C.Dialogs.Ask(kind == "exceptions" ? "New exception list" : "New blacklist", body, "Create", Valid, w =>
            {
                entry.TextChanged += (_, _) => w();
                foreach (var c in checks.Values) c.Click += (_, _) => w();
            })) return;
        List<string> flags = [.. checks.Where(c => c.Value.IsChecked == true).Select(c => "--" + c.Key)];
        // Owner 2026-12-15: no action is ticked by default.
        flags.Add(kind == "exceptions" ? "--exceptions" : "--no-action");
        await C.Run(CliArgs.Typed(["list", "create", Name], [entry.Text.Trim()], flags));
    }

    async Task CreatePhraseSet()
    {
        var entry = new TextBox { PlaceholderText = "optional" }.Named("Phrase set name", "NewPhraseSetName");
        var checks = Tables.ListPlaces.ToDictionary(p => p.Key, p => new CheckBox { Content = p.Title, IsChecked = p.Key is "title" or "text", MinWidth = 0 }.Named(p.Title, "NewPhraseWhere_" + p.Key));
        var body = Ui.Column(10, Ui.Text("A name, and where its phrases are looked for."), entry, Ui.Wrap(12, [.. checks.Values]));
        if (!await C.Dialogs.Ask("New phrase set", body, "Create")) return;
        var name = entry.Text.Trim();
        if (name.Length == 0)
        {
            // §4.3: an unnamed phrase set gets a name.
            var taken = (state?.FindBlock(Name)?.PhraseSets ?? []).Select(p => p.Name.ToLowerInvariant()).ToHashSet();
            var n = 1;
            while (taken.Contains($"phrase set {n}")) n++;
            name = $"Phrase set {n}";
        }
        await C.Run(CliArgs.Typed(["phrase-set", "create", Name], [name], [.. checks.Where(c => c.Value.IsChecked == true).Select(c => "--" + c.Key), "--no-action"]));
    }

    /// <summary>Saves a copy as a preset: lists (which, with actions or not), or automation.</summary>
    public async Task SavePreset(string kind)
    {
        var entry = new TextBox { PlaceholderText = "A name" }.Named("Preset name", "PresetName");
        var body = Ui.Column(10, Ui.Text($"A copy of the lists of {Name}, to copy into other blocks."), entry);
        var which = new RadioButtons { Header = "Which lists", SelectedIndex = 0 }.Named("Which lists", "PresetWhich");
        which.Items.Add("Both");
        which.Items.Add("Blacklists");
        which.Items.Add("Exceptions");
        var withActions = new CheckBox { Content = "Include actions?" }.Named("Include actions", "PresetActions");
        body.Children.Add(which);
        body.Children.Add(withActions);
        if (!await C.Dialogs.Ask("Save as preset", body, "Save", () => entry.Text.Trim().Length > 0, w => entry.TextChanged += (_, _) => w())) return;
        List<string> args = ["preset", "save", kind, Name, entry.Text.Trim()];
        if (which.SelectedIndex == 1) args.Add("--blacklists");
        if (which.SelectedIndex == 2) args.Add("--exceptions");
        if (withActions.IsChecked == true) args.Add("--actions");
        await C.Run(args, then: o => C.Dialogs.Message(o, "Saved"));
    }

    /// <summary>Uses a list preset on the opened block (copied in; what would
    /// weaken a locked block is refused).</summary>
    async Task FromPreset(string kind)
    {
        var names = (state?.Presets ?? []).Where(p => p.Kind == kind).Select(p => (p.Name, $"{p.Name} ({p.Kind})")).ToList();
        if (names.Count == 0)
        {
            await C.Dialogs.Message("No such presets yet: save one first.", "No presets");
            return;
        }
        var chosen = await C.Dialogs.Choose("Use a preset", "It is copied in; what would weaken a locked block is refused.", names);
        if (chosen is not null) await C.Run(["preset", "use", chosen, Name, "--kind", kind], then: o => C.Dialogs.Message(o, "Done"));
    }

    // Apps tab -----------------------------------------------------------------

    async Task PickApps()
    {
        var chosen = await AppPicker.Pick(window);
        if (chosen.Count > 0) await Cmd("add-app", chosen);
    }

    async Task PickFolder()
    {
        var path = await Files.Folder(window);
        if (path is not null) await Cmd("add-app", [path.TrimEnd('\\') + "\\"]);
    }

    async Task PickFile()
    {
        var path = await Files.Open(window, ".exe");
        if (path is not null) await Cmd("add-app", [path]);
    }

    async Task ImportFile(List<string> command)
    {
        var path = await Files.Open(window, ".txt");
        if (path is not null) await C.Run([.. command, path]);
    }

    // Breaks & allowance tab -------------------------------------------------

    async Task<bool> FieldsOk(params (string Name, CheckedField? Field)[] fields)
    {
        foreach (var (name, f) in fields)
            if (f is not null && !await f.ReadyAsync())
            {
                await C.Dialogs.Message($"{name}: {f.Problem}", "Not saved");
                return false;
            }
        return true;
    }

    // Each returns the commands for its changed fields, or null after
    // saying what is wrong.

    async Task<List<List<string>>?> QuotaArgs()
    {
        if (quotaSwitch.IsOn != true)
            return block is { QuotaLimit: > 0 } || DraftContent()?.QuotaLimit > 0 ? [["allowance", "remove", Name]] : [];
        if (!await FieldsOk(("Allowance", quotaTime), ("Sessions", quotaSessions), ("Refill", quotaRefill))) return null;
        return [["allowance", "set", Name, quotaTime.Arg(), "--per", Key(quotaPer), "--refill", Clock.Text(quotaRefill.Minute ?? 0),
            "--sessions", (quotaSessions.Value ?? 0).ToString(CultureInfo.InvariantCulture)]];
    }

    async Task<List<List<string>>?> PomodoroArgs()
    {
        if (pomodoroSwitch.IsOn != true) return [["pomodoro", "off", Name]];
        var longOn = longCheck.IsChecked == true;
        if (!await FieldsOk(("Work", workTime), ("Break", breakTime), ("Long break", longOn ? longTime : null), ("Work periods", longOn ? longEvery : null))) return null;
        List<string> args = ["pomodoro", "set", Name, workTime.Arg(), breakTime.Arg()];
        if (longOn) args.AddRange(["--long", longTime.Arg(), "--every", (longEvery.Value ?? 4).ToString(CultureInfo.InvariantCulture)]);
        return [args];
    }

    async Task<List<List<string>>?> RewardArgs()
    {
        if (rewardSwitch.IsOn != true) return [["break", "reward", Name, "off"]];
        var keep = Key(rewardKeep);
        var kept = keep == "time" ? rewardKeepTime : null;
        if (!await FieldsOk(("Break", rewardTime), ("Blocking", rewardPer), ("Kept for", kept))) return null;
        return [["break", "reward", Name, rewardTime.Arg(), "--per", rewardPer.Arg(), "--keep", kept is not null ? kept.Arg() : keep]];
    }

    async Task<List<List<string>>?> RelockArgs()
    {
        var on = relockCheck.IsChecked == true;
        if (!await FieldsOk(("Text break", on ? relockTime : null))) return null;
        return [["break", "text", Name, on ? relockTime.Arg() : "off"]];
    }

    Task<List<List<string>>?> SeeWhyArgs() =>
        Task.FromResult<List<List<string>>?>([["block", "why", Name, seeWhy.IsOn ? "on" : "off"]]);

    async Task<List<List<string>>?> DelayBreakArgs()
    {
        if (delayBreakCheck.IsChecked != true) return [["break", "delay", Name, "off"]];
        if (!await FieldsOk(("Delay break", delayBreakTime), ("Waiting", delayWaitTime))) return null;
        return [["break", "delay", Name, delayBreakTime.Arg(), delayWaitTime.Arg()]];
    }

    Block? DraftContent() => block?.Draft.Length > 0 ? state?.FindBlock(block.Draft) : null;

    // Bypass prevention tab ---------------------------------------------------

    async Task ChangeNepsis()
    {
        if (block is null || state is null) return;
        var content = (block.Draft.Length > 0 ? state.FindBlock(block.Draft) : null) ?? block;
        var asked = await NepsisDialog.Ask(window, $"Bypass prevention for {block.Name}", content.Nepsis, allowLock: false);
        if (asked is null) return;
        var args = await NepsisDialog.AcknowledgeMonkSteps(window, asked.Value.Args);
        if (args is not null) await C.Run(["bypass", "set", "--block", block.Name, .. args]);
    }

    async Task NepsisOff()
    {
        if (await C.Dialogs.Confirm("Turn bypass prevention off?", "This weakens it, so it isn't possible while the block is locked.", "Turn off"))
            await C.Run(["bypass", "off", "--block", Name]);
    }
}
