// §4.1 Overview (R-GUI-3: tasks first): what is on, until when, how locked;
// starting a block is one click away (gui/kc9k-gui.py build_dashboard).
using Kc9k.Core;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Controls;

namespace Kc9k.Gui;

public sealed class OverviewPage : IPage
{
    readonly MainWindow window;
    readonly TextBlock status, headline, detail, desktop, deviceLine, topEmpty;
    readonly WrapPanel devicePills;
    readonly DropDownButton start;
    readonly Button escapeHatch;
    readonly MenuFlyout startMenu = new();
    readonly StatTile tileSites, tileApps;
    readonly StackPanel onNow = Ui.Column(0);
    readonly TopChart top = new();
    GuiState? state;

    public string Area => "dashboard";
    public UIElement View { get; }

    public OverviewPage(MainWindow window)
    {
        this.window = window;
        // SPEC §4 Layout (owner 2026-12-18, G1): the hero says the state in a
        // word, then the headline; "On now" rows; Monk mode and Frozen
        // Chicken as two tiles; "Today" below.
        status = Ui.Text("", "CaptionTextBlockStyle").Id("Status");
        status.FontWeight = Microsoft.UI.Text.FontWeights.SemiBold;
        status.Foreground = Theme.Brush("Kc9kAccentText");
        headline = Ui.Text("", "SubtitleTextBlockStyle").Id("Headline");
        detail = Ui.Dim("").Id("HeadlineDetail");
        start = new DropDownButton { Content = "Start a block", Flyout = startMenu, Style = Theme.Style("AccentButtonStyle") }
            .Named("Start a block", "StartBlock");
        start.VerticalAlignment = VerticalAlignment.Center;
        devicePills = new WrapPanel { HorizontalSpacing = 6 };
        deviceLine = Ui.Note("").Id("DeviceLine");
        deviceLine.Visibility = Visibility.Collapsed;
        var hero = Ui.Card(Ui.Side(Ui.Column(4, status, headline, detail, devicePills, deviceLine), start), "Kc9kHero");

        desktop = Ui.Dim("");
        desktop.Visibility = Visibility.Collapsed;

        tileSites = new StatTile("on websites", "TileSites");
        tileApps = new StatTile("in apps", "TileApps");
        topEmpty = Ui.Dim("Nothing recorded today yet.");
        var today = new Grid { ColumnSpacing = 24 };
        today.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
        today.ColumnDefinitions.Add(new ColumnDefinition { Width = new GridLength(1, GridUnitType.Star) });
        var chart = Ui.Column(4, top, topEmpty);
        chart.VerticalAlignment = VerticalAlignment.Center;
        Grid.SetColumn(chart, 1);
        today.Children.Add(Ui.Column(12, tileSites, tileApps));
        today.Children.Add(chart);

        // Testing builds only (kc9k escape-hatch): one click makes every block
        // inactive and lifts every lock. Hidden unless gui-state says kc9k has it.
        escapeHatch = Ui.Button("Escape hatch", () => _ = window.Controller.Run(["escape-hatch"]), "EscapeHatch", glyph: Glyphs.Unlock);
        escapeHatch.Visibility = Visibility.Collapsed;
        var tiles = new Grid { ColumnSpacing = 12 };
        foreach (var (title, glyph, id, act, i) in new (string, string, string, Action, int)[]
                 {
                     ("Monk mode", Glyphs.Monk, "QuickMonk", () => _ = Actions.MonkMode(window), 0),
                     ("Frozen Chicken", Glyphs.Snow, "QuickFreeze", () => window.OpenMode(Tables.FrozenChicken), 1),
                 })
        {
            tiles.ColumnDefinitions.Add(new ColumnDefinition { Width = new GridLength(1, GridUnitType.Star) });
            var tile = Tile(title, glyph, act).Named(title, id);
            Grid.SetColumn(tile, i);
            tiles.Children.Add(tile);
        }

        View = Ui.Page(Ui.Column(20,
            Ui.PageHeader("Overview", "What is on now, and how it is locked."),
            hero, desktop,
            Ui.Section("On now", onNow),
            tiles,
            Ui.Section("Today", today),
            Ui.Wrap(8, escapeHatch)));
    }

