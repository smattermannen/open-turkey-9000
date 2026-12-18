// Kc9k.Core against the GTK GUI's behaviour (gui/kc9k-gui.py) and the real
// CLI's output (fixtures captured by fixtures/make-fixtures.sh).
using FakeKc9k;
using Kc9k.Core;
using Xunit;

namespace Kc9k.Tests;

public class ListDiffTests
{
    // Owner 2026-12-16 (editing was slow): one entry added to or removed
    // from a list of 100,000 is one row; any change, applied as the span
    // says, gives exactly the new list.
    [Fact]
    public void OneChangedSpan()
    {
        var big = Enumerable.Range(0, 100000).Select(i => $"site{i}.example").ToList();
        var one = big.Take(500).Append("new.example").Concat(big.Skip(500)).ToList();
        Assert.Equal((500, 0, 1), ListDiff.Span(big, one));
        Assert.Equal((500, 1, 0), ListDiff.Span(one, big));
        Assert.Equal((100000, 0, 0), ListDiff.Span(big, big));
        List<List<string>> cases = [["a", "b", "c"], ["a", "c"], ["c", "a"], [], ["a", "a", "a"], ["a"], ["x", "a", "b", "c", "y"]];
        foreach (var from in cases)
            foreach (var to in cases)
            {
                var (start, gone, added) = ListDiff.Span(from, to);
                var applied = from.ToList();
                applied.RemoveRange(start, gone);
                applied.InsertRange(start, to.Skip(start).Take(added));
                Assert.Equal(to, applied);
            }
    }
}

public class BlockLineTests
{
    [Fact]
    public void SaysOnlyWhatDiffersFromAPlainBlock()
    {
        var plain = new Block { Name = "plain", Continuous = true, Words = new BlockWords { Breaks = "No breaks", Pills = [new() { Text = "Off", Kind = "off" }] } };
        Assert.Equal("", BlockLine.Meta(plain));
        var work = new Block
        {
            Name = "work", Active = true, Enabled = false, Continuous = false,
            Words = new BlockWords
            {
                Breaks = "Breaks: 10 min every hour", Windows = ["Mon–Fri 09:00–17:00", "Sat 10:00–12:00"],
                Pills = [new() { Text = "Lifted now", Kind = "lifted" }, new() { Text = "Password lock", Kind = "locked" }, new() { Text = "Text lock", Kind = "locked" }],
            },
        };
        Assert.Equal("Lifted now · Mon–Fri 09:00–17:00 +1 · Breaks: 10 min every hour · Password lock · Text lock", BlockLine.Meta(work));
    }
}

public class PhraseTextTests
{
    // Owner 2026-12-15: phrases and term sets have names, written as
    // db.Phrase.String writes them (defaults left out).
    [Fact]
    public void NamesWrittenLikeTheCli()
    {
        var p = new Phrase
        {
            Name = "Cars",
            Sets = [new WordSet { Name = "Colour", Terms = ["red", "blue"], Necessary = true }, new WordSet { Name = "Term set 2", Terms = ["car", "bike"], Necessary = true }],
        };
        Assert.Equal("Cars: [Colour: red, blue] [car, bike]", PhraseText.Named(p));
        Assert.Equal("[red, blue] [car, bike]", PhraseText.Of(p));
        p.Name = "Phrase 3";
        Assert.Equal("[Colour: red, blue] [car, bike]", PhraseText.Named(p));
        Assert.Equal("Phrase 3", PhraseText.Shown(p));
        Assert.Equal("Phrase 2", PhraseText.NextName([new Phrase { Name = "Phrase 1" }, new Phrase { Name = "Phrase 3" }]));
        Assert.Equal("a b", PhraseText.CleanName(" a:[b] "));
    }
}

[Collection("Clock")]
public class WordsTests
{
    [Fact]
    public void WordsLengths()
    {
        Assert.Equal("2 days 4 hours", Words.Duration(187200));
        Assert.Equal("1 hour", Words.Duration(3600));
        Assert.Equal("45 seconds", Words.Duration(45));
        Assert.Equal("2d 4h 30m", Words.DurationText(189000));
        Assert.Equal("30s", Words.DurationText(30));
        Assert.Equal("1m 30s", Words.DurationText(90)); // W57: the tamper grace's 90 s
        // W57: a mode's custom actions changed by adding first, removing after.
        var (gone, added) = Words.ListChange(["open a", "open b", "open d"], ["open a", "open d", "run c"]);
        Assert.Equal([2], gone);
        Assert.Equal(["run c"], added);
        Assert.Equal("69 days 10 h", Words.Seconds(69 * 86400 + 10 * 3600 + 40 * 60));
        Assert.Equal("2 h 5 min", Words.Seconds(7500));
        Assert.Equal("1 min", Words.Seconds(10));
        Assert.Equal("1 week", Words.ShortLength(604800));
        Assert.Equal("30 days", Words.ShortLength(30 * 86400));
        Assert.Equal("1 h 30 min", Words.Minutes(90));
    }

