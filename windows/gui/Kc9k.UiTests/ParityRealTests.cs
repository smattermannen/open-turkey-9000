// W32: the rest of the GTK GUI's smoke tests (ci/gui_*_smoke.py) through UI
// Automation, each run twice: against the fake kc9k (its fixtures; the
// commands checked) and against the real kc9k.exe on a scratch database
// (KC9K_SCRATCH_EXE, KC9K_DB: nothing applied), where what the commands
// did is checked in `kc9k gui-state` too. The same names exist in both:
// the scratch database is set up as the fixtures are (make-fixtures.sh).
using System.Text.Json.Nodes;
using FlaUI.Core.AutomationElements;
using FlaUI.Core.Definitions;
using Xunit;

namespace Kc9k.UiTests;

[Collection("gui")]
public class ParityRealTests
{
    static GuiApp Start(string name, bool real, string[][] setup, Action<string>? prepare = null) =>
        new(name + (real ? "-real" : ""), scratch: real, setup: setup, prepare: prepare);

    /// <summary>The fixture's Work is in the mode Study (no card of its own on
    /// the Blocks page); the phrase tests open it as its own block.</summary>
    internal static void WorkOutOfStudy(string dir) => GuiApp.EditState(dir, s =>
    {
        s["blocks"]!.AsArray().First(b => (string?)b!["name"] == "Work")!["mode"] = "";
        var blocks = s["modes"]!.AsArray().First(m => (string?)m!["name"] == "Study")!["blocks"]!.AsArray();
        foreach (var b in blocks.Where(b => (string?)b == "Work").ToList()) blocks.Remove(b);
    });

    static bool On(GuiApp gui, string id) => gui.Find(id).Patterns.Toggle.Pattern.ToggleState.Value == ToggleState.On;

    static void Acknowledge(GuiApp gui)
    {
        gui.Invoke("AcknowledgeTick");
        gui.Invoke(gui.FindButton("Set it up"));
    }

    static JsonArray Actions(JsonObject block, string list) =>
        block["lists"]!.AsArray().First(l => (string?)l!["name"] == list)!["actions"]!.AsArray();

    static JsonNode? Named(JsonArray items, string key, string value) =>
        items.FirstOrDefault(a => (string?)a![key] == value);

    static void SaveEdits(GuiApp gui)
    {
        gui.Invoke("SaveEdits");
        gui.WaitFor(() => gui.Ran("block", "draft", "Reading", "save"), "kc9k block draft Reading save");
    }

    static readonly string[][] ReadingAndStudy =
    [
        ["block", "create", "Reading"], ["block", "add", "Reading", "goodreads.com"],
        ["block", "add-app", "Reading", "steam.exe"], ["block", "add-title", "Reading", "YouTube"],
        ["block", "create", "Work"], ["mode", "create", "Study"], ["mode", "add", "Study", "Work"],
    ];

    // gui_actions (§3.9, R-MODE-4, R-CUSTOM-1/2): a list's actions take "Run a
    // mode, locked" (which mode, how long) and "Custom action"; the apps'
    // actions too; a mode says what it opens when it becomes enabled; a mode
    // run by a Mode action shows locked, its switch greyed out.
    [Theory, InlineData(false), InlineData(true)]
    public void ActionsRunAModeLockedAndCustomActions(bool real)
    {
        using var gui = Start("actions", real, ReadingAndStudy, prepare: real ? null : dir => GuiApp.EditState(dir, s =>
        {
            var study = s["modes"]!.AsArray().First(m => (string?)m!["name"] == "Study")!;
            study["run_left"] = 3600;
        }));
        gui.Page("blocks");
        gui.Invoke("BlockCard_Reading");
        gui.Invoke("List_Blocked_Actions");
        gui.Invoke("List_Blocked_Action_mode");
        var modes = gui.Find("ModeRunMode").AsComboBox();
        modes.Expand();
        Assert.Equal("Monk mode", modes.Items[0].Name);
        Assert.Contains(modes.Items, i => i.Name == "Study");
        Assert.DoesNotContain(modes.Items, i => i.Name == "Frozen Chicken");
        modes.Select("Study");
        modes.Collapse();
        gui.Find("ModeRunLength").AsTextBox().Text = "1h 30m";
        gui.Shot("mode-action");
        gui.Invoke(gui.FindButton("OK"));
        Acknowledge(gui);
        gui.WaitFor(() => gui.RanWith("list", "action", "Blocked", "mode", "on", "--target", "Study", "--for", "90m", "--no-confirm-ok"),
            "kc9k list action … Blocked mode on --target Study --for 90m");

        gui.Invoke("List_Blocked_Actions");
        if (gui.ById("List_Blocked_Action_custom") is { IsOffscreen: true }) gui.Invoke("List_Blocked_Actions");
        gui.Invoke("List_Blocked_Action_custom");
        gui.Find("AskCustom_Entry").AsTextBox().Text = "https://example.org/notes";
        gui.Invoke("AskCustom_Add");
        gui.Find("AskCustom_Kind").AsComboBox().Select("Run a program or command");
        gui.Find("AskCustom_Entry").AsTextBox().Text = "notepad.exe";
        gui.Invoke("AskCustom_Add");
        gui.Shot("custom-action");
        gui.Invoke(gui.FindButton("OK"));
        gui.WaitFor(() => gui.RanWith("list", "action", "Blocked", "custom", "on", "open https://example.org/notes", "run notepad.exe"),
            "kc9k list action … custom on --custom 'open https://example.org/notes' --custom 'run notepad.exe'");

        // The apps' actions.
        gui.Invoke("Tab_apps");
        // The state read every 5 s fills the list again: chosen until it stays.
        gui.WaitFor(() =>
        {
            var combo = gui.Find("Trigger_apps_Mode").AsComboBox();
            if (combo.SelectedItem?.Name != "Study") combo.Select("Study");
            Thread.Sleep(300);
            return gui.Find("Trigger_apps_Mode").AsComboBox().SelectedItem?.Name == "Study";
        }, "Study chosen for the apps' Mode action");
        gui.Invoke("Trigger_apps_mode");
        Acknowledge(gui);
        gui.WaitFor(() => gui.RanWith("block", "trigger", "apps", "mode", "on", "--target", "Study"), "kc9k block trigger … apps mode on --target Study");
        gui.Invoke("Trigger_apps_custom");
        gui.Find("AskCustom_Entry").AsTextBox().Text = @"C:\Notes";
        gui.Invoke("AskCustom_Add");
        gui.Invoke(gui.FindButton("OK"));
        gui.WaitFor(() => gui.RanWith("block", "trigger", "apps", "custom", "on", @"open C:\Notes"), "kc9k block trigger … apps custom on");
        if (real)
        {
            SaveEdits(gui);
            var b = gui.RealBlock("Reading");
            var mode = Named(Actions(b, "Blocked"), "action", "mode");
            Assert.True(mode is not null && (string?)mode["param"] == "Study" && (long?)mode["minutes"] == 90, $"Run a mode, locked: {mode}");
            Assert.Contains("notepad.exe", (string?)Named(Actions(b, "Blocked"), "action", "custom")?["param"] ?? "");
            var apps = b["triggers"]!["apps"]!.AsArray();
            Assert.Equal("Study", (string?)Named(apps, "name", "mode")?["param"]);
            Assert.Contains("Notes", (string?)Named(apps, "name", "custom")?["param"] ?? "");
            gui.Invoke("Tab_websites");
            gui.FindName("Runs Study for 1 h 30 min, locked", 20);
            gui.FindName("open https://example.org/notes; run notepad.exe", 20);
        }

        // A mode's custom action, and a mode run by a Mode action.
        gui.Invoke("BackToBlocks");
        gui.Invoke("ModeCard_Study");
        gui.Find("ModeCustom_Entry").AsTextBox().Text = "https://example.org/work";
        gui.Invoke("ModeCustom_Add");
        gui.WaitFor(() => gui.Ran("mode", "custom", "Study", "add", "open https://example.org/work"), "kc9k mode custom Study add …");
        if (real)
        {
            var study = gui.RealState()["modes"]!.AsArray().First(m => (string?)m!["name"] == "Study")!;
            Assert.Equal("open https://example.org/work", string.Join(" ", study["custom"]!.AsArray().Select(c => (string?)c)));
            var (ok, output) = gui.Cli("mode", "run", "Study", "--for", "1h", "--yes");
            Assert.True(ok, output);
        }
        gui.Invoke("ModeBack");
        gui.WaitFor(() => gui.Window.FindAllDescendants().Any(e => (e.Properties.Name.ValueOrDefault ?? "").StartsWith("Running, locked")), "the card says it runs, locked", 20);
        gui.Shot("mode-running-locked");
        gui.Invoke("ModeCard_Study");
        gui.WaitFor(() => !gui.Find("ModeViewSwitch").IsEnabled, "its switch greyed out");
        Assert.Contains(gui.Window.FindAllDescendants(), e => (e.Properties.Name.ValueOrDefault ?? "").StartsWith("Run by a Mode action: locked"));
        Assert.Null(gui.DesktopByName("Something went wrong"));
    }

