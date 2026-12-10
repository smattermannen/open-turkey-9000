// Lengths, times and states in words, as the GTK GUI words them
// (gui/kc9k-gui.py: fmt_*, duration_*, block_pills, lock_words, ...), so the
// two GUIs read alike (R-GUI-3: plain glossary words, short sentences).
using System.Globalization;
using System.Text;
using System.Text.RegularExpressions;

namespace Kc9k.Core;

/// <summary>Preferences that change how words read (§4.10 Preferences).</summary>
public static class Clock
{
    /// <summary>24-hour clock (false: 12-hour, AM/PM).</summary>
    public static bool Use24 { get; set; } = true;

    /// <summary>First day of the week: 0 Monday ... 6 Sunday (WEEKDAYS order).</summary>
    public static int FirstDay { get; set; }

    public const int DayMinutes = 1440;

    /// <summary>HH:MM, as commands and entry fields take it.</summary>
    public static string Text(double minute)
    {
        var m = Mod((int)Math.Round(minute), DayMinutes);
        return $"{m / 60:00}:{m % 60:00}";
    }

    /// <summary>A time of day for reading; end=true shows a window end at midnight as 24:00.</summary>
    public static string Show(double minute, bool end = false)
    {
        var m = (int)Math.Round(minute);
        if (!(end && m >= DayMinutes)) m = Mod(m, DayMinutes);
        if (Use24) return $"{m / 60:00}:{m % 60:00}";
        var hour = Mod(m, DayMinutes) / 60;
        var rest = Mod(m, DayMinutes) % 60;
        return $"{(hour % 12 == 0 ? 12 : hour % 12)}:{rest:00} {(hour < 12 ? "AM" : "PM")}";
    }

    /// <summary>An hour label on a time axis.</summary>
    public static string Hour(int hour)
    {
        if (Use24) return $"{hour:00}:00";
        hour = Mod(hour, 24);
        return $"{(hour % 12 == 0 ? 12 : hour % 12)} {(hour < 12 ? "AM" : "PM")}";
    }

    /// <summary>A typed time of day as the CLI reads it ('18:00', '6:30 pm';
    /// end: 24:00 and 12:00 AM are midnight, 1440); Waiting until it answers.</summary>
    public static Reading<int> Read(string? text, bool end = false) => Parser.Known(new(end ? "end" : "time", text ?? "")) switch
    {
        null => Reading<int>.Waiting,
        { Problem: string p } => new(null, p),
        var a => new((int)a.Value, null),
    };

    /// <summary>Minutes after midnight in the CLI's own HH:MM (its state, not typed text).</summary>
    public static int? FromText(string? hhmm) =>
        hhmm is { Length: 5 } t && t[2] == ':' && int.TryParse(t[..2], NumberStyles.None, CultureInfo.InvariantCulture, out var h)
        && int.TryParse(t[3..], NumberStyles.None, CultureInfo.InvariantCulture, out var m) && h <= 24 && m <= 59 ? h * 60 + m : null;

    /// <summary>The days of the week from the first day: (key, short title).</summary>
    public static IReadOnlyList<(string Key, string Title)> Weekdays
    {
        get
        {
            var all = Words.Weekdays;
            return [.. all.Skip(FirstDay), .. all.Take(FirstDay)];
        }
    }

    public static int Mod(int a, int b) => ((a % b) + b) % b;
}

public static class Words
{
    public static readonly (string Key, string Title)[] Weekdays =
        [("mon", "Mon"), ("tue", "Tue"), ("wed", "Wed"), ("thu", "Thu"), ("fri", "Fri"), ("sat", "Sat"), ("sun", "Sun")];

    /// <summary>The bit of a weekday key in a window's days (bit 0 is Sunday).</summary>
    public static int DayBit(string key) => key switch
    {
        "sun" => 1, "mon" => 2, "tue" => 4, "wed" => 8, "thu" => 16, "fri" => 32, "sat" => 64, _ => 0,
    };

    /// <summary>30 min, 2 h, 1 h 30 min.</summary>
    public static string Minutes(long minutes)
    {
        long hours = minutes / 60, rest = minutes % 60;
        if (hours == 0) return $"{rest} min";
        return $"{hours} h" + (rest != 0 ? $" {rest} min" : "");
    }

    /// <summary>A remaining time, rounded to minutes: '69 days 10 h', '2 h 5 min', '3 min'.</summary>
    public static string Seconds(long seconds)
    {
        if (seconds >= 86400)
        {
            long days = seconds / 86400, hours = seconds % 86400 / 3600;
            return $"{days} day{(days != 1 ? "s" : "")}" + (hours != 0 ? $" {hours} h" : "");
        }
        long h = seconds / 3600, rest = seconds % 3600;
        return h != 0 ? $"{h} h {rest / 60} min" : $"{Math.Max(rest / 60, 1)} min";
    }