    [Fact]
    public void ShowsClocks()
    {
        Clock.Use24 = false;
        try { Assert.Equal("6:30 PM", Clock.Show(18 * 60 + 30)); }
        finally { Clock.Use24 = true; }
        Assert.Equal("24:00", Clock.Show(1440, end: true));
        Assert.Equal("00:00", Clock.Show(1440));
        Assert.Equal(1440, Clock.FromText("24:00"));
        Assert.Null(Clock.FromText("6pm")); // the CLI's own HH:MM only
    }

    [Fact]
    public void WordsTimeFrames()
    {
        Assert.Equal("in 73 years", Words.Until(new DateTime(2099, 12, 24, 18, 0, 0), new DateTime(2026, 11, 21)));
        Assert.NotNull(Words.StatsRangeProblem(new(2026, 11, 3), new(2026, 11, 2), new(2026, 11, 21)));
        Assert.Null(Words.StatsRangeProblem(new(2026, 11, 1), new(2026, 11, 21), new(2026, 11, 21)));
    }

    [Fact]
    public void ChecksHotkeys()
    {
        Assert.Null(Words.HotkeyProblem("ctrl+alt+s"));
        Assert.Null(Words.HotkeyProblem("F9"));
        Assert.Null(Words.HotkeyProblem("win+F9"));
        Assert.NotNull(Words.HotkeyProblem("s"));
        Assert.NotNull(Words.HotkeyProblem("hyper+s"));
        // Windows' keys (W59): named keys in any spelling, no others.
        Assert.Null(Words.HotkeyProblem("ctrl+alt+return"));
        Assert.Null(Words.HotkeyProblem("ctrl+Enter"));
        Assert.Null(Words.HotkeyProblem("alt+PAGE_UP"));
        Assert.Null(Words.HotkeyProblem("ctrl+f12"));
        Assert.NotNull(Words.HotkeyProblem("ctrl+alt+XF86Calculator"));
        Assert.NotNull(Words.HotkeyProblem("ctrl+F25"));
        Assert.NotNull(Words.HotkeyProblem("ctrl+_"));
        Assert.Equal("ctrl+alt+w", Words.HotkeyKeys("<Primary><Alt>w"));
    }

    [Fact]
    public void SummarisesSchedules()
    {
        var weekdays = new TimeWindow { Days = 62, Start = 540, End = 1020 };
        var weekend = new TimeWindow { Days = 65, Start = 0, End = 1440 };
        Assert.Equal("weekdays 09:00–17:00, weekends 00:00–24:00 · 88 h a week", Words.ScheduleSummary([weekdays, weekend]));
        Assert.Equal("no windows yet", Words.ScheduleSummary([]));
        Assert.Equal("mon,tue,wed,thu,fri", Words.DaysArg(62));
    }
}

public class CircadianTests
{
    [Fact]
    public void ReadsTheRealView()
    {
        var v = CircadianView.Parse(File.ReadAllText(Path.Combine(AppContext.BaseDirectory, "fixtures", "circadian.json")));
        Assert.Equal(["backlight", "software", "kelvin"], v.Lanes.Select(l => l.Name));
        Assert.Contains(v.Presets, p => p.Name == "natural");
        Assert.Equal("sky.png", Assert.Single(v.Wallpapers).Name);
        Assert.Equal("system", v.Dark.Mode);
        var kelvin = v.Lanes[2];
        Assert.Equal(6500, Clips.Value(kelvin.Points, 12 * 60));
        Assert.Equal(2300, Clips.Value(kelvin.Points, 2 * 60));
        Assert.StartsWith("04:30=2300.0 06:00=3400.0~0.50", Clips.Text(kelvin.Points));
    }

    // The same samples as circadian.TestShapeMirrors and the GTK clip_shape (A14).
    [Theory]
    [InlineData(0.25, -0.5, true, 0.065025)]
    [InlineData(0.75, 0.5, true, 0.934975)]
    [InlineData(0.25, 0.5, true, 0.4328578561)]
    [InlineData(0.75, -0.5, true, 0.5671421439)]
    [InlineData(0.25, 0.5, false, 0.065025)]
    [InlineData(0.3, 0, true, 0.3)]
    public void ClipsShapeSamples(double x, double tension, bool rising, double want) =>
        Assert.Equal(want, Clips.Shape(x, tension, rising), 6);

