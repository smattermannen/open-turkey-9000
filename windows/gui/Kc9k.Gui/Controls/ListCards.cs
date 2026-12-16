// §4.3 one website list or phrase set of an opened block, on its own card
// (the GTK GUI's ListCard, PhraseSetCard, PhraseEditor): where it looks, what
// it does, its numbers for page text, its entries. Every change runs a kc9k
// command on the opened block, which the controller sends to its draft.
using System.Globalization;
using Kc9k.Core;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Controls;

namespace Kc9k.Gui;

public abstract partial class ActionCard : UserControl
{
    protected readonly MainWindow Window;
    protected readonly Func<string> Block;
    protected bool Filling;
    protected readonly TextBlock TitleText = Ui.Strong("");
    protected readonly TextBlock TitleNote = Ui.Note("");
    protected readonly Dictionary<string, CheckBox> PlaceChecks = [];
    protected readonly Dictionary<string, CheckBox> ActionChecks = [];
    protected readonly Dictionary<string, (Grid Row, TextBlock Label)> ParamRows = [];
    protected readonly CheckBox TestCheck;
    protected readonly StackPanel Body = Ui.Column(10);
    /// <summary>Owner 2026-12-15: behind one Actions button: where it looks
    /// and every action.</summary>
    protected readonly StackPanel ActionsPanel = Ui.Column(10);
    protected readonly string Id;

    protected abstract string ItemName { get; }
    protected abstract List<ListAction> Actions { get; }
    protected abstract string Kind { get; } // list, phrase-set
    protected abstract List<string> Command(params string[] args);

    protected ActionCard(MainWindow window, Func<string> block, string id, bool exceptions)
    {
        Window = window;
        Block = block;
        Id = id;
        Content = Ui.Card(Body);
        var top = new Grid { ColumnSpacing = 8 };
        top.ColumnDefinitions.Add(new ColumnDefinition { Width = new GridLength(1, GridUnitType.Star) });
        top.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
        top.Children.Add(Ui.Row(10, TitleText, TitleNote));
        var buttons = Ui.Row(4, Ui.Button("Rename…", () => _ = Rename(), id + "_Rename"), Ui.Button("Delete…", () => _ = Delete(), id + "_Delete"));
        Grid.SetColumn(buttons, 1);
        top.Children.Add(buttons);
        Body.Children.Add(top);

        // §3.2: the scope boxes say where each entry is matched.
        var places = Ui.Wrap(14, Ui.Text("Looks at:"));
        IEnumerable<(string Key, string Title)> scopes = exceptions || Kind == "phrase-set" ? Tables.ListPlaces : [.. Tables.ListPlaces, Tables.AdPlace];
        foreach (var (key, title) in scopes)
        {
            var check = new CheckBox { Content = title, MinWidth = 0 }.Named($"{title}: where {(Kind == "list" ? "the list" : "the phrase set")} looks", $"{id}_Where_{key}");
            check.Click += (_, _) => { if (!Filling) _ = Window.Controller.Run(Command("scope", key, check.IsChecked == true ? "on" : "off")); };
            PlaceChecks[key] = check;
            places.Children.Add(check);
        }
        if (exceptions) Body.Children.Add(places);
        else
        {
            ActionsPanel.Children.Add(places);
            var expander = new Expander
            {
                Header = Ui.Text("Actions"),
                Content = ActionsPanel,
                HorizontalAlignment = HorizontalAlignment.Stretch,
                HorizontalContentAlignment = HorizontalAlignment.Stretch,
            }.Named("Actions", id + "_Actions");
            Body.Children.Add(expander);
        }

        TestCheck = new CheckBox { Content = "Test mode" }.Named("Test mode", id + "_Test");
        TestCheck.Tip("Turning it on weakens the block.");
        TestCheck.Click += (_, _) => { if (!Filling) _ = Window.Controller.Run(Command("test", TestCheck.IsChecked == true ? "on" : "off")); };
        if (!exceptions)
        {
            Body.Children.Add(TestCheck);
            var actions = Ui.Wrap(12);
            foreach (var a in Tables.SiteActions)
            {
                var check = new CheckBox { Content = a.Title, MinWidth = 150 }.Named(a.Title, $"{id}_Action_{a.Key}");
                check.Click += (_, _) => { if (!Filling) _ = ToggleAction(a.Key, check.IsChecked == true); };
                ActionChecks[a.Key] = check;
                actions.Children.Add(check);
            }
            ActionsPanel.Children.Add(actions);
            foreach (var name in Tables.ParamActions)
            {
                var label = Ui.Text("", wrap: false);
                var row = new Grid { ColumnSpacing = 8, Visibility = Visibility.Collapsed };
                row.ColumnDefinitions.Add(new ColumnDefinition { Width = new GridLength(1, GridUnitType.Star) });
                row.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
                row.Children.Add(label);
                var change = Ui.Button("Change…", () => _ = AskSettings(name), $"{id}_Param_{name}");
                Grid.SetColumn(change, 1);
                row.Children.Add(change);
                ParamRows[name] = (row, label);
                Body.Children.Add(row);
            }
        }
    }