    /// <summary>Time spent: '45s', '12m', '3h 04m'.</summary>
    public static string Spent(long seconds)
    {
        if (seconds < 60) return $"{seconds}s";
        if (seconds < 3600) return $"{seconds / 60}m";
        return $"{seconds / 3600}h {seconds % 3600 / 60:00}m";
    }

    /// <summary>A length for reading: '69 days 10 hours 40 minutes', '1 hour', '45 seconds'.</summary>
    public static string Duration(long seconds)
    {
        seconds = Math.Max(0, seconds);
        if (seconds < 60) return $"{seconds} second" + (seconds == 1 ? "" : "s");
        var parts = new List<string>();
        foreach (var (size, unit) in new[] { (86400L, "day"), (3600L, "hour"), (60L, "minute") })
        {
            var count = seconds / size;
            seconds %= size;
            if (count != 0) parts.Add($"{count} {unit}" + (count == 1 ? "" : "s"));
        }
        return string.Join(" ", parts);
    }

    /// <summary>A length as a field shows it: '2d 4h 30m', '45m', '30s'.</summary>
    public static string DurationText(long seconds)
    {
        seconds = Math.Max(0, seconds);
        if (seconds < 60) return $"{seconds}s";
        var parts = new List<string>();
        foreach (var (size, unit) in new[] { (86400L, "d"), (3600L, "h"), (60L, "m") })
        {
            var count = seconds / size;
            seconds %= size;
            if (count != 0) parts.Add($"{count}{unit}");
        }
        if (seconds != 0) parts.Add($"{seconds}s"); // W57: 90 s is "1m 30s", not "1m"
        return string.Join(" ", parts);
    }

    /// <summary>From one list to another that keeps some of its items in
    /// order and adds new ones at the end: the numbers (from 1) to remove and
    /// the items to add.</summary>
    public static (List<int> Remove, List<string> Add) ListChange(IReadOnlyList<string> current, IReadOnlyList<string> wanted)
    {
        var remove = new List<int>();
        var j = 0;
        for (var i = 0; i < current.Count; i++)
        {
            if (j < wanted.Count && current[i] == wanted[j]) j++;
            else remove.Add(i + 1);
        }
        return (remove, wanted.Skip(j).ToList());
    }

    /// <summary>A preset's label: '15 min', '1 hour', '1 day', '1 week', '30 days'.</summary>
    public static string ShortLength(long seconds)
    {
        foreach (var (size, one, many) in new[] { (604800L, "week", "weeks"), (86400L, "day", "days"), (3600L, "hour", "hours") })
            if (seconds >= size && seconds % size == 0)
            {
                var count = seconds / size;
                return $"{count} {(count == 1 ? one : many)}";
            }
        return seconds >= 60 ? $"{seconds / 60} min" : $"{seconds} s";
    }

    /// <summary>'Thursday 24 December 2099, 18:00' (by the clock preference).</summary>
    public static string Date(DateTime moment) =>
        $"{moment.ToString("dddd", CultureInfo.InvariantCulture)} {moment.Day} {moment.ToString("MMMM yyyy", CultureInfo.InvariantCulture)}, {Clock.Show(moment.Hour * 60 + moment.Minute)}";

    /// <summary>How far a moment is: 'in 3 hours', 'in 73 years'.</summary>
    public static string Until(DateTime moment, DateTime? now = null)
    {
        var seconds = (moment - (now ?? DateTime.Now)).TotalSeconds;
        if (seconds < 0) return "already passed";
        var days = seconds / 86400;
        if (days >= 730) return $"in {(int)Math.Floor(days / 365.25)} years";
        if (days >= 60) return $"in {(int)Math.Floor(days / 30.4)} months";
        var whole = (long)seconds / 60 * 60;
        return "in " + Duration(whole == 0 ? 60 : whole);
    }

    static string D(DateOnly d, string format) => d.ToString(format, CultureInfo.InvariantCulture);

    /// <summary>A time frame in words: 2 – 16 Nov 2026, 28 Oct – 3 Nov 2026.</summary>
    public static string Range(DateOnly first, DateOnly last)
    {
        if (first == last) return D(first, "d MMM yyyy");
        if (first.Year != last.Year) return $"{D(first, "d MMM yyyy")} – {D(last, "d MMM yyyy")}";
        if (first.Month != last.Month) return $"{D(first, "d MMM")} – {D(last, "d MMM yyyy")}";
        return $"{first.Day} – {D(last, "d MMM yyyy")}";
    }

    public const int StatsKeepDays = 365; // enforce.StatsKeepDays