    [Fact]
    public void ClipsShapeMirrors()
    {
        foreach (var t in new[] { 0.3, 0.8, 1 })
            for (var k = 0; k <= 20; k++)
                Assert.Equal(1 - Clips.Shape(1 - k / 20.0, t, true), Clips.Shape(k / 20.0, -t, true), 9);
        foreach (var t in new[] { -1.0, 1 })
        {
            Assert.True(Clips.Shape(1e-6, t, true) / 1e-6 < 7, "no corner at the start");
            Assert.True((1 - Clips.Shape(1 - 1e-6, t, true)) / 1e-6 < 7, "no corner at the end");
        }
    }
    // The curve modes, as circadian.TestCurveModes (owner 2026-12-15: FL
    // Studio's single curve, double curve, hold and stairs).
    [Fact]
    public void ClipsCurveModes()
    {
        List<ClipPoint> points =
        [
            new() { Minute = 360, Value = 20, Mode = "hold" },
            new() { Minute = 720, Value = 80, Tension = 0.5, Mode = "stairs" },
            new() { Minute = 1080, Value = 40, Mode = "double" },
        ];
        Assert.Equal("06:00=20.0@hold 12:00=80.0~0.50@stairs 18:00=40.0@double", Clips.Text(points));
        Assert.Equal(20, Clips.Value(points, 11 * 60));
        var (a, b) = (Clips.Value(points, 13 * 60)!.Value, Clips.Value(points, 13 * 60 + 10)!.Value);
        Assert.True(a == b && a < 80 && a > 40, $"stairs are steps, not a line: {a}, {b}");
        Assert.InRange(Clips.ModeShape("double", 0.5, 0.8, true), 0.49, 0.51);
    }
}

public class SeriesTests
{
    [Fact]
    public void AColourFollowsItsName()
    {
        var series = new Series();
        var first = series.Assign(["a", "b", "c"]);
        var second = series.Assign(["c", "a", "d"]);
        Assert.Equal(first["a"], second["a"]);
        Assert.Equal(first["c"], second["c"]);
        Assert.NotEqual(first["b"], second["d"]); // b's slot is remembered: d takes a fresh one
        var many = series.Assign([.. Enumerable.Range(0, 9).Select(i => "n" + i)]);
        Assert.Equal(2, many.Values.Count(v => v is null));
        Assert.Equal(7, many.Values.Where(v => v is not null).Distinct().Count());
    }
}

public class StateTests
{
    static string Fixture(string name) => File.ReadAllText(Path.Combine(AppContext.BaseDirectory, "fixtures", name));

    [Fact]
    public void ReadsTheRealGuiState()
    {
        var s = GuiState.Parse(Fixture("gui-state.json"));
        Assert.Contains(s.Blocks, b => b.Name == "Work");
        var work = s.FindBlock("Work")!;
        Assert.True(work.Active);
        Assert.True(work.Held);
        Assert.Equal(["timer"], work.LockOrder);
        Assert.Equal("Study", work.Mode);
        Assert.Contains(work.Lists, l => l.Name == "Shopping" && l.Entries.Contains("amazon.com"));
        Assert.Contains(work.Lists, l => l.IsExceptions && l.Entries.Contains("music.youtube.com"));
        var gossip = Assert.Single(work.PhraseSets);
        Assert.Equal("[celebrity, star] [divorce, scandal]", gossip.Phrases[0].Text);
        Assert.Equal(["celebrity", "star"], gossip.Phrases[0].Sets[0].Terms);
        Assert.StartsWith("Locked, ", work.Words.Lock);
        var social = s.FindBlock("Social media")!;
        Assert.Equal(["timer", "delay"], social.LockOrder);
        Assert.True(social.Automation.DefaultOn);
        Assert.True(social.ScheduleWindows[0].Allow);
        Assert.Contains(s.Modes, m => m.Monk);
        Assert.Contains(s.Modes, m => m.Freeze && m.Name == Tables.FrozenChicken);
        Assert.Equal(["Games", "Work"], s.FindMode("Study")!.Blocks);
        Assert.Equal("Weekend", Assert.Single(s.Schedules).Name);
        Assert.Equal(65, s.Schedules[0].Windows[0].Days); // Saturday and Sunday
        Assert.True(s.Browser["safesearch-google"]);
        Assert.True(s.AnythingLocked);
        Assert.Equal([2, 5], s.Notifications.Advance);
        Assert.Equal("found", s.Notifications.Action);
        Assert.Equal("warning", s.Nepsis.Steps[0].Actions[0].Action);
        Assert.Equal("ctrl+alt+w", Words.HotkeyKeys(s.Hotkeys[0].Keys));
        Assert.NotEmpty(s.SocialPresets);
    }

    [Fact]
    public void ReadsTheRealStats()
    {
        var stats = StatsOutput.Parse(Fixture("stats.json"));
        Assert.True(stats.Enabled);
        Assert.Contains(stats.Rows, r => r.Kind == "site" && r.Name == "youtube.com");
        Assert.Contains(stats.Rows, r => r.Kind == "blocked-block" && r.Name == "Work");
    }