    protected void FillCommon(List<string> where, bool test)
    {
        foreach (var (key, check) in PlaceChecks) check.IsChecked = where.Contains(key);
        TestCheck.IsChecked = test;
        var actions = Actions.ToDictionary(a => a.Action);
        foreach (var (key, check) in ActionChecks) check.IsChecked = actions.ContainsKey(key);
        foreach (var (name, (row, label)) in ParamRows)
        {
            row.Visibility = actions.ContainsKey(name) ? Visibility.Visible : Visibility.Collapsed;
            if (actions.TryGetValue(name, out var a)) label.Text = SettingsText(name, a);
        }
    }

    public static string SettingsText(string name, ListAction a) => name switch
    {
        "redirect" => $"Opens {a.Param}",
        "image" => "Shows your picture",
        "monk" => $"Monk mode for {Words.Minutes(a.Minutes)}",
        "mode" => $"Runs {a.Param} for {Words.Minutes(a.Minutes)}, locked",
        "custom" => Words.CustomWords(a.Param) is { Length: > 0 } c ? c : "Custom action",
        _ => (name == "logout" ? "Logs out" : "Shuts down") + (a.Minutes > 0 ? $" for {Words.Minutes(a.Minutes)}" : " once"),
    };

    async Task ToggleAction(string name, bool on)
    {
        if (on && Tables.ParamActions.Contains(name))
        {
            await AskSettings(name);
            return;
        }
        await Window.Controller.Run(Command("action", name, on ? "on" : "off"));
    }

    /// <summary>Asks for an action's address, picture or time and turns it on
    /// with them (or changes them). Cancelling leaves it as it was.</summary>
    protected async Task AskSettings(string name)
    {
        var c = Window.Controller;
        var current = Actions.FirstOrDefault(a => a.Action == name) ?? new ListAction();
        List<string>? args = null;
        switch (name)
        {
            case "redirect":
                var url = await c.Dialogs.AskText("Open another page", "The address to open instead, starting with https://.",
                    initial: current.Param.Length > 0 ? current.Param : "https://",
                    problem: t => System.Text.RegularExpressions.Regex.IsMatch(t, @"^https?://[^\s/?#]+\S*$") ? null : "An address such as https://example.com.");
                if (!string.IsNullOrEmpty(url)) args = ["--url", url];
                break;
            case "image":
                var path = await Files.Open(Window, Files.Pictures);
                if (path is not null) args = ["--image", path];
                break;
            case "mode":
                var chosen = await Asks.ModeRun(Window, "Run a mode", current.Param, current.Minutes > 0 ? current.Minutes : 60);
                if (chosen is { } m && await c.Dialogs.AcknowledgeNoConfirmation("This action"))
                    args = ["--target", m.Mode, "--for", $"{m.Minutes}m", "--no-confirm-ok"];
                break;
            case "custom":
                var items = await Asks.Custom(Window, "Custom action", CustomEditor.FromJson(current.Param));
                if (items is not null) args = [.. items.SelectMany(i => new[] { "--custom", i })];
                break;
            default:
                var (title, detail, minimum, initial) = name switch
                {
                    "monk" => ("Monk mode", "The browser closes and every website is blocked, locked, and the internet connection is cut, for this long.", 1, 60),
                    "logout" => ("Log out", "The browser closes and you are logged out. With a time, you stay logged out that long; with 0, just once.", 0, 0),
                    _ => ("Shut down", "The browser closes and the computer shuts down. With a time, it stays off that long; with 0, just once.", 0, 0),
                };
                var rule = new DurationRule
                {
                    Minimum = Math.Max(minimum * 60, 60),
                    Maximum = name == "monk" ? 30 * 86400 : 86400,
                    Zero = name == "monk" ? null : "Just once",
                    WhyMax = name == "monk" ? "" : "It goes through Frozen Chicken, which lasts at most a week.",
                };
                var seconds = await c.Dialogs.AskDuration(title, detail, (current.Minutes > 0 ? current.Minutes : initial) * 60L, rule,
                    name == "monk" ? [3600, 86400] : [3600, 8 * 3600]);
                if (seconds is long s)
                {
                    args = s > 0 ? ["--for", $"{s / 60}m"] : [];
                    if (name == "monk")
                        args = await c.Dialogs.AcknowledgeNoConfirmation("This action") ? [.. args, "--no-confirm-ok"] : null;
                }
                break;
        }
        if (args is null)
        {
            Refill(); // untick the box again
            return;
        }
        await c.Run(Command(["action", name, "on", .. args]));
    }

    protected abstract void Refill();

    async Task Rename()
    {
        var name = await Window.Controller.Dialogs.AskText(Kind == "list" ? "Rename list" : "Rename phrase set", initial: ItemName);
        if (!string.IsNullOrEmpty(name) && name != ItemName) await Window.Controller.Run(CliArgs.Typed(Command("rename"), name));
    }