    /// <summary>A tile: a button drawn as a card, its icon, title and a chevron.</summary>
    static Button Tile(string title, string glyph, Action act)
    {
        var grid = new Grid { ColumnSpacing = 12 };
        grid.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
        grid.ColumnDefinitions.Add(new ColumnDefinition { Width = new GridLength(1, GridUnitType.Star) });
        grid.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
        var text = Ui.Strong(title);
        text.VerticalAlignment = VerticalAlignment.Center;
        var chevron = Ui.Icon(Glyphs.ChevronRight, 12);
        Grid.SetColumn(text, 1);
        Grid.SetColumn(chevron, 2);
        grid.Children.Add(Ui.Icon(glyph, 20));
        grid.Children.Add(text);
        grid.Children.Add(chevron);
        var button = new Button
        {
            Content = grid, HorizontalAlignment = HorizontalAlignment.Stretch, HorizontalContentAlignment = HorizontalAlignment.Stretch,
            Padding = new Thickness(18, 16, 18, 16), CornerRadius = new CornerRadius(12),
            Background = Theme.Brush("CardBackgroundFillColorDefaultBrush"), BorderBrush = Theme.Brush("CardStrokeColorDefaultBrush"),
        };
        button.Click += (_, _) => act();
        return button;
    }

    public void Update(GuiState s)
    {
        state = s;
        desktop.Text = s.DesktopWarning;
        desktop.Visibility = s.DesktopWarning.Length > 0 ? Visibility.Visible : Visibility.Collapsed;
        escapeHatch.Visibility = s.EscapeHatch ? Visibility.Visible : Visibility.Collapsed;
        var blocks = s.RealBlocks.ToList();
        var active = blocks.Where(b => b.Active).ToList();
        var locked = active.Where(b => b.Held || b.LockSeconds > 0 || b.CharLocked || b.PasswordLocked || b.RestartLocked).ToList();
        status.Text = locked.Count > 0 ? "Protected" : active.Count > 0 ? "On" : "Nothing on";

        // The headline: how many are on, how many locked, and the longest lock.
        if (active.Count == 0)
        {
            headline.Text = "Nothing is on right now";
            detail.Text = blocks.Count > 0 ? "Start a block to keep sites and apps away."
                : "Make a block first: the sites, words and apps to keep away.";
        }
        else
        {
            headline.Text = $"{Words.Plural(active.Count, "block")} on" + (locked.Count > 0 ? $" · {locked.Count} locked" : "");
            var longest = active.MaxBy(b => b.LockSeconds)!;
            if (longest.LockSeconds > 0)
                detail.Text = $"{longest.Name} is timer-locked until {Words.Date(DateTime.Now.AddSeconds(longest.LockSeconds))} ({Words.Seconds(longest.LockSeconds)}).";
            else if (locked.Count > 0)
                detail.Text = $"{string.Join(", ", locked.Select(b => b.Name))}: locked until unlocked.";
            else
                detail.Text = "Nothing is locked: any block can be stopped.";
        }

        startMenu.Items.Clear();
        var off = blocks.Where(b => !b.Active).ToList();
        foreach (var b in off)
        {
            var item = new MenuFlyoutItem { Text = b.Name };
            item.Click += (_, _) => _ = window.Controller.Run(["start", b.Name]);
            startMenu.Items.Add(item);
        }
        // §4.2 modes: a mode's blocks switched on at once.
        var modesOff = s.Modes.Where(m => !m.Monk && m.Blocks.Count > 0 && m.On < m.Blocks.Count).ToList();
        if (off.Count > 0 && modesOff.Count > 0) startMenu.Items.Add(new MenuFlyoutSeparator());
        foreach (var m in modesOff)
        {
            var item = new MenuFlyoutItem { Text = $"Mode: {m.Name} ({Words.Plural(m.Blocks.Count, "block")})" };
            item.Click += (_, _) => _ = window.Controller.Run(["mode", "on", m.Name]);
            startMenu.Items.Add(item);
        }
        if (off.Count > 0 || modesOff.Count > 0) startMenu.Items.Add(new MenuFlyoutSeparator());
        var create = new MenuFlyoutItem { Text = "New block…", Icon = new FontIcon { Glyph = Glyphs.Add } };
        create.Click += (_, _) => _ = Actions.CreateBlock(window);
        startMenu.Items.Add(create);
        start.Content = off.Count > 0 || modesOff.Count > 0 ? "Start a block" : "New block";

        devicePills.Children.Clear();
        if (s.FreezeSeconds > 0) devicePills.Children.Add(Ui.Pill(new($"Frozen Chicken {Words.Seconds(s.FreezeSeconds)}", PillKind.Locked)));
        if (s.MonkSeconds > 0) devicePills.Children.Add(Ui.Pill(new($"Monk mode {Words.Seconds(s.MonkSeconds)}", PillKind.Locked)));
        else if (s.Modes.FirstOrDefault(m => m.Monk) is { Active: true, TodayWindows.Count: > 0 } monk)
            devicePills.Children.Add(Ui.Pill(new("Monk mode today " + string.Join(", ", monk.TodayWindows), PillKind.Lifted)));

        onNow.Children.Clear();
        if (active.Count == 0) onNow.Children.Add(Ui.Dim("No block is on."));
        foreach (var b in active)
        {
            var extra = new List<string>();
            if (b.TodayWindows.Count > 0) extra.Add("today: " + string.Join(", ", b.TodayWindows));
            if (b.QuotaLimit > 0) extra.Add($"allowance {b.QuotaUsed / 60} of {b.QuotaLimit / 60} min");
            // §4.1 break status and ladder positions (W31).
            if (b.PausedSeconds > 0) extra.Add($"on a break for {Words.Seconds(b.PausedSeconds)}");
            else if (b.OnBreak) extra.Add("on a Pomodoro break");
            if (b.Words.Ladder.Length > 0) extra.Add(b.Words.Ladder);
            var texts = Ui.Column(2, Ui.Strong(b.Name));
            if (extra.Count > 0) texts.Children.Add(Ui.Note(string.Join(" · ", extra)));
            var pills = Ui.Pills(b.Words.Pills.Select(p => p.ToPill()).Where(p => p.Kind != PillKind.On));
            pills.VerticalAlignment = VerticalAlignment.Center;
            var chevron = Ui.Icon(Glyphs.Next, 12);
            var grid = Ui.Side(texts, Ui.Row(12, pills, chevron));
            var row = new Button
            {
                Content = grid, HorizontalAlignment = HorizontalAlignment.Stretch, HorizontalContentAlignment = HorizontalAlignment.Stretch,
                Background = new Microsoft.UI.Xaml.Media.SolidColorBrush(Microsoft.UI.Colors.Transparent), BorderThickness = new Thickness(0),
                Padding = new Thickness(4, 10, 4, 10),
            };
            row.Named($"{b.Name}: {b.Words.Summary}", "OnNow_" + b.Name);
            row.Click += (_, _) => window.OpenBlock(b.Name);
            onNow.Children.Add(row);
        }

        if (s.Strict) devicePills.Children.Add(Ui.Pill(new("Strict mode on", PillKind.Locked)));
        if (s.NoEscape) devicePills.Children.Add(Ui.Pill(new("No-escape on", PillKind.Locked)));
        deviceLine.Text = s.NepsisLadder.Length > 0 ? "Global " + s.NepsisLadder : "";
        deviceLine.Visibility = Ui.Shown(s.NepsisLadder.Length > 0);
        if (window.Controller.Stats is { } stats) UpdateStats(stats);
    }

    public void UpdateStats(StatsOutput stats)
    {
        // Today's words from the CLI (stats --json today, W60 (12)).
        tileSites.Set(stats.Enabled ? stats.Today.SitesWords : "off");
        tileApps.Set(stats.Enabled ? stats.Today.AppsWords : "off");
        var items = stats.Today.Top;
        top.SetItems(items);
        top.Visibility = items.Count > 0 ? Visibility.Visible : Visibility.Collapsed;
        topEmpty.Visibility = items.Count > 0 ? Visibility.Collapsed : Visibility.Visible;
        topEmpty.Text = stats.Enabled ? "Nothing recorded today yet." : "Statistics are off. Turn them on in Statistics.";
    }
}