    [Fact]
    public void ReadsTheCliWords()
    {
        // W60 (12): the words are the CLI's (internal/cli/guiwords.go, tested there).
        var s = GuiState.Parse(Fixture("gui-state.json"));
        var evening = s.FindBlock("Evening")!;
        Assert.Equal("Breaks: Pomodoro", evening.Words.Breaks);
        Assert.Equal("Unlocked", evening.Words.Lock);
        Assert.Equal(new Pill("Lifted now", PillKind.Lifted), evening.Words.Pills[0].ToPill());
        var social = s.FindBlock("Social media")!;
        var pills = social.Words.Pills.Select(p => p.ToPill()).ToList();
        Assert.StartsWith("Locked ", pills[1].Text); // the timer lock first: R-LOCK-6 order
        Assert.Equal(PillKind.Locked, pills[1].Kind);
        Assert.StartsWith("Delay ", pills[2].Text);
        Assert.Equal("Breaks: allowance", s.FindBlock("Games")!.Words.Breaks);
        Assert.Contains("h a week", s.Schedules[0].Summary);
        Assert.Equal("Sat, Sun 00:00–24:00", s.Schedules[0].WindowWords[0]);
        Assert.Equal("5 stopped things within 10 min: show a warning. 0 so far.", s.NepsisWords);
        Assert.All(s.Browsers, b => Assert.NotEmpty(b.Status));
    }
}

/// <summary>W60 (12): typed fields are read by a real kc9k (gui-parse),
/// KC9K_PARSE_EXE (check.sh and CI build one).</summary>
public static class RealParser
{
    public static void Use()
    {
        var exe = Environment.GetEnvironmentVariable("KC9K_PARSE_EXE");
        Assert.True(exe is { Length: > 0 } && File.Exists(exe), "KC9K_PARSE_EXE (a built kc9k) is not set: windows/gui/check.sh builds one");
        // A scratch database: on Windows the command then runs here, not in the service.
        Environment.SetEnvironmentVariable("KC9K_DB", Path.Combine(Path.GetTempPath(), "kc9k-parse-test.db"));
        Parser.Process ??= new ProcessCli(exe);
    }

    /// <summary>f once every field it reads has the CLI's answer.</summary>
    public static async Task<T> Read<T>(Func<T> f)
    {
        Use();
        for (var i = 0; i < 20; i++)
        {
            var r = f();
            if (!Parser.Busy) return r;
            await Parser.SettleAsync();
        }
        return f();
    }
}

[Collection("Clock")]
public class ParserTests
{
    [Fact]
    public async Task LengthsAreReadByTheCli()
    {
        var rule = new DurationRule();
        Assert.Equal(187200, (await RealParser.Read(() => rule.Read("2 days and 4 hours"))).Value);
        Assert.Equal("2 days 4 hours", rule.Describe("2 days and 4 hours"));
        Assert.Equal(5400, (await RealParser.Read(() => rule.Read("1,5h"))).Value);
        Assert.Equal(2700, (await RealParser.Read(() => rule.Read("45"))).Value);
        Assert.Equal(45, (await RealParser.Read(() => new DurationRule { Bare = 1, Minimum = 1 }.Read("45"))).Value);
        foreach (var bad in new[] { "2 4h", "3 parsecs", "h", "１h", "999999999999999999w" })
            Assert.Equal("Type a length such as 45m, 2h 30m, 3d or 1w.", (await RealParser.Read(() => rule.Read(bad))).Problem);
    }

    [Fact]
    public async Task TimesAreReadByTheCli()
    {
        Assert.Equal(18 * 60 + 30, (await RealParser.Read(() => Clock.Read("6:30 pm"))).Value);
        Assert.Equal(18 * 60, (await RealParser.Read(() => Clock.Read("18.00"))).Value);
        Assert.Equal(0, (await RealParser.Read(() => Clock.Read("12am"))).Value);
        Assert.Equal(1440, (await RealParser.Read(() => Clock.Read("12:00 AM", end: true))).Value); // W57: midnight ends a window
        Assert.Equal(1440, (await RealParser.Read(() => Clock.Read("24:00", end: true))).Value);
        Assert.NotNull((await RealParser.Read(() => Clock.Read("25:00"))).Problem);
        Assert.NotNull((await RealParser.Read(() => Clock.Read("13pm"))).Problem);
        Assert.NotNull((await RealParser.Read(() => Clock.Read("１８:００"))).Problem); // W58: full-width digits refused, not thrown
    }

    [Fact]
    public async Task EntriesAreSplitByTheCli()
    {
        RealParser.Use();
        Assert.Equal(["a.com", "b.com"], (await Parser.AskAsync(new ParseRequest("entries", "a.com  b.com"))).Entries);
        Assert.Equal(["cars (red, big)"], (await Parser.AskAsync(new ParseRequest("entries", "cars (red, big)"))).Entries);
        Assert.Equal(["(red, big) cars"], (await Parser.AskAsync(new ParseRequest("entries", "(red, big) cars"))).Entries);
        // W57: no overflow, the entry is kept (and refused by the command if wrong).
        Assert.Equal(["(a,b):99999999999"], (await Parser.AskAsync(new ParseRequest("entries", "(a,b):99999999999"))).Entries);
    }