    // gui_trigger (owner 2026-11-16): apps close by default, titles close the
    // window; a consequence with its time; a place rule has no actions;
    // locked, turning an action off is refused and the box goes back, and
    // turning one on is free.
    [Theory, InlineData(false), InlineData(true)]
    public void TriggersEachWithItsTime(bool real)
    {
        using var gui = Start("trigger", real, ReadingAndStudy);
        gui.Page("blocks");
        gui.Invoke("BlockCard_Reading");
        gui.Invoke("Tab_apps");
        gui.WaitFor(() => On(gui, "Trigger_apps_close") && !On(gui, "Trigger_apps_logout"), "apps: Close the app by default");
        Assert.True(On(gui, "Trigger_titles_close"), "titles: Close the window by default");
        gui.Find("Trigger_apps_logout_For").AsTextBox().Text = "30m";
        gui.Invoke("Trigger_apps_logout");
        gui.WaitFor(() => gui.RanWith("block", "trigger", "apps", "logout", "on", "--for"), "kc9k block trigger … apps logout on --for 30m");
        gui.Invoke("Trigger_apps_close");
        gui.WaitFor(() => gui.RanWith("block", "trigger", "apps", "close", "off"), "the app no longer closed");
        gui.Find("Trigger_apps_monk_For").AsTextBox().Text = "2h";
        gui.Invoke("Trigger_apps_monk");
        Acknowledge(gui);
        gui.WaitFor(() => gui.RanWith("block", "trigger", "apps", "monk", "on", "--no-confirm-ok"), "monk mode, acknowledged");
        gui.Invoke("Trigger_titles_close-browser");
        gui.WaitFor(() => gui.RanWith("block", "trigger", "titles", "close-browser", "on"), "titles close the browsers too");
        gui.Shot("triggers");
        // §3.6: a place rule has no actions.
        Assert.Null(gui.FindButtonOrNull("Actions…"));
        if (!real)
        {
            Assert.Null(gui.DesktopByName("Something went wrong"));
            return;
        }
        SaveEdits(gui);
        var apps = gui.RealBlock("Reading")["triggers"]!["apps"]!.AsArray();
        Assert.Null(Named(apps, "name", "close"));
        Assert.Equal(30, (long?)Named(apps, "name", "logout")?["minutes"]);
        Assert.Equal(120, (long?)Named(apps, "name", "monk")?["minutes"]);
        Assert.NotNull(Named(gui.RealBlock("Reading")["triggers"]!["titles"]!.AsArray(), "name", "close-browser"));
        Assert.DoesNotContain(gui.RealBlock("Reading")["triggers"]!.AsObject(), kv => kv.Key.StartsWith("place:"));

        // Locked: turning logout off is refused at Save edits, whole, and said.
        var (ok, output) = gui.Cli("start", "Reading", "--for", "1h", "--yes");
        Assert.True(ok, output);
        gui.WaitFor(() => On(gui, "Trigger_apps_logout"), "logout shown on");
        gui.Invoke("Trigger_apps_logout");
        gui.WaitFor(() => gui.RanWith("block", "trigger", "apps", "logout", "off"), "logout off in the draft");
        gui.Invoke("SaveEdits");
        gui.FindName("Not done", 30);
        Assert.Contains("lock", gui.Find("MessageText").Name, StringComparison.OrdinalIgnoreCase);
        gui.Shot("refused-locked");
        gui.Invoke(gui.FindButton("OK"));
        Assert.Equal(30, (long?)Named(gui.RealBlock("Reading")["triggers"]!["apps"]!.AsArray(), "name", "logout")?["minutes"]);
        // The save ended the draft (all but the weakening part): the box is back on.
        gui.WaitFor(() => On(gui, "Trigger_apps_logout"), "the box back on");
        // Turning close back on strengthens: free while locked.
        gui.Invoke("Trigger_apps_close");
        gui.WaitFor(() => gui.RanWith("block", "trigger", "apps", "close", "on"), "close back on");
        gui.Invoke("SaveEdits");
        gui.WaitFor(() => Named(gui.RealBlock("Reading")["triggers"]!["apps"]!.AsArray(), "name", "close") is not null, "close saved while locked", 30);
        Assert.Null(gui.DesktopByName("Not done"));
    }

    /// <summary>A list's height on screen (its grip brought into view first:
    /// an element scrolled out of the window has no rectangle).</summary>
    static double Height(GuiApp gui, string list)
    {
        gui.Show(list + "_Grip");
        return (gui.ById(list) ?? gui.Find(list + "_Cover")).BoundingRectangle.Height;
    }

    static JsonObject Prefs(GuiApp gui) =>
        JsonNode.Parse(File.ReadAllText(Path.Combine(gui.Dir, "gui.json")))!.AsObject();

    static double? KeptHeight(GuiApp gui) => (double?)Prefs(gui)["list_heights"]?["website list"];