    async Task Delete()
    {
        var what = Kind == "list" ? "list" : "phrase set";
        var detail = Kind == "list" ? "Its entries go with it. Deleting a blacklist weakens the block." : "Its phrases go with it. Deleting one with phrases weakens the block.";
        if (await Window.Controller.Dialogs.Confirm($"Delete the {what} {ItemName}?", detail, "Delete", destructive: true))
            await Window.Controller.Run(Command("delete"));
    }

    /// <summary>Runs each change in turn, one command at a time.</summary>
    protected async Task RunAll(IEnumerable<List<string>> commands)
    {
        foreach (var command in commands)
            if (!await Window.Controller.Run(command)) return;
    }

    /// <summary>§4.3 (owner 2026-12-15): changed numbers wait for the
    /// block's Save edits.</summary>
    protected BlockView Edits => Window.Blocks.Block;
    protected string NumbersKey => "numbers:" + Id;
    protected abstract List<List<string>> NumbersArgs();

    protected void NumbersEdited()
    {
        if (Filling) return;
        Edits.FormEdit(NumbersKey, NumbersArgs().Count > 0 ? () => Task.FromResult<List<List<string>>?>(NumbersArgs()) : null);
    }
}

/// <summary>One website list (blacklist or exceptions).</summary>
public sealed partial class ListCard : ActionCard
{
    WebList data;
    readonly EditableList entries;
    readonly StackPanel thresholds;
    readonly Grid numbers = new() { ColumnSpacing = 8, RowSpacing = 4 };
    readonly Dictionary<string, (NumberBox Distinct, NumberBox Hits, NumberBox Rate)> spins = [];
    readonly Dictionary<string, CheckBox> adChecks = [];
    readonly Panel adRow = Ui.Wrap(14, Ui.Text("Ad networks:"));

    protected override string ItemName => data.Name;
    protected override List<ListAction> Actions => data.Actions;
    protected override string Kind => "list";
    public string ListName => data.Name;

    protected override List<string> Command(params string[] args) => ["list", args[0], Block(), data.Name, .. args[1..]];

    public ListCard(MainWindow window, Func<string> block, WebList list)
        : base(window, block, "List_" + list.Name.Replace(' ', '_'), list.IsExceptions)
    {
        data = list;
        thresholds = Ui.Column(6);
        numbers.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
        for (var i = 0; i < 3; i++) numbers.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
        thresholds.Children.Add(numbers);
        if (!list.IsExceptions)
        {
            // §3.9: with Ads ticked, the ad groups it blocks.
            foreach (var (key, title) in Tables.AdGroups)
            {
                var check = new CheckBox { Content = title, MinWidth = 0 }.Named(title, $"{Id}_AdGroup_{key}");
                check.Click += (_, _) =>
                {
                    if (Filling) return;
                    var stored = data.Entries.FirstOrDefault(e => string.Equals(e, key, StringComparison.OrdinalIgnoreCase)) ?? key;
                    _ = Window.Controller.Run(CliArgs.Typed(Command(check.IsChecked == true ? "add" : "remove"), stored));
                };
                adChecks[key] = check;
                adRow.Children.Add(check);
            }
            ActionsPanel.Children.Insert(1, adRow);
            Body.Children.Add(thresholds);
        }
        entries = new EditableList("", "reddit.com  *casino*  casino",
            values => Window.Controller.Run(CliArgs.Typed(Command("add"), values)),
            (value, _) => Window.Controller.Run(CliArgs.Typed(Command("remove"), value)),
            () => Files.ImportIntoList(Window, Block(), data.Name),
            () => Files.Export(Window, ["list", "export", Block(), data.Name], data.Name),
            searchBox: true, hidden: true, multi: true, sizeKey: "website list", id: Id + "_Entries", showTitle: false);
        Body.Children.Add(entries);
        Update(list);
    }

    public void Update(WebList list)
    {
        data = list;
        Refill();
    }

    protected override void Refill()
    {
        Filling = true;
        try
        {
            TitleText.Text = data.Name;
            TitleNote.Text = $"{(data.IsExceptions ? "exceptions" : "blacklist")} · {Words.Plural(data.Entries.Count, "entry", "entries")}";
            FillCommon(data.Where, data.Test);
            var words = data.Where.Contains("title") || data.Where.Contains("text");
            TestCheck.Visibility = words ? Visibility.Visible : Visibility.Collapsed;
            thresholds.Visibility = data.Where.Contains("text") && !data.IsExceptions ? Visibility.Visible : Visibility.Collapsed;
            FillNumbers();
            var ads = data.Where.Contains("ads");
            adRow.Visibility = ads && adChecks.Count > 0 ? Visibility.Visible : Visibility.Collapsed;
            foreach (var (key, check) in adChecks)
                check.IsChecked = data.Entries.Any(e => string.Equals(e, key, StringComparison.OrdinalIgnoreCase));
            entries.SetItems(ads ? data.Entries.Where(e => !adChecks.ContainsKey(e.ToLowerInvariant())) : data.Entries, Block());
        }
        finally { Filling = false; }
    }