    [Fact]
    public void AFieldWaitsForItsAnswer()
    {
        var spec = new LockSpec { Timer = TimerMode.For, TimerText = "17h 3m (not asked yet)" };
        var before = Parser.Process;
        var silent = new Silent();
        Parser.Process = silent;
        try
        {
            Assert.True(spec.TimerRule.Read(spec.TimerText).IsWaiting);
            Assert.Equal("", spec.Problem()); // not valid, nothing said yet
            Assert.Empty(spec.TimerFlags());
        }
        finally
        {
            Parser.Process = before;
            silent.Answer.SetResult(new CliResult(false, "")); // no flush left waiting for the tests after
        }
    }

    [Fact]
    public async Task AWaitingFieldLooksAgainOnceAnswered()
    {
        RealParser.Use();
        var rule = new DurationRule();
        const string text = "3h 7m (looked at again)";
        Assert.True(rule.Read(text).IsWaiting);
        var again = 0;
        Parser.WhenAnswered(() => { again++; Assert.False(rule.Read(text).IsWaiting); });
        for (var i = 0; i < 20 && again == 0; i++) await Parser.SettleAsync();
        Assert.Equal(1, again);
        Assert.False(rule.Read(text).Ok);
        await Parser.SettleAsync();
        Assert.Equal(1, again); // once, not on every answer after
    }

    sealed class Silent : ICliProcess
    {
        public readonly TaskCompletionSource<CliResult> Answer = new();
        public Task<CliResult> RunAsync(IReadOnlyList<string> args, string? stdin = null, TimeSpan? timeout = null) => Answer.Task;
    }
}

[Collection("Clock")]
public class LockSpecTests
{
    [Fact]
    public async Task FlagsInTheDialogsOrder()
    {
        var spec = new LockSpec(relockAny: true)
        {
            Timer = TimerMode.For, TimerText = "2d 4h", Restart = true, Password = "pw", PasswordAgain = "pw",
            Typing = true, TextStyle = "words", CharsText = "500", DelayText = "1h", RangeOn = true, RelockText = "30m",
        };
        Assert.Null(await RealParser.Read(() => spec.Problem()));
        var chosen = await RealParser.Read(() => spec.Chosen());
        Assert.Equal(["--for", "3120m"], chosen[0].Flags);
        Assert.Equal(["--restart"], chosen[1].Flags);
        Assert.Equal(["--password-stdin"], chosen[2].Flags);
        Assert.Equal(["--lock", "--lock-chars", "500", "--lock-words"], chosen[3].Flags);
        Assert.Equal(["--delay", "60m"], chosen[4].Flags);
        Assert.Equal(["--range", "mon,tue,wed,thu,fri 09:00-17:00"], chosen[5].Flags);
        Assert.Equal(["--relock", "30m"], spec.RelockFlags());
        Assert.Equal("pw", spec.Secret);
        // W57: a range lock to midnight, typed on a 12-hour clock.
        spec.RangeFrom = "6 pm";
        spec.RangeTo = "12:00 AM";
        Assert.Equal("mon,tue,wed,thu,fri 18:00-24:00", await RealParser.Read(() => spec.RangeSpec()));
    }

    [Fact]
    public async Task SaysWhatIsWrong()
    {
        var spec = new LockSpec { Password = "a", PasswordAgain = "b" };
        Assert.Equal("The two passwords differ.", await RealParser.Read(() => spec.Problem()));
        spec = new LockSpec { Timer = TimerMode.For, TimerText = "30s" };
        Assert.Equal("At least 1 minute.", await RealParser.Read(() => spec.Problem()));
        spec = new LockSpec { Timer = TimerMode.Until, UntilDay = new DateTime(2000, 1, 1), UntilTime = "18:00" };
        Assert.Equal("That moment has passed: pick a later date or time.", await RealParser.Read(() => spec.Problem()));
        spec = new LockSpec { Timer = TimerMode.Until, UntilDay = new DateTime(2099, 12, 24), UntilTime = "18:00" };
        Assert.Null(await RealParser.Read(() => spec.Problem()));
        Assert.Equal(["--until", "2099-12-24 18:00"], spec.TimerFlags());
        Assert.Equal("timer lock until Thursday 24 December 2099, 18:00", spec.TimerWords());
        spec = new LockSpec { RangeOn = true };
        spec.RangeDays.Clear();
        Assert.Equal("Range lock: pick at least one day.", await RealParser.Read(() => spec.Problem()));
    }

    [Fact]
    public async Task SettingRelockOnlyWithPasswordOrText()
    {
        var spec = new LockSpec(relockAny: false) { Timer = TimerMode.For, TimerText = "1h", RelockText = "30m" };
        Assert.Empty(await RealParser.Read(() => spec.RelockFlags()));
        spec.Typing = true;
        Assert.Equal(["--relock", "30m"], await RealParser.Read(() => spec.RelockFlags()));
        Assert.EndsWith(", re-lock 30 minutes after unlocking", (await RealParser.Read(() => spec.Chosen()))[1].Words);
    }