    static void Keys(GuiApp gui, AutomationElement grip, FlaUI.Core.WindowsAPI.VirtualKeyShort key, int times)
    {
        var id = grip.Properties.AutomationId.Value;
        for (var i = 0; i < times; i++)
        {
            // The list grows under the pointer and the page may move: the
            // grip is found and focused again for each key.
            gui.Front();
            gui.Find(id).Focus();
            FlaUI.Core.Input.Keyboard.Press(key);
            FlaUI.Core.Input.Wait.UntilInputIsProcessed();
            Thread.Sleep(150);
        }
        Thread.Sleep(300);
    }

    // gui_list_resize (owner 2026-11-19): the grip under a list makes it
    // taller or shorter (never below the least height), by mouse or keys;
    // the height is kept in gui.json per kind of list, so the other list of
    // that kind on screen takes it at once and a new one opens as tall; a
    // double-click puts it back and forgets it.
    [Theory, InlineData(false), InlineData(true)]
    public void AListsGripResizesEveryListOfItsKind(bool real)
    {
        const string blocked = "List_Blocked_Entries", exceptions = "List_Exceptions_Entries";
        string dir;
        double tall;
        double start;
        using (var gui = Start("list-resize", real, [["block", "create", "Reading"], ["block", "add", "Reading", "goodreads.com"]]))
        {
            dir = gui.Dir;
            gui.Page("blocks");
            gui.Invoke("BlockCard_Reading");
            var grip = gui.Find(blocked + "_Grip");
            start = Height(gui, blocked);
            Keys(gui, grip, FlaUI.Core.WindowsAPI.VirtualKeyShort.DOWN, 5);
            gui.WaitFor(() => Height(gui, blocked) >= start + 150, $"taller by keys ({start} -> {Height(gui, blocked)})");
            var taller = Height(gui, blocked);
            Assert.True(Math.Abs(Height(gui, exceptions) - taller) <= 2,
                $"the other list of that kind takes the height ({taller}, {Height(gui, exceptions)})");
            gui.WaitFor(() => KeptHeight(gui) >= 300, $"height kept in gui.json: {Prefs(gui)}");
            Keys(gui, grip, FlaUI.Core.WindowsAPI.VirtualKeyShort.UP, 40);
            gui.WaitFor(() => KeptHeight(gui) == 80, $"far up: stops at the least height ({KeptHeight(gui)})");
            // By mouse, where a person drags it.
            grip = gui.Show(blocked + "_Grip");
            var r = grip.BoundingRectangle;
            var from = new System.Drawing.Point(r.Left + r.Width / 2, r.Top + r.Height / 2);
            gui.Front();
            GuiApp.Drag(from, new System.Drawing.Point(from.X, from.Y + 200));
            Thread.Sleep(500);
            gui.WaitFor(() => KeptHeight(gui) > 150, $"dragged down 200: taller ({KeptHeight(gui)})");
            gui.Shot("tall");
            tall = KeptHeight(gui)!.Value; // DIP; CI's display is at 100 %
        }
        using (var again = new GuiApp("list-resize-again" + (real ? "-real" : ""), dir: dir, scratch: real))
        {
            again.Page("blocks");
            again.Invoke("BlockCard_Reading");
            again.WaitFor(() => Math.Abs(Height(again, blocked) - tall) <= 2, $"a new list of that kind opens as tall ({tall}, {Height(again, blocked)})");
            var grip = again.Show(blocked + "_Grip");
            var r = grip.BoundingRectangle;
            again.Front();
            FlaUI.Core.Input.Mouse.DoubleClick(new System.Drawing.Point(r.Left + r.Width / 2, r.Top + r.Height / 2));
            again.WaitFor(() => KeptHeight(again) is null, "double-click: forgotten in gui.json");
            Thread.Sleep(1000);
            double hb = Height(again, blocked), he = Height(again, exceptions);
            Assert.True(Math.Abs(hb - start) <= 2 && Math.Abs(he - start) <= 2, $"double-click: both back to the usual height ({start}: {hb}, {he})");
        }
    }

    static string Editor(GuiApp gui, int n) => gui.Find($"Phrases_Gossip_Set{n}").AsTextBox().Text;

    static void Type(GuiApp gui, int n, string text) => gui.Find($"Phrases_Gossip_Set{n}").AsTextBox().Text = text;

    static TextBox Named(GuiApp gui, string id) => gui.Find(id).AsTextBox();

    /// <summary>Opens a card's Actions (where it looks and its actions) unless open.</summary>
    static void ShowActions(GuiApp gui, string card)
    {
        if (gui.ById(card + "_Where_url") is null or { IsOffscreen: true }) gui.Invoke(card + "_Actions");
        gui.Find(card + "_Where_url");
    }

    /// <summary>Owner 2026-12-15: Add phrase shows only for a new phrase it can
    /// add. A hidden (collapsed) button isn't in the tree at all.</summary>
    /// <summary>Whether the phrase editor is shown (it is hidden until Add
    /// phrase, or a phrase is loaded).</summary>
    static bool EditorOpen(GuiApp gui) => gui.ById("Phrases_Gossip_Set1") is not null; // collapsed: not in the tree

    /// <summary>Whether the editor holds a stored phrase: one the set lists by the editor's name.</summary>
    static bool Loaded(GuiApp gui) => EditorOpen(gui) && gui.ById("Phrases_Gossip_PhraseName") is { } name
        && gui.Find("Phrases_Gossip_Phrases").FindFirstDescendant(c => c.ByName(name.AsTextBox().Text)) is not null;

    /// <summary>Whether the set lists a new phrase waiting for Save edits.</summary>
    static bool ListsUnsaved(GuiApp gui, string name) =>
        gui.Find("Phrases_Gossip_Phrases").FindFirstDescendant(c => c.ByName(name + " (not saved)")) is not null;

    /// <summary>Owner 2026-12-16: Add phrase is the one way to a new phrase.</summary>
    static void AddPhrase(GuiApp gui)
    {
        gui.Invoke("Phrases_Gossip_AddPhrase");
        gui.WaitFor(() => EditorOpen(gui) && Editor(gui, 1) == "", "a new phrase in the editor");
    }

    /// <summary>A change to a loaded phrase is saved with the block's Save edits.</summary>
    static void SaveBlockEdits(GuiApp gui)
    {
        gui.WaitFor(() => gui.ById("SaveEdits") is not null, "Save edits shown");
        gui.Invoke("SaveEdits");
    }

    static List<string> Phrases(GuiApp gui) =>
        [.. gui.RealBlock("Work")["phrase_sets"]!.AsArray().First(p => (string?)p!["name"] == "Gossip")!["phrases"]!.AsArray()
            .Select(p => (string?)p!["text"] ?? "")];

    /// <summary>Loads a phrase into the card's editor (a double-click on its
    /// name: the set lists its phrases by name).</summary>
    static void Load(GuiApp gui, string text)
    {
        if (gui.ById("Phrases_Gossip_Phrases_Cover") is not null) gui.Invoke("Phrases_Gossip_Phrases_Cover");
        var item = FlaUI.Core.Tools.Retry.WhileNull(() => gui.Find("Phrases_Gossip_Phrases").FindFirstDescendant(c => c.ByName(text)),
            TimeSpan.FromSeconds(20), TimeSpan.FromMilliseconds(200), throwOnTimeout: true, timeoutMessage: "no phrase " + text).Result!;
        // Double-clicked, as a person loads it.
        GuiApp.Show(item);
        gui.Front();
        var r = item.BoundingRectangle;
        FlaUI.Core.Input.Mouse.DoubleClick(new System.Drawing.Point(r.Left + r.Width / 2, r.Top + r.Height / 2));
        FlaUI.Core.Input.Wait.UntilInputIsProcessed();
        gui.WaitFor(() => Loaded(gui), "the phrase loaded");
    }