    /// <summary>Why a statistics time frame can't be shown, or null.</summary>
    public static string? StatsRangeProblem(DateOnly first, DateOnly last, DateOnly today)
    {
        if (first > last) return "The first day is after the last.";
        if (last > today) return "The last day is still to come: statistics reach today.";
        var oldest = today.AddDays(-(StatsKeepDays - 1));
        if (first < oldest) return $"Statistics are kept for a year: the first day can be {D(oldest, "d MMM yyyy")} at the earliest.";
        return null;
    }

    /// <summary>A custom action's JSON ([{"open": "..."}, {"run": "..."}]) as "open x; run y".</summary>
    public static string CustomWords(string? json)
    {
        try
        {
            using var doc = System.Text.Json.JsonDocument.Parse(string.IsNullOrEmpty(json) ? "[]" : json);
            return string.Join("; ", doc.RootElement.EnumerateArray()
                .SelectMany(i => i.EnumerateObject().Take(1)).Select(p => $"{p.Name} {p.Value.GetString()}"));
        }
        catch (Exception) { return ""; }
    }

    /// <summary>The levels of custom security (principle 3) as they hold on
    /// Windows (W39): title, what it gives, whether it is on now.</summary>
    public static (string Title, string Detail, bool On)[] ProtectionLevels(bool strict, bool noEscape, bool resetGuard, bool firmwareLocked) =>
    [
        ("Basic", "Blocks and their locks. You keep the administrator account: a lock outlasts an impulse, but where nothing below is on, the account could still remove Killer Chicken 9000.", true),
        ("Strict mode", "During a lock or a freeze the administrator account is denied what would stop Killer Chicken 9000: its service, files and registry keys, the boot and recovery settings. Programs started from Downloads, the Desktop, Documents, the temporary folder or a removable drive are closed.", strict),
        ("Boot and hardware", "The service runs in Safe Mode too, so blocks hold there; Safe Mode stays the way out of a freeze or strict mode's lockdown if something goes wrong, until no-escape closes it. No-escape and factory reset protection turn the recovery environment off (Reset this PC and its command prompt); the installer media guard closes USB image writers; the firmware lock keeps the computer from starting another system.", noEscape || resetGuard || firmwareLocked),
    ];

    /// <summary>The level on now, in a line (W39).</summary>
    public static string ProtectionNow(bool strict, bool noEscape, bool resetGuard, bool firmwareLocked)
    {
        var levels = ProtectionLevels(strict, noEscape, resetGuard, firmwareLocked);
        var on = levels.Where(l => l.On).Select(l => l.Title.ToLowerInvariant()).ToList();
        return "On now: " + string.Join(", ", on) + (on.Count < levels.Length ? ". Nothing stricter is on until you turn it on." : ".");
    }

    static readonly Dictionary<string, string> HotkeyModifiers = new()
    {
        ["ctrl"] = "ctrl", ["control"] = "ctrl", ["primary"] = "ctrl", ["alt"] = "alt", ["shift"] = "shift",
        ["super"] = "super", ["win"] = "super", ["meta"] = "super",
    };

    /// <summary>The named keys Windows can have, lower case: blocker's namedKeys (any
    /// spelling, a few aliases), each with a virtual key in windowsKeys.</summary>
    static readonly HashSet<string> HotkeyNamedKeys = new(new[]
    {
        "enter", "esc", "del", "ins", "pageup", "pgup", "pagedown", "pgdn", "printscreen", "prtsc",
        "scrolllock", "dot", "equals", "backquote", "quote",
        "space", "return", "escape", "tab", "backspace", "home", "end", "insert", "delete", "page_up",
        "page_down", "up", "down", "left", "right", "print", "pause", "scroll_lock", "menu", "comma",
        "period", "minus", "equal", "semicolon", "slash", "grave", "bracketleft", "backslash",
        "bracketright", "apostrophe", "kp_multiply", "kp_add", "kp_subtract", "kp_decimal", "kp_divide",
        "kp_0", "kp_1", "kp_2", "kp_3", "kp_4", "kp_5", "kp_6", "kp_7", "kp_8", "kp_9",
    });