    void FillNumbers()
    {
        var actions = data.Actions.Where(a => Tables.SiteActions.Any(s => s.Key == a.Action)).ToList();
        var key = string.Join("|", actions.Select(a => $"{a.Action}:{a.Distinct}:{a.Hits}:{a.Rate}"));
        if ((string?)numbers.Tag == key || Edits.IsPending(NumbersKey)) return;
        numbers.Tag = key;
        numbers.Children.Clear();
        numbers.RowDefinitions.Clear();
        spins.Clear();
        numbers.RowDefinitions.Add(new RowDefinition());
        foreach (var (text, col) in new[] { ("Different", 1), ("In all", 2), ("Rate %", 3) })
        {
            var h = Ui.Note(text);
            Grid.SetColumn(h, col);
            numbers.Children.Add(h);
        }
        var row = 1;
        foreach (var a in actions)
        {
            numbers.RowDefinitions.Add(new RowDefinition());
            var title = Tables.SiteActions.First(s => s.Key == a.Action).Title;
            var label = Ui.Text(title);
            label.VerticalAlignment = VerticalAlignment.Center;
            Grid.SetRow(label, row);
            numbers.Children.Add(label);
            NumberBox Box(double value, double min, double max, double step, string what, int col)
            {
                var b = new NumberBox { Value = value, Minimum = min, Maximum = max, SmallChange = step, SpinButtonPlacementMode = NumberBoxSpinButtonPlacementMode.Compact, Width = 110 };
                b.Named($"{title}: {what}", $"{Id}_{what}_{a.Action}");
                b.ValueChanged += (_, _) => NumbersEdited();
                Grid.SetRow(b, row);
                Grid.SetColumn(b, col);
                numbers.Children.Add(b);
                return b;
            }
            spins[a.Action] = (Box(Math.Max(a.Distinct, 1), 1, 1000, 1, "Different", 1), Box(Math.Max(a.Hits, 1), 1, 1000, 1, "In all", 2),
                Box(a.Rate / 10.0, 0, 100, 0.1, "Rate", 3));
            row++;
        }
    }

    protected override List<List<string>> NumbersArgs()
    {
        var current = data.Actions.ToDictionary(a => a.Action);
        var changes = new List<List<string>>();
        foreach (var (name, (distinct, hits, rate)) in spins)
        {
            if (!current.TryGetValue(name, out var a)) continue;
            if (!double.IsNaN(distinct.Value) && (int)distinct.Value != Math.Max(a.Distinct, 1))
                changes.Add(Command("threshold", name, ((int)distinct.Value).ToString(CultureInfo.InvariantCulture)));
            if (!double.IsNaN(hits.Value) && (int)hits.Value != Math.Max(a.Hits, 1))
                changes.Add(Command("hits", name, ((int)hits.Value).ToString(CultureInfo.InvariantCulture)));
            var tenths = double.IsNaN(rate.Value) ? 0 : (int)Math.Round(rate.Value * 10);
            if (tenths != a.Rate)
                changes.Add(Command("rate", name, tenths > 0 ? (tenths / 10.0).ToString("0.#", CultureInfo.InvariantCulture) : "off"));
        }
        return changes;
    }
}

/// <summary>One phrase set (§4.3): its phrases, edited in the phrase editor inside the card.</summary>
public sealed partial class PhraseSetCard : ActionCard
{
    PhraseSet data;
    readonly EditableList entries;
    readonly PhraseEditor editor;
    readonly StackPanel editorBox;
    readonly Button addButton, deleteButton;
    readonly Grid numbers = new() { ColumnSpacing = 8, RowSpacing = 4 };
    readonly StackPanel thresholds;
    readonly Dictionary<string, NumberBox> spins = [];
    /// <summary>The stored phrase in the editor; or newName, the place of a new one.</summary>
    Phrase? editing;
    string? newName;
    /// <summary>New phrases waiting for Save edits, by place (their first name).</summary>
    readonly Dictionary<string, Phrase> pendingNew = [];
    string? savedAs;
    const string NotSaved = " (not saved)";

    protected override string ItemName => data.Name;
    protected override List<ListAction> Actions => data.Actions;
    protected override string Kind => "phrase-set";
    public string SetName => data.Name;

    protected override List<string> Command(params string[] args) => ["phrase-set", args[0], Block(), data.Name, .. args[1..]];