    static readonly string[][] Gossip =
    [
        ["block", "create", "Work"], ["block", "add", "Work", "youtube.com"],
        ["phrase-set", "create", "Work", "Gossip"], ["phrase-set", "add", "Work", "Gossip", "[celebrity, star] [divorce, scandal]"],
    ];
    const string GossipPhrase = "[celebrity, star] [divorce, scandal]";
    const string GossipName = "Phrase 1";

    // gui_phrase (§4.3): the phrase editor sits in the card, hidden until a
    // phrase is loaded (a double-click) or Add phrase opens a new one, named
    // Phrase N; a new phrase is listed "(not saved)" until Save edits; Add
    // phrase asks before dropping one typed in part; a phrase built from term
    // sets, more than nine of them; Delete phrase closes the editor (a new
    // one is just dropped); a one-ended bridge is refused; the list cards
    // tick where they look, ads included.
    [Theory, InlineData(false), InlineData(true)]
    public void PhraseSetsInTheCard(bool real)
    {
        using var gui = Start("phrase", real, Gossip, prepare: real ? null : dir =>
        {
            WorkOutOfStudy(dir);
            GuiApp.Respond(dir, (["phrase-set", "add", "Work (draft)", "Gossip", "[-gorilla] [x]"], false, "Error: a bridge needs both ends: a term ending in - and one starting with -"));
        });
        gui.Page("blocks");
        gui.Invoke("BlockCard_Work");
        ShowActions(gui, "Phrases_Gossip");
        gui.Find("Phrases_Gossip_Where_title");
        Assert.Null(gui.ById("Phrases_Gossip_Where_ads"));
        Assert.False(EditorOpen(gui), "the editor is hidden until a phrase is opened");
        Assert.Null(gui.ById("Phrases_Gossip_Save")); // one Save edits, no save of its own
        Load(gui, GossipName);
        Assert.Equal("celebrity, star", Editor(gui, 1));
        Assert.Equal("divorce, scandal", Editor(gui, 2));
        Assert.False(ListsUnsaved(gui, GossipName), "a loaded phrase is no new one");
        // Owner 2026-12-15: a phrase and its term sets have names.
        Assert.Equal(GossipName, Named(gui, "Phrases_Gossip_PhraseName").Text);
        Assert.Equal("Term set 1", Named(gui, "Phrases_Gossip_SetName1").Text);
        Assert.True(gui.ByName("Remove term set 1") is null or { IsOffscreen: true }, "two term sets can't be removed");
        Type(gui, 2, "divorce, scandal, breakup");
        gui.WaitFor(() => gui.ById("SaveEdits") is not null, "Save edits after a change");
        Type(gui, 2, "divorce, scandal");
        // A changed loaded phrase is no unsaved new one: Add phrase asks nothing.
        gui.Invoke("Phrases_Gossip_AddPhrase");
        Thread.Sleep(800);
        Assert.Null(gui.DesktopByName("Drop the unsaved phrase?"));
        gui.WaitFor(() => Editor(gui, 1) == "" && Named(gui, "Phrases_Gossip_PhraseName").Text == "Phrase 2", "Add phrase names it Phrase 2");
        // Typed in part: listed nowhere, and Add phrase asks before dropping it.
        Type(gui, 1, "red");
        Thread.Sleep(800);
        Assert.False(ListsUnsaved(gui, "Phrase 2"), "a phrase typed in part isn't listed");
        gui.Invoke("Phrases_Gossip_AddPhrase");
        gui.FindName("Drop the unsaved phrase?", 20);
        gui.Invoke(gui.FindButton("Cancel"));
        Assert.Equal("red", Editor(gui, 1));

        Type(gui, 2, "car, truck");
        gui.WaitFor(() => ListsUnsaved(gui, "Phrase 2"), "the new phrase listed (not saved)");
        Assert.False(gui.Ran("phrase-set", "add", "Work (draft)", "Gossip"), "nothing added before Save edits");
        gui.Invoke("Phrases_Gossip_AddSet");
        Type(gui, 3, "big");
        gui.Invoke("Phrases_Gossip_Necessary3");
        for (var i = 0; i < 10; i++) gui.Invoke("Phrases_Gossip_AddSet");
        gui.Find("Phrases_Gossip_Set13");
        gui.Find("Phrases_Gossip_AddSet"); // more than nine term sets
        for (var n = 13; n > 3; n--) gui.Invoke($"Phrases_Gossip_RemoveSet{n}");
        gui.Shot("built");
        SaveBlockEdits(gui);
        gui.WaitFor(() => gui.Ran("phrase-set", "add", "Work (draft)", "Gossip", "[red] [car, truck] [big]?"), "kc9k phrase-set add … [red] [car, truck] [big]? (by Save edits)");
        if (real)
        {
            gui.WaitFor(() => gui.Ran("block", "draft", "Work", "save"), "saved");
            gui.WaitFor(() => Loaded(gui) && !ListsUnsaved(gui, "Phrase 2"), "the added phrase stays loaded");
            gui.Invoke("Phrases_Gossip_DeletePhrase");
            gui.Invoke(gui.FindButton("Delete"));
            gui.WaitFor(() => gui.Ran("phrase-set", "remove", "Work (draft)", "Gossip", "[red] [car, truck] [big]?"), "Delete phrase");
            gui.WaitFor(() => !EditorOpen(gui), "the editor closed after Delete phrase");
            Assert.Null(gui.DesktopByName("Drop the unsaved phrase?"));
        }

        // A one-ended bridge: refused with a message, the editor keeps it.
        AddPhrase(gui);
        var bridge = Named(gui, "Phrases_Gossip_PhraseName").Text;
        Type(gui, 1, "-gorilla");
        Type(gui, 2, "x");
        gui.WaitFor(() => ListsUnsaved(gui, bridge), "the bridge phrase listed (not saved)");
        SaveBlockEdits(gui);
        gui.FindName("Not done", 20);
        Assert.Contains("bridge", gui.Find("MessageText").Name);
        gui.Invoke(gui.FindButton("OK"));
        Assert.Equal("-gorilla", Editor(gui, 1));
        // Delete phrase drops a new phrase without asking, and runs nothing.
        gui.Invoke("Phrases_Gossip_DeletePhrase");
        Thread.Sleep(800);
        Assert.Null(gui.DesktopByName("Delete this phrase?"));
        gui.WaitFor(() => !EditorOpen(gui) && !ListsUnsaved(gui, bridge), "the new phrase dropped");
        Assert.False(gui.Ran("phrase-set", "remove", "Work (draft)", "Gossip", "[-gorilla] [x]"), "nothing to remove");

        // §3.2, §3.9: a list's card ticks where it looks, ads included.
        ShowActions(gui, "List_Blocked");
        gui.Invoke("List_Blocked_Where_ads");
        gui.WaitFor(() => gui.Ran("list", "scope", "Work (draft)", "Blocked", "ads", "on"), "kc9k list scope … Blocked ads on");
        if (real)
        {
            // With Ads ticked, the ad groups show, none ticked; one ticked is an entry.
            gui.WaitFor(() => gui.ById("List_Blocked_AdGroup_gambling") is not null, "the ad groups shown");
            Assert.False(gui.Find("List_Blocked_AdGroup_gambling").AsCheckBox().IsChecked == true, "no ad group preloaded");
            gui.Invoke("List_Blocked_AdGroup_gambling");
            gui.WaitFor(() => gui.Ran("list", "add", "Work (draft)", "Blocked", "gambling"), "kc9k list add … Blocked gambling");
            gui.Invoke("SaveEdits");
            gui.WaitFor(() => gui.Ran("block", "draft", "Work", "save"), "saved");
            Assert.Equal([GossipPhrase], Phrases(gui));
            var (_, shown) = gui.Cli("list", "show", "Work");
            Assert.Contains("ads", shown);
        }
        Assert.Null(gui.DesktopByName("Something went wrong"));
    }

