// Dialogs: one at a time (WinUI allows one ContentDialog open per window),
// Escape cancels, Enter takes the main button when it can be used, and the
// main button waits until what was typed reads right (R-GUI-1).
using Kc9k.Core;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Controls;
using Microsoft.UI.Xaml.Input;

namespace Kc9k.Gui;

public sealed class Dialogs(Func<XamlRoot?> root, Func<ElementTheme> theme)
{
    readonly SemaphoreSlim one = new(1, 1);

    /// <summary>The dialog shown now (for tests and for closing on lock).</summary>
    public ContentDialog? Open { get; private set; }

    public async Task<ContentDialogResult> Show(ContentDialog dialog)
    {
        await one.WaitAsync();
        try
        {
            dialog.XamlRoot = root();
            dialog.RequestedTheme = theme();
            // Enter takes the main button once it can be used, also when it
            // waits at first for what is typed (a name).
            dialog.DefaultButton = !string.IsNullOrEmpty(dialog.PrimaryButtonText) ? ContentDialogButton.Primary : ContentDialogButton.None;
            Open = dialog;
            // A15: Enter takes the main button once it can be used, from a
            // closed drop-down (it would only open itself) and a one-line box
            // too; buttons, number boxes and boxes that use Enter keep it.
            var accepted = false;
            dialog.PreviewKeyDown += (_, e) =>
            {
                if (e.Key != Windows.System.VirtualKey.Enter) return;
                var focused = FocusManager.GetFocusedElement(dialog.XamlRoot) as DependencyObject;
                Log.Write($"dialog Enter: {dialog.Title} focus {focused?.GetType().Name ?? "none"}, OK {(dialog.IsPrimaryButtonEnabled ? "on" : "off")}");
                if (!dialog.IsPrimaryButtonEnabled || string.IsNullOrEmpty(dialog.PrimaryButtonText) || !TakesEnter(focused)) return;
                e.Handled = true;
                if (confirmers.TryGetValue(dialog, out var confirm))
                {
                    // W60 (12): typed fields still being read by the CLI: OK once they read right.
                    async void AfterAnswers()
                    {
                        try
                        {
                            if (!await confirm()) return;
                            accepted = true;
                            dialog.Hide();
                        }
                        catch (Exception x) { Log.Write("dialog Enter: " + x.Message); }
                    }
                    AfterAnswers();
                    return;
                }
                accepted = true;
                dialog.Hide();
            };
            while (true)
            {
                Open = dialog;
                var result = await dialog.ShowAsync();
                if (!paused.Remove(dialog, out var back)) return accepted ? ContentDialogResult.Primary : result;
                // W57: stepped aside for a dialog asked from inside it
                // (Nested); shown again, as it was, once that one is done.
                Open = null;
                one.Release();
                try { await back.Task; }
                finally { await one.WaitAsync(); }
                accepted = false;
            }
        }
        catch (Exception e)
        {
            Log.Write("dialog: " + e.Message);
            return ContentDialogResult.None;
        }
        finally
        {
            Open = null;
            one.Release();
        }
    }

    readonly Dictionary<ContentDialog, TaskCompletionSource> paused = [];

    /// <summary>A dialog asked from inside the open one (its Change… or Add
    /// action…): WinUI shows one at a time and Show waits its turn, so the
    /// open one steps aside, keeping everything typed, and comes back after.</summary>
    public async Task<T> Nested<T>(Func<Task<T>> ask)
    {
        if (Open is not { } outer || paused.ContainsKey(outer)) return await ask();
        var back = new TaskCompletionSource();
        paused[outer] = back;
        outer.Hide();
        try { return await ask(); }
        finally { back.SetResult(); }
    }

    static readonly System.Runtime.CompilerServices.ConditionalWeakTable<DependencyObject, object> keepEnter = new();

    /// <summary>A box whose own Enter does something (adds an item): a
    /// dialog's Enter leaves it alone.</summary>
    public static T KeepsEnter<T>(T box) where T : DependencyObject
    {
        keepEnter.AddOrUpdate(box, true);
        return box;
    }

    static bool TakesEnter(DependencyObject? focused)
    {
        if (focused is ComboBox { IsDropDownOpen: false }) return true;
        if (focused is not (TextBox { AcceptsReturn: false } or PasswordBox) || keepEnter.TryGetValue(focused, out _)) return false;
        for (var p = Microsoft.UI.Xaml.Media.VisualTreeHelper.GetParent(focused); p is not null; p = Microsoft.UI.Xaml.Media.VisualTreeHelper.GetParent(p))
            if (p is NumberBox or AutoSuggestBox || keepEnter.TryGetValue(p, out _)) return false;
        return true;
    }

    static ContentDialog New(string title, object? content, string primary, string close = "Cancel") => new()
    {
        Title = title,
        Content = content,
        PrimaryButtonText = primary,
        CloseButtonText = close,
    };