    public PhraseSetCard(MainWindow window, Func<string> block, PhraseSet set)
        : base(window, block, "Phrases_" + set.Name.Replace(' ', '_'), false)
    {
        data = set;
        numbers.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
        numbers.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
        thresholds = Ui.Column(6, numbers);
        Body.Children.Add(thresholds);
        entries = new EditableList("", "", _ => Task.CompletedTask, (value, _) => RemoveRow(value),
            () => ImportInto(),
            () => Files.Export(Window, ["phrase-set", "export", Block(), data.Name], data.Name),
            searchBox: true, hidden: true, split: EditableList.Whole, entryBox: false, multi: true,
            sizeKey: "phrase set", id: Id + "_Phrases", showTitle: false);
        entries.Activated += text => _ = EditPhrase(text);
        Body.Children.Add(entries);
        // Owner 2026-12-16: a phrase is made only with Add phrase, which opens
        // the editor on a new phrase named Phrase N; like every edit in a block
        // it is stored by Save edits.
        addButton = Ui.Button("Add phrase", () => _ = AddPhrase(), Id + "_AddPhrase");
        Body.Children.Add(addButton);
        editor = new PhraseEditor(Id);
        editor.Changed += EditorChanged;
        deleteButton = Ui.Button("Delete phrase", () => _ = RemoveLoaded(), Id + "_DeletePhrase");
        editorBox = Ui.Column(8, editor, Ui.Row(6, deleteButton));
        Body.Children.Add(editorBox);
        Update(set);
        ShowMode();
    }

    public void Update(PhraseSet set)
    {
        data = set;
        Refill();
    }

    protected override void Refill()
    {
        Filling = true;
        try
        {
            TitleText.Text = data.Name;
            TitleNote.Text = $"phrase set · {Words.Plural(data.Phrases.Count, "phrase")}";
            FillCommon(data.Where, data.Test);
            FillNumbers();
            // Owner 2026-12-15: the set lists its phrases by name; new ones not
            // saved yet follow, marked (gone once saved or discarded).
            var gone = pendingNew.Keys.Where(k => !Edits.IsPending(NewKey(k))).ToList();
            foreach (var place in gone) pendingNew.Remove(place);
            ListPhrases();
            // A new phrase saved: keep editing it, never a copy; discarded: the editor closes.
            if (editing is null && newName is not null && gone.Contains(newName))
            {
                editing = savedAs is null ? null : data.Phrases.FirstOrDefault(p => PhraseText.Key(p.Text) == savedAs);
                newName = null;
                if (editing is not null) editor.Load(editing);
                ShowMode();
            }
            else if (editing is not null)
            {
                var texts = data.Phrases.GroupBy(p => PhraseText.Key(p.Text)).ToDictionary(g => g.Key, g => g.First());
                var current = (savedAs is not null ? texts.GetValueOrDefault(savedAs) : null) ?? texts.GetValueOrDefault(PhraseText.Key(editing.Text));
                if (current is null)
                {
                    editing = null;
                    savedAs = null;
                }
                else editing = current;
                ShowMode();
            }
            EditorChanged(editor.Text);
        }
        finally { Filling = false; }
    }

    void FillNumbers()
    {
        var actions = data.Actions.Where(a => Tables.SiteActions.Any(s => s.Key == a.Action)).ToList();
        var key = string.Join("|", actions.Select(a => $"{a.Action}:{a.Distinct}"));
        if ((string?)numbers.Tag == key || Edits.IsPending(NumbersKey)) return;
        numbers.Tag = key;
        numbers.Children.Clear();
        numbers.RowDefinitions.Clear();
        spins.Clear();
        var row = 0;
        foreach (var a in actions)
        {
            numbers.RowDefinitions.Add(new RowDefinition());
            var title = Tables.SiteActions.First(s => s.Key == a.Action).Title;
            var label = Ui.Text(title);
            label.VerticalAlignment = VerticalAlignment.Center;
            Grid.SetRow(label, row);
            numbers.Children.Add(label);
            var b = new NumberBox { Value = Math.Max(a.Distinct, 1), Minimum = 1, Maximum = 1000, SpinButtonPlacementMode = NumberBoxSpinButtonPlacementMode.Compact, Width = 110 };
            b.Named($"{title}: different phrases", $"{Id}_Different_{a.Action}");
            b.ValueChanged += (_, _) => NumbersEdited();
            Grid.SetRow(b, row);
            Grid.SetColumn(b, 1);
            numbers.Children.Add(b);
            spins[a.Action] = b;
            row++;
        }
        thresholds.Visibility = actions.Count > 0 ? Visibility.Visible : Visibility.Collapsed;
    }

    protected override List<List<string>> NumbersArgs()
    {
        var current = data.Actions.ToDictionary(a => a.Action);
        return [.. spins.Where(s => current.ContainsKey(s.Key) && !double.IsNaN(s.Value.Value) && (int)s.Value.Value != Math.Max(current[s.Key].Distinct, 1))
            .Select(s => Command("threshold", s.Key, ((int)s.Value.Value).ToString(CultureInfo.InvariantCulture)))];
    }

    string NewKey(string place) => $"newphrase:{Id}:{place}";

    void ListPhrases() =>
        entries.SetItems(data.Phrases.Select(PhraseText.Shown).Concat(pendingNew.Select(p => (p.Value.Name.Length > 0 ? p.Value.Name : p.Key) + NotSaved)), Block());