    // gui_phrase_edit (§4.3, R-WEAK-5): a phrase changed twice in a row stays
    // one phrase; letter case alone can't be saved; one the set has can't be
    // added again; a state read while typing keeps the text; Unicode terms;
    // locked, a change that drops terms is refused, said in kc9k's words, and
    // the phrase stays.
    [Theory, InlineData(false), InlineData(true)]
    public void PhrasesChangedTheHardWay(bool real)
    {
        using var gui = Start("phrase-edit", real, Gossip, prepare: real ? null : WorkOutOfStudy);
        gui.Page("blocks");
        gui.Invoke("BlockCard_Work");
        Load(gui, GossipName);
        Type(gui, 2, "divorce, scandal, breakup");
        SaveBlockEdits(gui);
        gui.WaitFor(() => gui.Ran("phrase-set", "change", "Work (draft)", "Gossip", GossipPhrase, "[celebrity, star] [divorce, scandal, breakup]"),
            "kc9k phrase-set change … (one step)");
        if (real)
        {
            gui.WaitFor(() => Loaded(gui) && Editor(gui, 2) == "divorce, scandal, breakup" && gui.ById("SaveEdits") is null, "the changed phrase stays loaded");
            Type(gui, 1, "celebrity, star, idol");
            SaveBlockEdits(gui);
            gui.WaitFor(() => gui.Ran("phrase-set", "change", "Work (draft)", "Gossip", "[celebrity, star] [divorce, scandal, breakup]", "[celebrity, star, idol] [divorce, scandal, breakup]"),
                "the second change of the same phrase");
            Type(gui, 1, "CELEBRITY, STAR, IDOL");
            Thread.Sleep(800);
            Assert.True(gui.ById("SaveEdits") is null, "a case-only change is no edit");
        }
        // A changed stored phrase is no unsaved new one: Add phrase asks nothing.
        AddPhrase(gui);
        Assert.Null(gui.DesktopByName("Drop the unsaved phrase?"));
        // A new phrase equal to one there: not listed, nothing to add.
        Type(gui, 1, real ? "celebrity, star, idol" : "celebrity, star");
        Type(gui, 2, real ? "divorce, scandal, breakup" : "divorce, scandal");
        Thread.Sleep(1500);
        Assert.False(ListsUnsaved(gui, "Phrase 2"), "a phrase the set has can't be added again");
        // Unicode terms; a state read while typing (every 5 s) keeps the text.
        Type(gui, 1, "café, naïve");
        Type(gui, 2, "日本");
        gui.WaitFor(() => ListsUnsaved(gui, "Phrase 2"), "the Unicode phrase listed (not saved)");
        Thread.Sleep(7000);
        Assert.Equal("café, naïve", Editor(gui, 1));
        SaveBlockEdits(gui);
        gui.WaitFor(() => gui.Ran("phrase-set", "add", "Work (draft)", "Gossip", "[café, naïve] [日本]"), "the Unicode phrase added");
        if (!real) return;
        gui.WaitFor(() => gui.Ran("block", "draft", "Work", "save"), "saved");
        gui.WaitFor(() => Phrases(gui).Count == 2, $"two phrases: {string.Join(" | ", Phrases(gui))}");
        Assert.Contains("[café, naïve] [日本]", Phrases(gui));

        // A rename (names are labels) goes through Save edits.
        Load(gui, GossipName);
        Named(gui, "Phrases_Gossip_PhraseName").Text = "Pair";
        Named(gui, "Phrases_Gossip_SetName1").Text = "Who";
        SaveBlockEdits(gui);
        gui.WaitFor(() => gui.Ran("phrase-set", "change", "Work (draft)", "Gossip", "[celebrity, star, idol] [divorce, scandal, breakup]",
            "Pair: [Who: celebrity, star, idol] [divorce, scandal, breakup]"), "kc9k phrase-set change … (a rename)");
        gui.WaitFor(() => gui.Ran("block", "draft", "Work", "save"), "saved");
        const string renamed = "Pair";
        gui.WaitFor(() => gui.Find("Phrases_Gossip_Phrases").FindFirstDescendant(c => c.ByName(renamed)) is not null, "the set lists the new name");

        // Locked: dropping a term is refused and said; the phrase stays.
        var (ok, output) = gui.Cli("start", "Work", "--for", "1h", "--yes");
        Assert.True(ok, output);
        const string locked = "[celebrity, star, idol] [divorce, scandal, breakup]";
        Load(gui, renamed);
        Type(gui, 2, "divorce, scandal");
        SaveBlockEdits(gui);
        gui.WaitFor(() => gui.Ran("phrase-set", "change", "Work (draft)", "Gossip", locked, "Pair: [Who: celebrity, star, idol] [divorce, scandal]"), "the change in the draft (names kept)");
        gui.FindName("Not done", 30);
        Assert.Contains("locked", gui.Find("MessageText").Name);
        gui.Invoke(gui.FindButton("OK"));
        Assert.Contains(locked, Phrases(gui));
        // Adding a term only strengthens (R-WEAK-5): free through `phrase-set
        // change`, not yet through a draft's save (ROADMAP A18), so not checked here.
        Assert.Null(gui.DesktopByName("Something went wrong"));
    }