    static ScrollViewer Scrolling(UIElement content) => new()
    {
        Content = content,
        VerticalScrollBarVisibility = ScrollBarVisibility.Auto,
        HorizontalScrollBarVisibility = ScrollBarVisibility.Disabled,
        Padding = new Thickness(0, 0, 12, 0),
    };

    /// <summary>What a command said, refusals included, in the CLI's words.</summary>
    public async Task Message(string text, string title = "Not done")
    {
        var body = new TextBlock { Text = text, TextWrapping = TextWrapping.Wrap, IsTextSelectionEnabled = true };
        body.Named(text, "MessageText");
        await Show(new ContentDialog { Title = title, Content = Scrolling(body), CloseButtonText = "OK" });
    }

    public async Task<bool> Confirm(string title, string detail, string ok = "OK", bool destructive = false, string cancel = "Cancel")
    {
        var d = New(title, Scrolling(Ui.Text(detail)), ok, cancel);
        if (!destructive) d.PrimaryButtonStyle = Theme.Style("AccentButtonStyle");
        return await Show(d) == ContentDialogResult.Primary;
    }

    /// <summary>R-LOCK-12: the one confirmation for every lock. The lines say
    /// what is locked and how, as the CLI shows them; the caller passes --yes
    /// only when this returns true. With an option, a tick box is shown too.</summary>
    public async Task<(bool Ok, bool Option)> ConfirmLock(IReadOnlyList<string> locks, string? option = null)
    {
        if (locks.Count == 0) return (true, false);
        var body = Ui.Column(10);
        foreach (var line in locks) body.Children.Add(Ui.Text("• " + line));
        // SPEC §4 Layout (owner 2026-12-18): what stays yours and what waits.
        var columns = new Grid { ColumnSpacing = 24, Margin = new Thickness(0, 6, 0, 0) };
        var i = 0;
        foreach (var (title, lines) in Tables.LockColumns)
        {
            columns.ColumnDefinitions.Add(new ColumnDefinition { Width = new GridLength(1, GridUnitType.Star) });
            var head = Ui.Text(title, "CaptionTextBlockStyle");
            head.FontWeight = Microsoft.UI.Text.FontWeights.SemiBold;
            head.Foreground = Theme.Brush("Kc9kAccentText");
            head.Named(title + ": " + string.Join(", ", lines), "LockColumn" + i); // a panel is not in UI Automation
            var col = Ui.Column(3, head);
            foreach (var l in lines) col.Children.Add(Ui.Text(l));
            Grid.SetColumn(col, i++);
            columns.Children.Add(col);
        }
        body.Children.Add(columns);
        CheckBox? tick = null;
        if (option is not null)
        {
            tick = new CheckBox { Content = option }.Named(option, "LockOption");
            body.Children.Add(tick);
        }
        var d = New(locks.Count == 1 ? "Set this lock?" : "Set these locks?", Scrolling(body), "Lock");
        d.PrimaryButtonStyle = Theme.Style("AccentButtonStyle");
        var ok = await Show(d) == ContentDialogResult.Primary;
        return (ok, tick?.IsChecked == true);
    }

    /// <summary>Owner 2026-12-16: saving a block whose blacklists or phrase
    /// sets do nothing asks first: Go back or Save anyway, and "Don't show
    /// again for" each of them. Never: the ones ticked (when saved).</summary>
    public async Task<(bool Ok, List<string> Never)> AskNoAction(IReadOnlyList<string> idle)
    {
        var ticks = idle.Select(l => (l, new CheckBox { Content = $"Don't show again for {l}" }.Named($"Don't show again for {l}", $"NoActionNever_{l}"))).ToList();
        var d = New("No action selected", Scrolling(Ui.Column(10, [.. ticks.Select(t => (UIElement)t.Item2)])), "Save anyway", "Go back");
        var ok = await Show(d) == ContentDialogResult.Primary;
        return (ok, ok ? [.. ticks.Where(t => t.Item2.IsChecked == true).Select(t => t.l)] : []);
    }

    /// <summary>R-LOCK-12: monk mode started by itself asks nothing, so setting
    /// it up needs the tick "I know this will not ask for confirmation".</summary>
    public async Task<bool> AcknowledgeNoConfirmation(string what)
    {
        var tick = new CheckBox { Content = "I know this will not ask for confirmation" }.Named("I know this will not ask for confirmation", "AcknowledgeTick");
        var d = New("Monk mode will start without asking",
            Ui.Column(12, Ui.Text($"{what} starts monk mode by itself, and it will not ask for confirmation when it does."), tick),
            "Set it up");
        d.IsPrimaryButtonEnabled = false;
        tick.Checked += (_, _) => d.IsPrimaryButtonEnabled = true;
        tick.Unchecked += (_, _) => d.IsPrimaryButtonEnabled = false;
        return await Show(d) == ContentDialogResult.Primary && tick.IsChecked == true;
    }

