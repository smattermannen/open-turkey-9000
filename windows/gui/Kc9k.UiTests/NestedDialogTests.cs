using System.Text.Json.Nodes;
using FlaUI.Core.AutomationElements;
using Xunit;

namespace Kc9k.UiTests;

// W57 (§4.13, §3.10, R-LOCK-12): a dialog asked from inside another
// (Dialogs.Nested) opens, and the first comes back as it was: a hotkey with
// actions, a bypass prevention step's custom action. A hotkey preset's locks
// are confirmed with the CLI's own lines before --yes.
[Collection("gui")]
public class NestedDialogTests
{
    [Fact]
    public void AHotkeyWithActionsIsAdded()
    {
        using var gui = new GuiApp("hotkey-actions");
        gui.Page("hotkeys");
        gui.Invoke("AddHotkey");
        gui.Find("HotkeyKeys").AsTextBox().Text = "ctrl+alt+q";
        gui.Invoke("HotkeyAddAction");
        gui.Find("HotkeyActionKind"); // the action dialog, over the hotkey's
        gui.Shot("action-dialog");
        gui.Invoke(gui.FindButton("Add"));
        gui.Invoke(gui.FindButton("OK")); // Start …: no locks
        gui.Find("HotkeyActionRemove1"); // the hotkey's dialog again, with its action
        Assert.Equal("ctrl+alt+q", gui.Find("HotkeyKeys").AsTextBox().Text);
        gui.Shot("hotkey-with-action");
        gui.Invoke(gui.FindButton("Add"));
        gui.WaitFor(() => gui.RanWith("hotkey", "add", "ctrl+alt+q", "--do-json"), "kc9k hotkey add ctrl+alt+q --do-json …");
    }

    [Fact]
    public void ABypassStepsCustomActionIsSet()
    {
        using var gui = new GuiApp("nepsis-custom");
        gui.Page("settings");
        gui.Invoke("NepsisChange");
        gui.Invoke("Step1_CustomChange");
        gui.Find("AskCustom_Entry").AsTextBox().Text = "https://example.org/focus";
        gui.Invoke("AskCustom_Add");
        gui.Shot("custom-action");
        gui.Invoke(gui.FindButton("OK"));
        gui.WaitFor(() => gui.ById("Step1_custom")?.AsCheckBox().IsChecked == true, "the step's custom action ticked, its dialog back");
        gui.Shot("ladder-back");
        gui.Invoke(gui.FindButton("Save"));
        gui.WaitFor(() => gui.Commands().Any(c => c.Take(2).SequenceEqual(["bypass", "set"]) && c.Any(a => a.Contains("example.org/focus"))),
            "kc9k bypass set with the custom action");
    }

    [Fact]
    public void AHotkeyPresetsLocksAreConfirmed()
    {
        string[] use = ["preset", "use", "Quick lock", "--kind", "hotkey"];
        using var gui = new GuiApp("hotkey-preset", prepare: dir =>
        {
            GuiApp.EditState(dir, s => s["presets"]!.AsArray().Add(new JsonObject { ["kind"] = "hotkey", ["name"] = "Quick lock", ["what"] = "lock-screen for 30m" }));
            GuiApp.Respond(dir, ([.. use, "--yes"], true, "Hotkey added."),
                (use, false, "Error: this sets a lock; add --yes to confirm:\n  lock-screen for 30m, locked, set each time ctrl+alt+l is pressed"));
        });
        gui.Page("clusters");
        gui.Invoke("PresetUse_hotkey_Quick lock");
        gui.Invoke(gui.FindButton("OK")); // its own keys
        gui.FindName("• lock-screen for 30m, locked, set each time ctrl+alt+l is pressed");
        gui.Shot("confirm");
        Assert.False(gui.Ran([.. use, "--yes"]));
        gui.Invoke(gui.FindButton("Lock"));
        gui.WaitFor(() => gui.Ran([.. use, "--yes"]), "kc9k preset use … --yes after the confirmation");
    }
}