    [Fact]
    public async Task TimerBehindOtherLocksWaits()
    {
        var spec = new LockSpec { Timer = TimerMode.For, TimerText = "1h" };
        var chosen = await RealParser.Read(() => spec.Chosen());
        var waiting = LockSpec.Waiting(chosen, ["password"]);
        Assert.Equal("timer lock for 1 hour, counting from when the locks before it are unlocked (time the computer is off doesn't count)", waiting[0].Words);
        Assert.Equal(chosen[0].Words, LockSpec.Waiting(chosen, ["timer"])[0].Words);
    }

    [Fact]
    public async Task DurationRuleNeverClamps()
    {
        var rule = new DurationRule { Minimum = 60, Maximum = 86400, WhyMax = "A day at most." };
        Assert.Equal("At most 1 day. A day at most.", (await RealParser.Read(() => rule.Read("2d"))).Problem);
        Assert.Equal("Use whole minutes (the commands take minutes).", (await RealParser.Read(() => rule.Read("90s"))).Problem);
        Assert.Equal(5400, (await RealParser.Read(() => rule.Read("90m"))).Value);
        var zero = new DurationRule { Zero = "No re-lock" };
        Assert.Equal(0, (await RealParser.Read(() => zero.Read(""))).Value);
        Assert.Equal("90m", zero.Arg(5400));
        Assert.Equal("At most 5000.", (await RealParser.Read(() => new NumberRule(1, 5000).Read("6000"))).Problem);
    }
}

public class CliTests
{
    sealed class Recorder : ICliProcess
    {
        public List<(IReadOnlyList<string> Args, string? Stdin)> Calls { get; } = [];
        public Task<CliResult> RunAsync(IReadOnlyList<string> args, string? stdin = null, TimeSpan? timeout = null)
        {
            Calls.Add((args, stdin));
            return Task.FromResult(new CliResult(true, ""));
        }
    }

    [Fact]
    public async Task PasswordsGoFirstOnStandardInput()
    {
        var r = new Recorder();
        var session = new CliSession(r) { SettingsPassword = "set", SettingsPasswordSet = true };
        session.AccessPasswords.Add("acc");
        await session.RunAsync(["start", "Work", "--password-stdin"], "lockpw\n");
        Assert.Equal(["--access-lines", "1", "--settings-line", "start", "Work", "--password-stdin"], r.Calls[0].Args);
        Assert.Equal("acc\nset\nlockpw\n", r.Calls[0].Stdin);
    }

    [Fact]
    public void RecognisesPasswordRefusals()
    {
        Assert.Equal("settings", new CliResult(false, "Error: this needs the access password (settings)").AccessArea);
        Assert.True(new CliResult(false, "Error: this change needs the settings password").NeedsSettingsPassword);
        Assert.Null(new CliResult(true, "needs the access password (x)").AccessArea);
    }

    [Fact]
    public void ChangesToAnOpenedBlockGoToItsDraft()
    {
        Assert.Equal(["block", "add", "Work (draft)", "x.com"], Drafts.ToDraft(["block", "add", "Work", "x.com"], "Work", true));
        Assert.Equal(["list", "copy", "Other", "Blocked", "Work (draft)", "Blocked"],
            Drafts.ToDraft(["list", "copy", "Other", "Blocked", "Work", "Blocked"], "Work", true));
        Assert.Equal(["bypass", "set", "--block", "Work (draft)"], Drafts.ToDraft(["bypass", "set", "--block", "Work"], "Work", true));
        Assert.Equal(["preset", "use", "Mine", "Work (draft)", "--kind", "lists"],
            Drafts.ToDraft(["preset", "use", "Mine", "Work", "--kind", "lists"], "Work", true));
        Assert.Null(Drafts.ToDraft(["start", "Work"], "Work", true)); // the block's menu applies at once
        Assert.Null(Drafts.ToDraft(["block", "add", "Other", "x.com"], "Work", true));
        Assert.Equal(["list", "show", "Work (draft)"], Drafts.ToDraft(["list", "show", "Work"], "Work", false));
    }

    [Fact]
    public async Task TheFakeReplaysAndRecords()
    {
        var dir = Path.Combine(Path.GetTempPath(), "kc9k-fake-" + Guid.NewGuid());
        Directory.CreateDirectory(dir);
        try
        {
            foreach (var f in Directory.GetFiles(Path.Combine(AppContext.BaseDirectory, "fixtures")))
                File.Copy(f, Path.Combine(dir, Path.GetFileName(f)));
            File.WriteAllText(Path.Combine(dir, "responses.json"),
                """[{"args": ["stop", "Work"], "ok": false, "output": "Error: block 'Work' is locked"}]""");
            var (code, output) = FakeCli.Run(["--access-lines", "1", "gui-state"], "pw\n", dir);
            Assert.Equal(0, code);
            Assert.NotNull(GuiState.Parse(output).FindBlock("Work"));
            Assert.Equal("Unlocked", GuiState.Parse(output).FindBlock("Reading")!.Words.Lock); // worded by a real kc9k
            // W60 (12): the statistics' sums and words, a real kc9k's, for the frame asked.
            (code, output) = FakeCli.Run(["stats", "--json", "--days", "7", "--top", "5"], "", dir);
            Assert.Equal(0, code);
            var stats = StatsOutput.Parse(output);
            Assert.Equal(7, stats.Kinds["site"].Days.Count);
            Assert.NotEmpty(stats.Kinds["site"].TotalWords);
            Assert.InRange(stats.Kinds["site"].Top.Count, 1, 5);
            Assert.NotEmpty(stats.FrameWords);
            (code, output) = FakeCli.Run(["stop", "Work"], "", dir);
            Assert.Equal(1, code);
            Assert.Contains("locked", output);
            var log = FakeCli.ReadLog(Path.Combine(dir, "commands.log"));
            Assert.Equal(["stop", "Work"], log[2].Args);
            Assert.Equal("pw\n", log[0].Stdin);
            await Task.CompletedTask;
        }
        finally { Directory.Delete(dir, true); }
    }