    /// <summary>Asks for a line of text; null when cancelled. problem says what
    /// is wrong with it (null: nothing): the main button waits and the reason
    /// shows under the box.</summary>
    public async Task<string?> AskText(string title, string detail = "", bool password = false, string initial = "",
        Func<string, string?>? problem = null, string ok = "OK")
    {
        var body = Ui.Column(8);
        if (detail.Length > 0) body.Children.Add(Ui.Text(detail));
        Control box;
        Func<string> read;
        if (password)
        {
            var p = new PasswordBox { Password = initial }.Named(title, "AskPassword");
            box = p;
            read = () => p.Password;
        }
        else
        {
            var t = new TextBox { Text = initial }.Named(title, "AskText");
            t.SelectAll();
            box = t;
            read = () => t.Text.Trim();
        }
        body.Children.Add(box);
        var note = Ui.Text("", "Kc9kProblem");
        body.Children.Add(note);
        var d = New(title, body, ok);
        d.PrimaryButtonStyle = Theme.Style("AccentButtonStyle");
        void Check()
        {
            var why = problem?.Invoke(read());
            note.Text = why ?? "";
            d.IsPrimaryButtonEnabled = why is null;
        }
        if (box is TextBox tb) tb.TextChanged += (_, _) => Check();
        if (box is PasswordBox pb) pb.PasswordChanged += (_, _) => Check();
        Check();
        d.Opened += (_, _) => box.Focus(FocusState.Programmatic);
        return await Show(d) == ContentDialogResult.Primary ? read() : null;
    }

    /// <summary>R-GUI-1: a length in days, hours and minutes; its seconds, or
    /// null when cancelled. OK waits until it reads right.</summary>
    public async Task<long?> AskDuration(string title, string detail, long seconds, DurationRule rule, IEnumerable<long>? presets = null)
    {
        var field = new DurationField(rule, seconds, presets);
        field.Named(title, "AskDuration");
        var d = New(title, Ui.Column(12, Ui.Text(detail), field), "OK");
        d.PrimaryButtonStyle = Theme.Style("AccentButtonStyle");
        Guard(d, () => field.IsValid, w => field.Changed += w);
        d.Opened += (_, _) => field.FocusBox();
        return await Show(d) == ContentDialogResult.Primary && field.Seconds is long s ? s : null;
    }

    /// <summary>A dialog around any content; valid says when the main button can be used.</summary>
    public async Task<bool> Ask(string title, UIElement content, string ok = "OK", Func<bool>? valid = null,
        Action<Action>? watch = null, double width = 0, bool scroll = true)
    {
        var d = New(title, scroll ? Scrolling(content) : content, ok);
        d.PrimaryButtonStyle = Theme.Style("AccentButtonStyle");
        if (width > 0) d.Resources["ContentDialogMaxWidth"] = width;
        if (valid is not null) Guard(d, valid, watch);
        return await Show(d) == ContentDialogResult.Primary;
    }

    readonly Dictionary<ContentDialog, Func<Task<bool>>> confirmers = [];

    /// <summary>W60 (12): the main button waits until valid, but stays usable
    /// while typed fields are being read by the CLI (Parser.Busy); pressed
    /// then (or Enter), it waits for the answers and goes on only if valid.</summary>
    public void Guard(ContentDialog d, Func<bool> valid, Action<Action>? watch)
    {
        void Update() => d.IsPrimaryButtonEnabled = valid() || Parser.Busy;
        async Task<bool> Confirm()
        {
            for (var i = 0; i < 10 && !valid() && Parser.Busy; i++) await Parser.SettleAsync();
            var ok = valid();
            Update();
            return ok;
        }
        Update();
        watch?.Invoke(Update);
        Parser.Answered += Update;
        confirmers[d] = Confirm;
        d.Closed += (_, _) =>
        {
            Parser.Answered -= Update;
            confirmers.Remove(d);
        };
        d.PrimaryButtonClick += async (_, args) =>
        {
            if (valid()) return;
            var deferral = args.GetDeferral();
            try { args.Cancel = !await Confirm(); }
            finally { deferral.Complete(); }
        };
    }

    /// <summary>Picks one of several; null when cancelled.</summary>
    public async Task<string?> Choose(string title, string detail, IReadOnlyList<(string Key, string Title)> choices, string? selected = null, string ok = "OK")
    {
        var combo = new ComboBox { MinWidth = 260 }.Named(title, "AskChoice");
        foreach (var (key, text) in choices) combo.Items.Add(new ComboBoxItem { Content = text, Tag = key });
        combo.SelectedIndex = Math.Max(0, choices.ToList().FindIndex(c => c.Key == selected));
        var body = Ui.Column(10);
        if (detail.Length > 0) body.Children.Add(Ui.Text(detail));
        body.Children.Add(combo);
        if (!await Ask(title, body, ok)) return null;
        return (combo.SelectedItem as ComboBoxItem)?.Tag as string;
    }
}