    /// <summary>Whether the editor holds a new phrase typed only in part (one that
    /// reads as a phrase waits for Save edits, as every change).</summary>
    bool Unsaved() => editing is null && newName is not null && !pendingNew.ContainsKey(newName) && editor.WordSets().Any(s => s.Terms.Count > 0);

    /// <summary>The phrase a row of the list stands for (its name, or its text).</summary>
    Phrase? Named(string? value) => data.Phrases.FirstOrDefault(p => PhraseText.Shown(p) == value);

    /// <summary>The place of the unsaved new phrase a row stands for, or null.</summary>
    string? PendingNamed(string? value)
    {
        if (value is null || !value.EndsWith(NotSaved, StringComparison.Ordinal)) return null;
        var shown = value[..^NotSaved.Length];
        return pendingNew.FirstOrDefault(p => (p.Value.Name.Length > 0 ? p.Value.Name : p.Key) == shown).Key;
    }

    /// <summary>Forgets an unsaved new phrase (no command: it was never run).</summary>
    void DropNew(string place)
    {
        pendingNew.Remove(place);
        Edits.FormEdit(NewKey(place), null);
        if (newName == place) newName = null;
        ShowMode();
        ListPhrases();
    }

    Task RemoveRow(string value)
    {
        if (PendingNamed(value) is { } place)
        {
            DropNew(place);
            return Task.CompletedTask;
        }
        return Window.Controller.Run(CliArgs.Typed(Command("remove"), Named(value)?.Text ?? value));
    }

    async Task<bool> AskDrop() => !Unsaved() || await Window.Controller.Dialogs.Confirm("Drop the unsaved phrase?",
        "The phrase in the editor isn't complete. It will be lost.", "Drop changes", destructive: true);

    /// <summary>Add phrase: the editor on a new phrase, named with the first
    /// Phrase N no phrase has, saved ones or new ones.</summary>
    async Task AddPhrase()
    {
        if (!await AskDrop()) return;
        editing = null;
        savedAs = null;
        newName = PhraseText.NextName(data.Phrases.Concat(pendingNew.Keys.Select(k => new Phrase { Name = k })).Concat(pendingNew.Values));
        editor.Load(null, newName);
        ShowMode();
    }

    /// <summary>Imported terms become a term set of the phrase in the editor (a new one when none is open).</summary>
    async Task ImportTerms(IReadOnlyList<string> terms)
    {
        if (editing is null && newName is null) await AddPhrase();
        editor.AddImported(terms);
    }

    /// <summary>Opens a phrase (a row of the list: its name, or its text) in the
    /// editor; null closes it. A new phrase typed only in part is dropped only after asking.</summary>
    async Task EditPhrase(string? text, bool ask = true)
    {
        var place = PendingNamed(text);
        Phrase? old = null;
        if (text is not null && place is null)
        {
            old = Named(text) ?? data.Phrases.FirstOrDefault(p => p.Text == text);
            if (old is null) return;
        }
        if (ask && !await AskDrop()) return;
        editing = old;
        savedAs = null;
        newName = place;
        ShowMode();
        if (place is not null) editor.Load(pendingNew[place]);
        else if (old is not null) editor.Load(old);
    }

    void ShowMode() => editorBox.Visibility = Ui.Shown(editing is not null || newName is not null);

    void EditorChanged(string text)
    {
        var plain = editor.Plain;
        if (editing is null)
        {
            // Owner 2026-12-16: a new phrase waits for the block's Save edits too.
            if (newName is null || Filling) return;
            var key = NewKey(newName);
            var known = data.Phrases.Any(p => PhraseText.Key(p.Text) == PhraseText.Key(plain));
            if (text.Length > 0 && !known)
            {
                pendingNew[newName] = editor.Snapshot();
                Edits.FormEdit(key, () =>
                {
                    savedAs = PhraseText.Key(plain);
                    return Task.FromResult<List<List<string>>?>([CliArgs.Typed(Command("add"), text)]);
                });
            }
            else if (pendingNew.Remove(newName)) Edits.FormEdit(key, null);
            ListPhrases();
            return;
        }
        if (Filling) return;
        var same = PhraseText.Key(text) == PhraseText.Key(PhraseText.Named(editing));
        var old = editing.Text;
        var changeKey = $"phrase:{Id}:{PhraseText.Key(old)}";
        if (same || text.Length == 0) Edits.FormEdit(changeKey, null);
        else
        {
            savedAs = PhraseText.Key(plain);
            Edits.FormEdit(changeKey, () => Task.FromResult<List<List<string>>?>([CliArgs.Typed(Command("change"), old, text)]));
        }
    }

    /// <summary>Delete phrase: an unsaved new phrase is just dropped; a stored one
    /// is removed after asking. Either way the editor closes.</summary>
    async Task RemoveLoaded()
    {
        var old = editing;
        if (old is null)
        {
            if (newName is not null) DropNew(newName);
            return;
        }
        if (!await Window.Controller.Dialogs.Confirm("Delete this phrase?", PhraseText.Shown(old), "Delete", destructive: true))
            return;
        if (await Window.Controller.Run(CliArgs.Typed(Command("remove"), old.Text)))
            if (editing == old || editing is null)
                await EditPhrase(null, ask: false);
    }