    // W35: the tray's quick actions only strengthen.
    [Fact]
    public void TrayMenuOnlyStrengthens()
    {
        var s = GuiState.Parse(File.ReadAllText(Path.Combine(AppContext.BaseDirectory, "fixtures", "gui-state.json")));
        var items = TrayMenu.Build(s, "Killer Chicken 9000\nOn: Work");
        IEnumerable<TrayItem> All(IEnumerable<TrayItem> list) => list.SelectMany(i => i.Sub is null ? [i] : All(i.Sub).Prepend(i));
        var all = All(items).ToList();
        Assert.Equal("On: Work", items[0].Text);
        Assert.False(items[0].Enabled);
        var start = items.First(i => i.Text == "Start a block");
        Assert.Contains(start.Sub!, i => i.Text == "Reading" && i.Run!.SequenceEqual(["start", "Reading"]));
        Assert.DoesNotContain(start.Sub!, i => i.Text == "Work"); // on already
        foreach (var i in all.Where(i => i.Run is not null))
            Assert.Contains(i.Run![0], new[] { "start", "mode" });
        Assert.DoesNotContain(all, i => i.Run is { } r && r.Contains("off"));
        Assert.Equal(["open", "quit"], items.TakeLast(2).Select(i => i.Do));
        Assert.Equal(["open", "quit"], TrayMenu.Build(null, "x").Where(i => !i.Separator).Select(i => i.Do));
    }

    sealed class Answer(Func<IReadOnlyList<string>, string?, string> answer) : ICliProcess
    {
        public List<(IReadOnlyList<string> Args, string? Stdin)> Calls { get; } = [];
        public Task<CliResult> RunAsync(IReadOnlyList<string> args, string? stdin = null, TimeSpan? timeout = null)
        {
            Calls.Add((args, stdin));
            return Task.FromResult(new CliResult(true, answer(args, stdin)));
        }
    }

    // W57: block passwords that opened nothing are forgotten after a read: a
    // block gone, one without a password, one still hidden (wrong password).
    [Fact]
    public async Task BlockPasswordsThatOpenNothingAreForgotten()
    {
        var p = new Answer((_, _) => """
            {"blocks":[{"name":"Right","block_password":true},{"name":"Wrong","block_password":true,"hidden":true},{"name":"Open"}]}
            """);
        var session = new CliSession(p);
        foreach (var name in new[] { "Gone", "Right", "Wrong", "Open" }) session.BlockPasswords[name] = name.ToLowerInvariant();
        var (state, _, _) = await session.ReadStateAsync();
        Assert.NotNull(state);
        Assert.Equal(["gui-state", "--clock", "24", "--first-day", "monday", "--reveal", "Gone", "--reveal", "Right", "--reveal", "Wrong", "--reveal", "Open"], p.Calls[0].Args);
        Assert.Equal("gone\nright\nwrong\nopen\n", p.Calls[0].Stdin);
        Assert.Equal(["Right"], session.BlockPasswords.Keys);
        Clock.Use24 = false;
        Clock.FirstDay = 6;
        try { await session.ReadStateAsync(); }
        finally { Clock.Use24 = true; Clock.FirstDay = 0; }
        Assert.Equal(["gui-state", "--clock", "12", "--first-day", "sunday", "--reveal", "Right"], p.Calls[1].Args);
    }

    // W39: the protection levels, and only basic on by default (principle 3).
    [Fact]
    public void ProtectionLevelsNow()
    {
        Assert.Equal("On now: basic. Nothing stricter is on until you turn it on.", Words.ProtectionNow(false, false, false, false));
        Assert.Equal("On now: basic, strict mode, boot and hardware.", Words.ProtectionNow(true, false, false, true));
        Assert.Contains("Safe Mode", Words.ProtectionLevels(false, false, false, false)[2].Detail);
    }