    // Owner 2026-12-15/16: a list made in the GUI has no action ticked; saving
    // a block whose lists do nothing asks first (Go back, Save anyway, and
    // "Don't show again" for each list).
    [Fact]
    public void SavingWithNoActionAsks()
    {
        using var gui = Start("no-action", true,
            [["block", "create", "Work"], ["list", "create", "Work", "Shops", "--no-action"], ["list", "add", "Work", "Shops", "shop.example"]]);
        gui.Page("blocks");
        gui.Invoke("BlockCard_Work");
        ShowActions(gui, "List_Shops");
        gui.Invoke("List_Shops_Where_title");
        gui.WaitFor(() => gui.Ran("list", "scope", "Work (draft)", "Shops", "title", "on"), "a change in the draft");
        SaveBlockEdits(gui);
        gui.FindName("No action selected", 20);
        gui.Invoke(gui.FindButton("Go back"));
        Thread.Sleep(800);
        Assert.False(gui.Ran("block", "draft", "Work", "save"), "Go back saves nothing");
        SaveBlockEdits(gui);
        gui.FindName("No action selected", 20);
        gui.Invoke("NoActionNever_Shops");
        gui.Invoke(gui.FindButton("Save anyway"));
        gui.WaitFor(() => gui.Ran("block", "draft", "Work", "save"), "Save anyway saves");
        Assert.Null(gui.DesktopByName("Something went wrong"));
        // "Don't show again" was for Shops only: saving again asks nothing
        // about it, but a second idle blacklist still asks.
        gui.WaitFor(() => gui.ById("SaveEdits") is null, "the saved block read (no draft)");
        gui.Invoke("List_Shops_Where_title");
        gui.WaitFor(() => gui.Ran("list", "scope", "Work (draft)", "Shops", "title", "off"), "a second change");
        int Saves() => gui.Commands().Count(c => c.SequenceEqual(["block", "draft", "Work", "save"]));
        var saves = Saves();
        SaveBlockEdits(gui);
        gui.WaitFor(() => Saves() > saves, "saved without asking");
        Assert.Null(gui.DesktopByName("No action selected"));
    }

    static bool Shows(GuiApp gui, string text) => gui.Window.FindAllDescendants().Any(e => (e.Properties.Name.ValueOrDefault ?? "") == text);

    static void SavePlaceDialog(GuiApp gui, string id, string name, bool rule)
    {
        gui.Invoke(id);
        gui.Find("PlaceName").AsTextBox().Text = name;
        if (!rule) gui.Invoke("PlaceRule");
        gui.Invoke(gui.FindButton("Save"));
    }

    static void Place(string dir, string name, int networks, int need, bool here, params string[] blocks) => GuiApp.EditState(dir, s =>
    {
        var places = s["places"]!.AsArray();
        foreach (var old in places.Where(p => (string?)p!["name"] == name).ToList()) places.Remove(old);
        places.Add(new JsonObject
        {
            ["name"] = name, ["networks"] = networks, ["need"] = need, ["here"] = here,
            ["blocks"] = new JsonArray([.. blocks.Select(b => (JsonNode)JsonValue.Create(b)!)]), ["modes"] = new JsonArray(),
        });
        foreach (var b in s["blocks"]!.AsArray())
        {
            var list = b!["places"]!.AsArray();
            if (blocks.Contains((string?)b["name"]) && !list.Any(x => (string?)x == name)) list.Add(name);
            if (!blocks.Contains((string?)b["name"])) foreach (var x in list.Where(x => (string?)x == name).ToList()) list.Remove(x);
        }
    });

    // gui_places (§3.6, §4.5, R-MODE-5): a block with no place says so; Save
    // where I am now saves the networks in range and, ticked, adds the place
    // to the block; its row says it is added, what arriving does and that the
    // computer is there; enabled by default says off; networks needed checked
    // as typed; Add this place for another block, then Remove; without the
    // tick only the place is saved; with no Wi-Fi in range kc9k says why and
    // nothing is saved. windows-latest has no Wi-Fi: the real kc9k.exe is
    // checked on that last path (W10 has the rest on the laptop).
    [Theory, InlineData(false), InlineData(true)]
    public void PlacesSavedAndAddedToBlocks(bool real)
    {
        using var gui = Start("places", real, [["block", "create", "Reading"], ["block", "create", "Evening"]],
            prepare: real ? null : dir => GuiApp.Respond(dir, (["place", "add", "home"], true, "Place 'home' saved: 4 networks in range (needs 2)."),
                (["place", "add", "library"], true, "Place 'library' saved: 2 networks in range (needs 2)."),
                (["place", "add", "nowhere"], false, "Error: no Wi-Fi network is in range: a place is the networks seen where you save it")));
        gui.Page("blocks");
        gui.Invoke("BlockCard_Reading");
        gui.Invoke("BlockAutomation");
        gui.WaitFor(() => gui.Window.FindAllDescendants().Any(e => (e.Properties.Name.ValueOrDefault ?? "").StartsWith("No places saved yet")), "no places yet");
        if (real)
        {
            SavePlaceDialog(gui, "block_SaveHere", "nowhere", rule: true);
            gui.FindName("Not done", 90);
            Assert.Contains("Wi-Fi", gui.Find("MessageText").Name);
            gui.Shot("no-wifi");
            gui.Invoke(gui.FindButton("OK"));
            Assert.Empty(gui.RealState()["places"]!.AsArray());
            Assert.False(gui.Ran("place", "rule"), "no rule without a place");
            return;
        }

        // 1. Saved where the computer is, and turned on there.
        SavePlaceDialog(gui, "block_SaveHere", "home", rule: true);
        gui.WaitFor(() => gui.Ran("place", "add", "home") && gui.RanWith("place", "rule", "home", "on"), "kc9k place add home, then place rule … home on");
        Assert.True(gui.Commands().FindIndex(c => c.Contains("add") && c.Contains("home")) < gui.Commands().FindIndex(c => c.Contains("rule")), "the place first, then the rule");
        gui.FindName("Place saved");
        gui.Invoke(gui.FindButton("OK"));
        Place(gui.Dir, "home", 4, 2, true, "Reading");
        gui.WaitFor(() => Shows(gui, "Added. Arriving here turns this block on.") && Shows(gui, "You are here"), "its row: added, what arriving does, here", 20);
        Assert.Null(gui.ById("block_AddPlace")); // nothing left to add: hidden
        gui.Shot("place-added");
        // Enabled by default: arriving turns it off.
        GuiApp.EditState(gui.Dir, s => s["blocks"]!.AsArray().First(b => (string?)b!["name"] == "Reading")!["automation"]!["default_on"] = true);
        gui.WaitFor(() => Shows(gui, "Added. Arriving here turns this block off."), "enabled by default: off here", 20);

        // 2. Networks needed, checked as typed.
        gui.Page("places");
        var need = gui.Find("PlaceNeed_home").AsTextBox();
        Assert.Equal("2", need.Text);
        need.Text = "5";
        gui.WaitFor(() => !gui.Find("PlaceNeedSave_home").IsEnabled && (need.HelpText ?? "").Contains("At most 4"), "5 of 4 refused where typed");
        need.Text = "3";
        gui.WaitFor(() => gui.Find("PlaceNeedSave_home").IsEnabled, "3 of 4 can be saved");
        gui.Invoke("PlaceNeedSave_home");
        gui.WaitFor(() => gui.Ran("place", "need", "home", "3"), "kc9k place need home 3");

        // 3. Add this place for another block, then remove it.
        gui.Cards();
        gui.Invoke("BlockCard_Evening");
        gui.Invoke("BlockAutomation");
        gui.WaitFor(() => gui.Find("block_PlaceChoice").AsComboBox().SelectedItem?.Name == "home", "home offered for another block");
        gui.Invoke("block_AddPlace");
        gui.WaitFor(() => gui.RanWith("place", "rule", "Evening", "home", "on"), "kc9k place rule Evening home on");
        Place(gui.Dir, "home", 4, 3, true, "Reading", "Evening");
        gui.Invoke(gui.Find("RemovePlace_home", 20));
        gui.WaitFor(() => gui.RanWith("place", "rule", "Evening", "home", "off"), "kc9k place rule Evening home off");
        Place(gui.Dir, "home", 4, 3, true, "Reading");
        gui.WaitFor(() => gui.ById("RemovePlace_home") is null, "the rule gone from the list", 20);

        // 4. Without the tick, only the place.
        var before = gui.Commands().Count;
        SavePlaceDialog(gui, "block_SaveHere", "library", rule: false);
        gui.WaitFor(() => gui.Ran("place", "add", "library"), "kc9k place add library");
        gui.FindName("Place saved");
        gui.Invoke(gui.FindButton("OK"));
        Assert.DoesNotContain(gui.Commands().Skip(before), c => c.Contains("rule"));

        // 5. No Wi-Fi in range: kc9k says why.
        SavePlaceDialog(gui, "block_SaveHere", "nowhere", rule: true);
        gui.FindName("Not done", 20);
        Assert.Contains("no Wi-Fi network is in range", gui.Find("MessageText").Name);
        gui.Invoke(gui.FindButton("OK"));
        Assert.False(gui.RanWith("place", "rule", "nowhere"), "no rule for a place not saved");
    }