    /// <summary>§4.3: one Import for a phrase set: KC9K reads the file's layout.
    /// Phrases go into the set; rendered terms become one term set in the
    /// editor; a list of sites can go to the block's Blocked list.</summary>
    async Task ImportInto()
    {
        var c = Window.Controller;
        var block = Block();
        var answer = await Files.AskSource(Window, "Import into this phrase set",
            "From a text file, one per line: phrases such as [red, blue] [car, bike] are added to the set; rendered terms become one term set in the phrase editor. Or from lists and list presets in Killer Chicken 9000: their entries become one term set.", more: false);
        if (answer == "kc9k")
        {
            var terms = await Files.PickTerms(Window);
            if (terms.Count == 0) return;
            await ImportTerms(terms);
            await c.Dialogs.Message($"{terms.Count} rendered terms are now a term set in the phrase editor of '{data.Name}'. Fill the other term set and click Save edits.", "Imported");
            return;
        }
        if (answer != "file") return;
        var path = await Files.Open(Window, ".txt");
        if (path is null) return;
        var found = await Files.ReadImport(Window, path);
        if (found is null) return;
        if (found.Phrases.Count > 0) await Files.RunSteps(Window, [["phrase-set", "import", block, data.Name, path]]);
        else if (found.Terms.Count > 0)
        {
            await ImportTerms(PhraseText.WordSetTerms(found.Terms));
            var note = found.Sites.Count > 0 ? $" ({found.Sites.Count} sites in the file were left out)" : "";
            await c.Dialogs.Message($"{found.Terms.Count} rendered terms are now a term set in the phrase editor of '{data.Name}'{note}. Fill the other term set and click Save edits.", "Imported");
        }
        else if (found.Sites.Count > 0)
        {
            if (await c.Dialogs.Confirm("The file lists sites", $"It lists {found.Sites.Count} sites, which belong in a list, not in a phrase set. Add them to the list 'Blocked' of '{block}'?", "Add to Blocked"))
                await Files.RunSteps(Window, [["list", "import", block, "Blocked", path]]);
        }
        else await c.Dialogs.Message("Nothing in that file can be imported: " + found.Describe() + ".", "Nothing to import");
    }
}

/// <summary>Builds a phrase (§4.3, inside its set's card, not a pop-up): its
/// term sets, each necessary or optional, and the phrase length.</summary>
public sealed partial class PhraseEditor : StackPanel
{
    public const int MaxWordSets = 100;
    readonly StackPanel rows = Ui.Column(6);
    readonly Button addSet;
    readonly NumberBox length;
    readonly TextBox name;
    readonly TextBlock preview = Ui.Dim("");
    readonly string id;
    bool loading;
    int lastNecessary = 2;

    public event Action<string>? Changed;

    public PhraseEditor(string id)
    {
        this.id = id;
        Spacing = 8;
        name = new TextBox { Width = 240 }.Named("Phrase name", id + "_PhraseName");
        name.TextChanged += (_, _) => Change();
        Children.Add(Ui.Row(8, Ui.Text("Name:"), name));
        Children.Add(rows);
        addSet = Ui.Button("Add term set", () => AddRow([], true), id + "_AddSet", glyph: Glyphs.Add);
        Children.Add(addSet);
        length = new NumberBox { Minimum = 2, Maximum = MaxWordSets, Value = 2, SpinButtonPlacementMode = NumberBoxSpinButtonPlacementMode.Inline, Width = 130 };
        length.Named("Phrase length", id + "_Length");
        length.ValueChanged += (_, _) => Change();
        Children.Add(Ui.Row(8, Ui.Text("Phrase length"), length));
        preview.IsTextSelectionEnabled = true;
        Children.Add(preview);
    }

    public void Load(Phrase? phrase, string newName = "")
    {
        rows.Children.Clear();
        var sets = phrase?.Sets is { Count: > 0 } s ? s : [new WordSet { Necessary = true }, new WordSet { Necessary = true }];
        loading = true;
        name.Text = phrase?.Name is { Length: > 0 } n ? n : newName;
        foreach (var ws in sets) AddRow(ws.Terms, ws.Necessary, ws.Name);
        loading = false;
        lastNecessary = Math.Max(Necessary(), 2);
        length.Maximum = Math.Max(sets.Count, 2);
        length.Value = phrase?.Length > 0 ? phrase.Length : lastNecessary;
        Change();
    }