    // W36: start arguments name pages and the GUI's own dialogs, nothing else.
    [Fact]
    public void StartArgsOnlyPagesAndDialogs()
    {
        Assert.Equal(new StartArgs("stats", null, false), StartArgs.Parse(["--page", "stats"]));
        Assert.Equal(new StartArgs(null, "monk", true), StartArgs.Parse("--hidden --do monk"));
        Assert.False(StartArgs.Parse(["--page", "nowhere", "--do", "stop"]).Any);
        Assert.False(StartArgs.Parse(["--do"]).Any);
        Assert.All(StartArgs.JumpList, j => Assert.True(StartArgs.Parse(j.Args).Any, j.Args));
    }
}

// W58 (R-GUI-1): typed values starting with "-" go after "--", flags before.
public class CliArgsTests
{
    [Fact]
    public void TypedValuesAfterTheDashes()
    {
        Assert.Equal(["block", "add", "Work", "a.example"], CliArgs.Typed(["block", "add", "Work"], "a.example"));
        Assert.Equal(["block", "add", "Work", "--", "-ads", "b.example"], CliArgs.Typed(["block", "add", "Work"], "-ads", "b.example"));
        Assert.Equal(["block", "create", "--preset", "P", "--", "-x"], CliArgs.Typed(["block", "create"], ["-x"], ["--preset", "P"]));
        Assert.Equal(["block", "create", "--yes", "--", "-x"], CliArgs.WithFlag(CliArgs.Typed(["block", "create"], "-x"), "--yes"));
        Assert.Equal(["start", "W", "--yes"], CliArgs.WithFlag(["start", "W"], "--yes"));
        // The opened block's draft still gets the edit.
        Assert.Equal(["block", "add", "Work (draft)", "--", "-ads"], Drafts.ToDraft(CliArgs.Typed(["block", "add", "Work"], "-ads"), "Work", edit: true));
    }
}

// W58: a refusal with brackets shown by the MSI as it was written.
public class MsiTextTests
{
    [Fact]
    public void BracketsAreEscapedOnce()
    {
        Assert.Equal(@"kc9k [\[]block[\]] Work: locked", Kc9k.Installer.MsiText.Escape("kc9k [block] Work: locked"));
        Assert.Equal(@"[\]][\[]", Kc9k.Installer.MsiText.Escape("]["));
    }
}

// Stability (ROADMAP §4.3): running kc9k never stops the GUI for long.
public class ProcessCliTests
{
    [Fact]
    public async Task AMissingKc9kIsARefusalNotACrash()
    {
        var r = await new ProcessCli(Path.Combine(Path.GetTempPath(), "no-such-kc9k-" + Guid.NewGuid() + ".exe")).RunAsync(["gui-state"]);
        Assert.False(r.Ok);
        Assert.Contains("could not be started", r.Output);
    }

    [Fact]
    public async Task AHungKc9kIsStoppedAtItsTimeout()
    {
        var (exe, args) = OperatingSystem.IsWindows()
            ? ("powershell.exe", new[] { "-NoProfile", "-Command", "Start-Sleep 60" })
            : ("/bin/sh", new[] { "-c", "sleep 60" });
        var watch = System.Diagnostics.Stopwatch.StartNew();
        var r = await new ProcessCli(exe).RunAsync(args, timeout: TimeSpan.FromSeconds(2));
        Assert.False(r.Ok);
        Assert.Contains("took too long", r.Output);
        Assert.True(watch.Elapsed < TimeSpan.FromSeconds(30), watch.Elapsed.ToString());
    }

    // A program kc9k leaves running with its output open (a browser it
    // started): the answer still comes once kc9k itself has ended.
    [Fact]
    public async Task OutputHeldOpenByAChildDoesNotHang()
    {
        var (exe, args) = OperatingSystem.IsWindows()
            ? ("cmd.exe", new[] { "/c", "echo done& start /b powershell.exe -NoProfile -Command Start-Sleep 40" })
            : ("/bin/sh", new[] { "-c", "echo done; sleep 40 & exit 0" });
        var watch = System.Diagnostics.Stopwatch.StartNew();
        var r = await new ProcessCli(exe).RunAsync(args, timeout: TimeSpan.FromSeconds(30));
        Assert.True(watch.Elapsed < TimeSpan.FromSeconds(20), watch.Elapsed.ToString());
        Assert.True(r.Ok, r.Output);
        Assert.Contains("done", r.Output);
    }

    // W57: an export saves standard output alone, not the CLI's warnings.
    [Fact]
    public async Task StandardErrorIsShownButNotExported()
    {
        var (exe, args) = OperatingSystem.IsWindows()
            ? ("cmd.exe", new[] { "/c", "echo entry.example& echo warning: old list 1>&2" })
            : ("/bin/sh", new[] { "-c", "echo entry.example; echo 'warning: old list' >&2" });
        var r = await new ProcessCli(exe).RunAsync(args, timeout: TimeSpan.FromSeconds(30));
        Assert.True(r.Ok, r.Output);
        Assert.Equal("entry.example", r.Stdout);
        Assert.Contains("warning: old list", r.Output);
        Assert.Equal("x", new CliResult(true, "x").Stdout);
    }
}