    /// <summary>Why keys typed like ctrl+alt+s can't be a hotkey, or null (blocker.ParseAccel's rules with Windows' keys).</summary>
    public static string? HotkeyProblem(string text)
    {
        var parts = text.Trim().Split('+');
        var key = parts[^1].Trim();
        if (key.Length == 0) return "Type keys such as ctrl+alt+s or win+F9.";
        var mods = new List<string>();
        foreach (var part in parts[..^1])
        {
            if (!HotkeyModifiers.TryGetValue(part.Trim().ToLowerInvariant(), out var mod))
                return $"“{part.Trim()}” isn't a modifier: use ctrl, alt, shift or win.";
            mods.Add(mod);
        }
        if (!Regex.IsMatch(key, "^[A-Za-z0-9]$") && !Regex.IsMatch(key.ToUpperInvariant(), "^F([1-9]|1[0-9]|2[0-4])$")
            && !HotkeyNamedKeys.Contains(key.ToLowerInvariant()))
            return $"“{key}” isn't a key Windows can have: use a letter, a digit, F1 to F24 or a named key such as Return, space, Home or comma.";
        if (mods.Count == 0 && !Regex.IsMatch(key.ToUpperInvariant(), "^F([1-9]|1[0-9]|2[0-4])$"))
            return "Add ctrl, alt, shift or win: only F1 to F24 work alone.";
        return null;
    }

    /// <summary>A GTK accelerator such as &lt;Primary&gt;&lt;Alt&gt;s as ctrl+alt+s (the CLI stores them so).</summary>
    public static string HotkeyKeys(string accel)
    {
        foreach (var (tag, word) in new[] { ("<Primary>", "ctrl+"), ("<Control>", "ctrl+"), ("<Alt>", "alt+"), ("<Shift>", "shift+"), ("<Super>", "win+") })
            accel = accel.Replace(tag, word);
        return accel;
    }

    /// <summary>A window in words: 'Mon, Tue 09:00–17:00'.</summary>
    public static string WindowWords(TimeWindow w)
    {
        var days = Clock.Weekdays.Where(d => (w.Days & DayBit(d.Key)) != 0).Select(d => d.Title).ToList();
        var dayText = days.Count == 7 ? "Every day" : days.Count == 0 ? "No day" : string.Join(", ", days);
        return $"{dayText} {Clock.Show(w.Start)}–{Clock.Show(w.End, true)}";
    }

    /// <summary>Days of a window for a command's --days: "mon,tue".</summary>
    public static string DaysArg(int days) =>
        string.Join(",", Weekdays.Where(d => (days & DayBit(d.Key)) != 0).Select(d => d.Key));

    /// <summary>A window as the CLI writes it: day keys Monday first, from, to.</summary>
    public static (List<string> Days, string From, string To) WindowParts(TimeWindow w)
    {
        var days = Weekdays.Where(d => (w.Days & DayBit(d.Key)) != 0).Select(d => d.Key).ToList();
        return (days, Clock.Text(w.Start), w.End >= Clock.DayMinutes ? "24:00" : Clock.Text(w.End));
    }

    /// <summary>Hours a week the windows (not allow windows) cover.</summary>
    public static double HoursAWeek(IEnumerable<TimeWindow> windows)
    {
        var covered = new HashSet<(int, int)>();
        foreach (var w in windows.Where(w => !w.Allow))
            for (var day = 0; day < 7; day++)
                if ((w.Days & (1 << day)) != 0)
                    for (var m = w.Start; m < w.End; m++) covered.Add((day, m));
        return covered.Count / 60.0;
    }

    /// <summary>A schedule's windows in a line, and its hours a week: the
    /// automation editor's windows as they are typed, not yet saved. Saved
    /// ones come worded from gui-state (W60 (12)).</summary>
    public static string ScheduleSummary(IReadOnlyList<TimeWindow> windows)
    {
        var parts = new List<string>();
        foreach (var w in windows.Take(3))
        {
            var (names, _, _) = WindowParts(w);
            var days = names.Count < 7 ? string.Join(",", names) : "daily";
            days = days.Replace("mon,tue,wed,thu,fri", "weekdays").Replace("sat,sun", "weekends");
            parts.Add($"{days} {Clock.Show(w.Start)}–{Clock.Show(w.End, true)}");
        }
        if (windows.Count > 3) parts.Add($"{windows.Count - 3} more");
        var hours = HoursAWeek(windows);
        var h = hours > 0 ? $"{Math.Round(hours, MidpointRounding.ToEven):0} h a week" : "no windows yet";
        return (parts.Count > 0 ? string.Join(", ", parts) + " · " : "") + h;
    }

    public static string Plural(int n, string one, string? many = null) => $"{n} {(n == 1 ? one : many ?? one + "s")}";

    /// <summary>"a", "a and b", "a, b and c".</summary>
    public static string And(IEnumerable<string> items)
    {
        var list = items.ToList();
        return list.Count switch
        {
            0 => "",
            1 => list[0],
            _ => string.Join(", ", list.Take(list.Count - 1)) + " and " + list[^1],
        };
    }
}

public enum PillKind { On, Locked, Lifted, Off, Warn }

public sealed record Pill(string Text, PillKind Kind);