    const string Playlist = "youtube.com/playlist?list=PLrAXtmErZgOeiKm4sgNOknGvNjby9efdf";

    // gui_playlist (§3.2 Exception list, §4.3; owner 2026-11-17): a playlist is
    // let through by its address typed into the exception list (no box of its
    // own), kept one way however it is pasted; Social media is a section of
    // the Websites tab between the blacklists and the exceptions, closed at
    // first, opened and closed, saying how many settings are on.
    [Theory, InlineData(false), InlineData(true)]
    public void PlaylistsAndSocialMediaInTheWebsitesTab(bool real)
    {
        using var gui = Start("playlist", real, [["block", "create", "Reading"], ["block", "add", "Reading", "goodreads.com"]]);
        gui.Page("blocks");
        gui.Invoke("BlockCard_Reading");
        Assert.Null(gui.FindButtonOrNull("Let through"));
        Assert.Null(gui.ById("Tab_social"));
        gui.TypeEnter("List_Exceptions_Entries_Entry", "https://www.youtube.com/playlist?list=PLrAXtmErZgOeiKm4sgNOknGvNjby9efdf&si=x");
        gui.WaitFor(() => gui.Commands().Any(c => c.Contains("Exceptions") && c.Any(a => a.Contains("playlist?list=PLrAXtmErZgOeiKm4sgNOknGvNjby9efdf"))),
            "the playlist added to Exceptions");
        if (real)
            gui.WaitFor(() => gui.RealBlock("Reading (draft)")["lists"]!.AsArray().Any(l => (string?)l!["name"] == "Exceptions"
                && l["entries"]!.AsArray().Any(e => ((string?)e ?? "").Contains("playlist?list=PLrAXtmErZgOeiKm4sgNOknGvNjby9efdf"))),
                "the playlist kept in the draft's Exceptions");
        // The section's place: after the blacklists, above the exceptions (in
        // the page's order, whatever is scrolled into view).
        var order = gui.Window.FindAllDescendants().Select(e => e.Properties.AutomationId.ValueOrDefault ?? "").ToList();
        int At(string id) => order.IndexOf(id);
        Assert.True(At("List_Blocked_Entries_Grip") >= 0 && At("List_Blocked_Entries_Grip") < At("Social") && At("Social") < At("List_Exceptions_Entries_Grip"),
            $"Social media between the blacklists and the exceptions ({At("List_Blocked_Entries_Grip")}, {At("Social")}, {At("List_Exceptions_Entries_Grip")})");
        var social = gui.Find("Social");
        Assert.Equal(ExpandCollapseState.Collapsed, social.Patterns.ExpandCollapse.Pattern.ExpandCollapseState.Value);
        social.Patterns.ExpandCollapse.Pattern.Expand();
        gui.WaitFor(() => gui.ById("Social_youtube_no-shorts") is not null, "opens");
        gui.Invoke("Social_youtube_no-shorts");
        gui.WaitFor(() => gui.Ran("social", "Reading (draft)", "youtube:no-shorts", "on") || gui.Ran("social", "Reading", "youtube:no-shorts", "on"),
            "kc9k social … youtube:no-shorts on");
        if (real)
        {
            gui.Invoke(gui.Find("SaveEdits", 30));
            gui.WaitFor(() => gui.Ran("block", "draft", "Reading", "save"), "saved");
            var b = gui.RealBlock("Reading");
            var exceptions = b["lists"]!.AsArray().First(l => (string?)l!["name"] == "Exceptions")!["entries"]!.AsArray().Select(e => (string?)e).ToList();
            Assert.Contains(Playlist, exceptions);
            Assert.Equal(["youtube:no-shorts"], b["social"]!.AsArray().Select(x => (string?)x).ToList());
            gui.WaitFor(() => gui.Find("Social").Name.Contains("1 setting on") || gui.Window.FindAllDescendants().Any(e => (e.Properties.Name.ValueOrDefault ?? "") == "Social media · 1 setting on"),
                "the section says 1 setting on");
        }
        gui.Find("Social").Patterns.ExpandCollapse.Pattern.Collapse();
        gui.WaitFor(() => gui.Find("Social").Patterns.ExpandCollapse.Pattern.ExpandCollapseState.Value == ExpandCollapseState.Collapsed, "closes");
        Assert.Null(gui.DesktopByName("Something went wrong"));
    }

    static JsonObject RealMode(GuiApp gui, string name) =>
        gui.RealState()["modes"]!.AsArray().First(m => (string?)m!["name"] == name)!.AsObject();