    void AddRow(IEnumerable<string> terms, bool necessary, string setName = "")
    {
        var n = rows.Children.Count + 1;
        var label = new TextBox { Text = setName.Length > 0 ? setName : $"Term set {n}", Width = 140 }.Named($"Term set {n} name", $"{id}_SetName{n}");
        var entry = new TextBox { PlaceholderText = "red, blue", Text = string.Join(", ", terms) }.Named($"Term set {n}", $"{id}_Set{n}");
        var check = new CheckBox { Content = "Necessary", IsChecked = necessary, MinWidth = 0 }.Named($"Term set {n} is necessary", $"{id}_Necessary{n}");
        var row = new Grid { ColumnSpacing = 8 };
        row.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
        row.ColumnDefinitions.Add(new ColumnDefinition { Width = new GridLength(1, GridUnitType.Star) });
        row.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
        row.ColumnDefinitions.Add(new ColumnDefinition { Width = GridLength.Auto });
        row.Children.Add(label);
        Grid.SetColumn(entry, 1);
        row.Children.Add(entry);
        Grid.SetColumn(check, 2);
        row.Children.Add(check);
        var remove = Ui.IconButton(Glyphs.Delete, $"Remove term set {n}", () => { rows.Children.Remove(row); Change(); }, $"{id}_RemoveSet{n}");
        Grid.SetColumn(remove, 3);
        row.Children.Add(remove);
        row.Tag = (entry, check, remove);
        label.TextChanged += (_, _) => Change();
        entry.TextChanged += (_, _) => Change();
        check.Click += (_, _) => Change();
        rows.Children.Add(row);
        Change();
    }

    /// <summary>The editor's phrase as Load takes it (an unsaved new phrase).</summary>
    public Phrase Snapshot()
    {
        var names = SetNames();
        return new Phrase
        {
            Name = name.Text, Length = Length,
            Sets = [.. WordSets().Select((s, i) => new WordSet { Name = names[i], Terms = s.Terms, Necessary = s.Necessary })],
        };
    }

    /// <summary>Fills the first empty term set with terms, or adds a new one.</summary>
    public void AddImported(IReadOnlyList<string> terms)
    {
        if (terms.Count == 0) return;
        foreach (var r in rows.Children)
            if (r is Grid { Tag: (TextBox e, CheckBox, Button) } && e.Text.Trim().Length == 0)
            {
                e.Text = string.Join(", ", terms);
                return;
            }
        if (rows.Children.Count < MaxWordSets) AddRow(terms, true);
    }

    public List<(List<string> Terms, bool Necessary)> WordSets()
    {
        var output = new List<(List<string>, bool)>();
        foreach (var r in rows.Children)
        {
            if (r is not Grid { Tag: (TextBox e, CheckBox c, Button) }) continue;
            var terms = e.Text.Replace("[", " ").Replace("]", " ").Split(',')
                .Select(t => string.Join(" ", t.Split((char[]?)null, StringSplitOptions.RemoveEmptyEntries)))
                .Where(t => t.Trim('*', '-', ' ').Length > 0).ToList();
            output.Add((terms, c.IsChecked == true));
        }
        return output;
    }

    List<string> SetNames() =>
        [.. rows.Children.OfType<Grid>().Where(g => g.Tag is (TextBox, CheckBox, Button)).Select(g => g.Children.OfType<TextBox>().First().Text)];

    int Necessary() => WordSets().Count(s => s.Necessary);

    public string Text
    {
        get
        {
            var sets = WordSets();
            if (sets.Count < 2 || sets.Any(s => s.Terms.Count == 0)) return "";
            var names = SetNames();
            return PhraseText.Of(sets.Select((s, i) => ((IReadOnlyList<string>)s.Terms, s.Necessary, names[i])), Length, name.Text);
        }
    }

    /// <summary>The phrase without its names: what makes it the phrase it is.</summary>
    public string Plain
    {
        get
        {
            var sets = WordSets();
            if (sets.Count < 2 || sets.Any(s => s.Terms.Count == 0)) return "";
            return PhraseText.Of(sets.Select(s => ((IReadOnlyList<string>)s.Terms, s.Necessary)), Length);
        }
    }

    int Length => double.IsNaN(length.Value) ? 0 : (int)length.Value;

    void Change()
    {
        if (loading) return;
        var count = rows.Children.Count;
        foreach (var r in rows.Children)
            if (r is Grid { Tag: (TextBox, CheckBox, Button remove) }) remove.Visibility = Ui.Shown(count > 2);
        // The length follows the necessary term sets until it is set apart.
        int low = Math.Max(Necessary(), 2), high = Math.Max(count, 2);
        var follow = double.IsNaN(length.Value) || (int)length.Value == lastNecessary;
        lastNecessary = low;
        length.Minimum = low;
        length.Maximum = high;
        if (follow || length.Value < low) length.Value = low;
        if (length.Value > high) length.Value = high;
        addSet.Visibility = Ui.Shown(count < MaxWordSets);
        var text = Text;
        // Only what keeps it from being a phrase, once something is typed
        // (owner 2026-12-16: labels, no explaining texts).
        var typed = WordSets().Any(s => s.Terms.Count > 0);
        preview.Text = text.Length > 0 || !typed ? "" : WordSets().Count < 2 ? "A phrase needs at least two term sets." : "Every term set needs at least one term.";
        preview.Visibility = Ui.Shown(preview.Text.Length > 0);
        Changed?.Invoke(text);
    }
}
