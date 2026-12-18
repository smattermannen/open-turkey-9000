// Schedules, Places, Hotkeys and Presets (§4.4, §4.5, §4.13) against the fake kc9k.
using FlaUI.Core.AutomationElements;
using Xunit;

namespace Kc9k.UiTests;

[Collection("gui")]
public class PagesTests
{
    /// <summary>SPEC §4 Layout (owner 2026-12-18): the sidebar is Overview,
    /// Blocks, Statistics, Settings; the other pages are rows on Settings,
    /// each with "← Settings" back to it.</summary>
    [Fact]
    public void TheSidebarHoldsFourPagesAndSettingsTheRest()
    {
        using var gui = new GuiApp("sidebar");
        foreach (var key in new[] { "dashboard", "blocks", "stats", "settings" }) gui.Find("Nav_" + key);
        foreach (var key in new[] { "schedules", "places", "hotkeys", "clusters", "circadian" })
            Assert.Null(gui.ById("Nav_" + key));
        gui.Page("settings");
        gui.Shot("settings-pages");
        gui.Invoke("Open_hotkeys");
        gui.Invoke("BackToSettings_hotkeys");
        gui.Find("Open_hotkeys");
    }

    [Fact]
    public void SchedulesAreChangedOnTheirPage()
    {
        using var gui = new GuiApp("schedules");
        gui.Page("schedules");
        gui.Find("ScheduleCard_Weekend");
        gui.Shot("schedules");
        gui.Invoke("schedule_Preset_Evenings");
        gui.WaitFor(() => gui.Ran("schedule", "add", "Weekend", "--days", "daily", "--from", "18:00", "--to", "23:00", "--schedule"), "kc9k schedule add Weekend … --schedule");
        gui.Page("places");
        gui.Find("SavePlace");
        gui.Shot("places");
    }

    /// <summary>W57: the 12-hour clock shows at once, the state unchanged.</summary>
    [Fact]
    public void TheClockRedrawsThePages()
    {
        using var gui = new GuiApp("clock");
        bool Shows(string text) => gui.Window.FindAllDescendants().Any(e => (e.Properties.Name.ValueOrDefault ?? "").Contains(text));
        gui.Page("schedules");
        gui.Find("ScheduleCard_Weekend");
        gui.WaitFor(() => Shows("–") && !Shows(" PM"), "the schedules on a 24-hour clock");
        gui.Page("settings");
        gui.Find("PrefClock").AsComboBox().Select("12-hour (2:30 PM)");
        gui.Page("schedules");
        gui.WaitFor(() => Shows(" AM") || Shows(" PM"), "the schedules on a 12-hour clock, the state unchanged");
        gui.Shot("twelve-hour");
    }

    [Fact]
    public void AHotkeyThatStartsABlock()
    {
        using var gui = new GuiApp("hotkeys");
        gui.Page("hotkeys");
        gui.Find("Hotkeys");
        gui.Shot("hotkeys");
        gui.Invoke("AddStartHotkey");
        gui.Find("HotkeyKeys").AsTextBox().Text = "ctrl+alt+r";
        gui.Shot("hotkey-dialog");
        gui.Invoke(gui.FindButton("Add"));
        gui.WaitFor(() => gui.Ran("hotkey", "add", "ctrl+alt+r", "Evening"), "kc9k hotkey add ctrl+alt+r Evening");
    }

    [Fact]
    public void APresetIsUsedOnABlock()
    {
        using var gui = new GuiApp("presets");
        gui.Page("clusters");
        gui.Find("PresetUse_schedule_Weekend preset");
        gui.Shot("presets");
        gui.Invoke("PresetUse_schedule_Weekend preset");
        gui.Invoke(gui.FindButton("OK"));
        gui.WaitFor(() => gui.Ran("preset", "use", "Weekend preset", "Evening", "--kind", "schedule"), "kc9k preset use");
    }
}

[Collection("gui")]
public class SettingsStatsTests
{
    [Fact]
    public void StatisticsShowTheRecordedWeek()
    {
        using var gui = new GuiApp("stats");
        gui.Page("stats");
        gui.WaitFor(() => gui.Find("StatsTotal").Name.StartsWith("Total: ") && gui.Find("StatsTotal").Name != "Total: 0s", "a total");
        gui.Shot("websites");
        gui.Invoke("StatsKind_blocked");
        gui.WaitFor(() => gui.Find("StatsTotal").Name.EndsWith("×"), "times blocked as counts");
        gui.Shot("blocked");
        Assert.True(gui.Ran("stats", "--json", "--days", "7"));
        Assert.True(gui.RanWith("stats", "--json", "--top", "5")); // the CLI lists the most used (W60 (12))
    }

    [Fact]
    public void SettingsRunTheirCommands()
    {
        using var gui = new GuiApp("settings");
        gui.Page("settings");
        gui.Find("TamperChange");
        gui.Shot("settings");
        gui.Invoke("Browser_safesearch");
        gui.WaitFor(() => gui.Ran("browser", "safesearch", "on"), "kc9k browser safesearch on");
        gui.Invoke("TamperChange");
        gui.Find("Tamper_clock");
        gui.Shot("tamper");
        gui.Invoke("Tamper_private");
        gui.Invoke(gui.FindButton("OK"));
        gui.WaitFor(() => gui.Ran("tamper", "private", "on"), "kc9k tamper private on");
    }
}

[Collection("gui")]
public class CircadianTests
{
    [Fact]
    public void ClipsWallpapersAndDarkMode()
    {
        using var gui = new GuiApp("circadian");
        gui.Page("circadian");
        gui.Find("Clip_kelvin");
        gui.Find("WallpaperSet1");
        gui.Shot("circadian");
        gui.Invoke("CircadianUsePreset");
        gui.Invoke(gui.FindButton("Replace"));
        gui.WaitFor(() => gui.Ran("circadian", "preset", "natural"), "kc9k circadian preset natural");
        gui.Invoke("Dark_dark");
        gui.WaitFor(() => gui.Ran("circadian", "dark", "dark"), "kc9k circadian dark dark");
    }
}
