// Appearance and conveniences are preferences of whoever runs the GUI, so
// they live in their own %APPDATA%\kc9k\gui.json, not in the KC9K database
// (as the GTK GUI's ~/.config/kc9k/gui.json). KC9K_GUI_PREFS moves it (tests).
using System.Text.Json;
using System.Text.Json.Serialization;
using Kc9k.Core;

namespace Kc9k.Gui;

public sealed class Prefs
{
    public string Theme { get; set; } = "system"; // system, light, dark
    public int Darkness { get; set; } = 30;       // §4.10: dark grey (0) to black (100)
    public bool Clock24 { get; set; } = true;
    public int FirstDay { get; set; }              // 0 Monday ... 6 Sunday
    public bool Tray { get; set; } = true;
    public bool OpenAtLogin { get; set; }
    public int AccessIdleMinutes { get; set; }
    public Dictionary<string, double> ListHeights { get; set; } = [];
    public int WindowWidth { get; set; } = 1180;
    public int WindowHeight { get; set; } = 820;
    public bool WindowMaximized { get; set; }
    /// <summary>Where the window was (W37); null until it was moved once.</summary>
    public int? WindowX { get; set; }
    public int? WindowY { get; set; }
    /// <summary>"dashboard" (the Overview) or "last": the page open when the window closed (W37).</summary>
    public string OpenOn { get; set; } = "dashboard";
    public string LastPage { get; set; } = "dashboard";
    public string StatsRange { get; set; } = "week";
    /// <summary>Blocks saved with no action without asking (owner 2026-12-15).</summary>
    public List<string> NoActionOk { get; set; } = [];
    /// <summary>Blacklists and phrase sets ("block\tlist") saved with no action
    /// without asking (owner 2026-12-16; NoActionOk is the older whole-block form).</summary>
    public List<string> NoActionQuiet { get; set; } = [];

    // Before Current: static fields are set in the order written.
    static readonly JsonSerializerOptions Options = new() { PropertyNamingPolicy = JsonNamingPolicy.SnakeCaseLower, WriteIndented = true };

    [JsonIgnore] public static Prefs Current { get; private set; } = Load();

    /// <summary>The folder of gui.json (the crash note goes beside it, W52).</summary>
    public static string Folder => Path.GetDirectoryName(PathOf()) ?? ".";

    static string PathOf()
    {
        var env = Environment.GetEnvironmentVariable("KC9K_GUI_PREFS");
        if (!string.IsNullOrEmpty(env)) return env;
        return Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.ApplicationData), "kc9k", "gui.json");
    }

    static Prefs Load()
    {
        Prefs prefs;
        try { prefs = JsonSerializer.Deserialize<Prefs>(File.ReadAllText(PathOf()), Options) ?? new(); }
        catch (Exception) { prefs = new(); }
        Clock.Use24 = prefs.Clock24;
        Clock.FirstDay = Math.Clamp(prefs.FirstDay, 0, 6);
        return prefs;
    }

    public void Save()
    {
        Clock.Use24 = Clock24;
        Clock.FirstDay = Math.Clamp(FirstDay, 0, 6);
        try
        {
            var path = PathOf();
            Directory.CreateDirectory(Path.GetDirectoryName(path)!);
            File.WriteAllText(path, JsonSerializer.Serialize(this, Options));
        }
        catch (Exception e) { Log.Write("prefs: " + e.Message); } // the choice still applies until the GUI closes
    }
}