    // gui_wallpaper (R-MODE-5, §4.10; owner 2026-11-17): a mode's view has
    // circadian rhythm's wallpaper layout (picture through Windows' own open
    // dialog, its times, a bar on the timeline dragged); Override circadian
    // rhythm wallpapers there and Override modes on the circadian rhythm page
    // are one setting seen from both sides; Frozen Chicken takes wallpapers
    // too; Remove; Settings' wallpaper default (Latest, Circadian rhythm,
    // Custom with its picture, which asks once).
    [Theory, InlineData(false), InlineData(true)]
    public void WallpapersOfModes(bool real)
    {
        using var gui = Start("wallpaper", real, [["block", "create", "Work"], ["mode", "create", "Study"], ["mode", "add", "Study", "Work"]]);
        var sky = gui.Picture("sky.png");
        gui.Page("blocks");
        gui.Invoke("ModeCard_Study");
        if (real)
        {
            gui.Invoke("Mode_AddWallpaper");
            gui.PickFile(sky);
            gui.Find("NewWallpaperFrom").AsTextBox().Text = "09:00";
            gui.Find("NewWallpaperTo").AsTextBox().Text = "17:00";
            gui.Invoke(gui.FindButton("Add"));
            gui.WaitFor(() => gui.RanWith("mode", "wallpaper", "Study", "add", sky, "09:00", "17:00"), "kc9k mode wallpaper Study add … 09:00 17:00");
            var w = RealMode(gui, "Study")["wallpapers"]!.AsArray();
            Assert.True(w.Count == 1 && (string?)w[0]!["name"] == "sky.png" && (string?)w[0]!["from"] == "09:00", $"added: {w.ToJsonString()}");
        }
        // The bar dragged an hour later on the timeline.
        var bar = FlaUI.Core.Tools.Retry.WhileNull(() => gui.Window.FindFirstDescendant(c => c.ByName("sky.png  09:00–17:00")),
            TimeSpan.FromSeconds(20), TimeSpan.FromMilliseconds(200), throwOnTimeout: true, timeoutMessage: "no bar sky.png 09:00–17:00").Result!;
        GuiApp.Show(bar);
        bar = gui.Window.FindFirstDescendant(c => c.ByName("sky.png  09:00–17:00"))!;
        // The timeline's hour labels (every 3 h) stand 16 DIP left of their
        // line (CI: 100 %); from two of them, where 09:30 is and how long an
        // hour is. Start there, on the 5-minute grid a drag snaps to.
        var hours = gui.Window.FindAllDescendants()
            .Select(e => (Name: e.Properties.Name.ValueOrDefault ?? "", Rect: e.BoundingRectangle))
            .Where(x => x.Rect.Bottom <= bar.BoundingRectangle.Top + 2 && x.Rect.Bottom > bar.BoundingRectangle.Top - 60 &&
                        System.Text.RegularExpressions.Regex.IsMatch(x.Name, @"^\d\d:00$"))
            .Select(x => (Hour: int.Parse(x.Name[..2]), X: x.Rect.Left + 16.0)).Where(x => x.Hour is > 0 and < 24).OrderBy(x => x.Hour).ToList();
        Assert.True(hours.Count >= 2, "two hour labels over the bar: " + string.Join(", ", hours));
        var hour = (hours[^1].X - hours[0].X) / (hours[^1].Hour - hours[0].Hour);
        double At(double h) => hours[0].X + (h - hours[0].Hour) * hour;
        var b = bar.BoundingRectangle;
        var from = new System.Drawing.Point((int)Math.Round(At(9.5)), b.Top + b.Height / 2);
        gui.Front();
        GuiApp.Drag(from, new System.Drawing.Point((int)Math.Round(At(10.5)), from.Y));
        gui.WaitFor(() => gui.RanWith("mode", "wallpaper", "Study", "time", "1", "10:00", "18:00"), "kc9k mode wallpaper Study time 1 10:00 18:00 (dragged)");
        gui.Shot("dragged");
        if (real) Assert.Equal("10:00", (string?)RealMode(gui, "Study")["wallpapers"]![0]!["from"]);

        // One setting, seen from both sides.
        Assert.True(On(gui, "OverrideCircadian"), "modes override circadian rhythm at first");
        gui.Invoke("OverrideCircadian");
        gui.WaitFor(() => gui.Ran("wallpaper", "priority", "circadian"), "kc9k wallpaper priority circadian");
        if (real)
        {
            Assert.True((bool?)gui.RealState()["wallpaper"]!["override_modes"] == true, "circadian rhythm overrides modes");
            gui.Page("circadian");
            gui.WaitFor(() => On(gui, "OverrideModes"), "the circadian rhythm page's Override modes is on");
            gui.Invoke("OverrideModes");
            gui.WaitFor(() => gui.Ran("wallpaper", "priority", "modes"), "kc9k wallpaper priority modes");
            Assert.True((bool?)gui.RealState()["wallpaper"]!["override_modes"] == false, "modes win again");
            gui.Cards();
            gui.Invoke("ModeCard_Study");
            gui.WaitFor(() => On(gui, "OverrideCircadian"), "and the mode's switch shows it");
        }

        // Frozen Chicken takes wallpapers too.
        gui.Invoke("ModeBack");
        gui.Invoke("ModeCard_Frozen Chicken");
        gui.Find("Mode_AddWallpaper");
        if (real)
        {
            gui.Invoke("Mode_AddWallpaper");
            gui.PickFile(sky);
            gui.Find("NewWallpaperFrom").AsTextBox().Text = "22:00";
            gui.Find("NewWallpaperTo").AsTextBox().Text = "06:00";
            gui.Invoke(gui.FindButton("Add"));
            gui.WaitFor(() => gui.RanWith("mode", "wallpaper", "Frozen Chicken", "add"), "Frozen Chicken's wallpaper");
            Assert.Single(RealMode(gui, "Frozen Chicken")["wallpapers"]!.AsArray());
        }

        // Removing from a row.
        gui.Invoke("ModeBack");
        gui.Invoke("ModeCard_Study");
        gui.Invoke("WallpaperRemove1");
        gui.WaitFor(() => gui.Ran("mode", "wallpaper", "Study", "remove", "1"), "kc9k mode wallpaper Study remove 1");
        if (real) Assert.Empty(RealMode(gui, "Study")["wallpapers"]!.AsArray());

        // Settings: the wallpaper default.
        gui.Page("settings");
        var choice = gui.Find("WallpaperDefault").AsComboBox();
        Assert.Equal("Latest wallpaper", choice.SelectedItem?.Name);
        Assert.Contains(gui.Window.FindAllDescendants(), e => (e.Properties.Name.ValueOrDefault ?? "").Contains("last place's"));
        choice.Select("Circadian rhythm");
        gui.WaitFor(() => gui.Ran("wallpaper", "default", "circadian"), "kc9k wallpaper default circadian");
        if (!real) return;
        gui.WaitFor(() => gui.Window.FindAllDescendants().Any(e => (e.Properties.Name.ValueOrDefault ?? "").Contains("even with circadian rhythm switched off")), "what Circadian rhythm means");
        var plain = gui.Picture("plain.png");
        gui.Find("WallpaperDefault").AsComboBox().Select("Custom");
        gui.PickFile(plain);
        gui.WaitFor(() => gui.Ran("wallpaper", "default", "custom", plain), "Custom asks for a picture");
        var w2 = gui.RealState()["wallpaper"]!;
        Assert.True((string?)w2["default"] == "custom" && (string?)w2["custom_name"] == "plain.png", $"custom: {w2.ToJsonString()}");
        gui.WaitFor(() => gui.Window.FindAllDescendants().Any(e => (e.Properties.Name.ValueOrDefault ?? "").Contains("before the computer sleeps")), "and says when it shows");
        gui.Find("WallpaperDefault").AsComboBox().Select("Latest wallpaper");
        gui.WaitFor(() => gui.Ran("wallpaper", "default", "latest"), "back to Latest");
        var count = gui.Commands().Count;
        gui.Find("WallpaperDefault").AsComboBox().Select("Custom");
        gui.WaitFor(() => gui.Commands().Skip(count).Any(c => c.SequenceEqual(["wallpaper", "default", "custom"])), "Custom again, without asking");
        Assert.Equal("custom", (string?)gui.RealState()["wallpaper"]!["default"]);
        Assert.Null(gui.DesktopByName("Something went wrong"));
    }
}
