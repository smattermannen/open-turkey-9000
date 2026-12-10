// The fake kc9k (W4 tests). Replays fixtures captured from the real CLI
// (fixtures/make-fixtures.sh) and records every command:
//   KC9K_FAKE_DIR   fixtures: gui-state.json, stats.json, responses.json
//                   (default: the fixtures folder next to this program)
//   KC9K_FAKE_LOG   where each command is appended as one JSON line
//                   {"args": [...], "stdin": "..."} (default: commands.log
//                   in KC9K_FAKE_DIR)
// responses.json lists canned answers: [{"args": ["start", "Work"], "ok":
// false, "output": "..."}], matched by leading arguments, first match wins.
//   KC9K_FAKE_REAL  a real kc9k.exe: each command not answered from
//                   responses.json is logged, then run by it (with the
//                   caller's KC9K_DB: a scratch database, nothing applied)
//                   and its answer passed on (W32: the same test against
//                   the fake and the real CLI)
//   KC9K_PARSE_EXE  a real kc9k.exe that reads the GUI's typed fields
//                   (gui-parse, W60 (12)) and words gui-state.json and
//                   stats.json (gui-words); those calls aren't logged
// An answer with "delay_ms" waits that long first (a slow kc9k); one with
// only "delay_ms" (no "output") then goes on as if it weren't there.
using System.Text;
using System.Text.Json;
using System.Text.Json.Nodes;

namespace FakeKc9k;

public static class FakeCli
{
    public static int Main(string[] args)
    {
        var dir = Environment.GetEnvironmentVariable("KC9K_FAKE_DIR");
        if (string.IsNullOrEmpty(dir)) dir = Path.Combine(AppContext.BaseDirectory, "fixtures");
        var stdin = Console.IsInputRedirected ? Console.In.ReadToEnd() : "";
        var (code, output) = Run(args, stdin, dir, Environment.GetEnvironmentVariable("KC9K_FAKE_LOG"));
        var stream = Console.OpenStandardOutput();
        var bytes = new UTF8Encoding(false).GetBytes(output.Length > 0 ? output + "\n" : "");
        stream.Write(bytes);
        stream.Flush();
        return code;
    }

    public static (int Code, string Output) Run(string[] args, string stdin, string dir, string? log = null)
    {
        // Typed fields are read by the real CLI, as they are in use: the
        // fake answers commands, not parsing (W60 (12)).
        if (args.Length > 0 && args[0] == "gui-parse")
            return Environment.GetEnvironmentVariable("KC9K_PARSE_EXE") is { Length: > 0 } parser
                ? RunReal(parser, args, stdin, db: Path.Combine(dir, "parse.db"))
                : (1, "Error: the fake kc9k reads typed fields with a real kc9k: set KC9K_PARSE_EXE");
        log ??= Path.Combine(dir, "commands.log");
        var line = new JsonObject
        {
            ["args"] = new JsonArray([.. args.Select(a => (JsonNode)JsonValue.Create(a)!)]),
            ["stdin"] = stdin,
        };
        // Two fakes at once (commands run side by side): one waits its turn.
        for (var attempt = 0; attempt < 50; attempt++)
        {
            try
            {
                File.AppendAllText(log, line.ToJsonString() + "\n");
                break;
            }
            catch (IOException) { Thread.Sleep(20); }
        }

        // The GUI's own flags before the command: --access-lines N, --settings-line.
        var rest = args.ToList();
        while (rest.Count > 0 && rest[0].StartsWith("--", StringComparison.Ordinal))
        {
            if (rest[0] == "--access-lines" && rest.Count > 1) rest.RemoveRange(0, 2);
            else rest.RemoveAt(0);
        }
        var canned = Path.Combine(dir, "responses.json");
        if (File.Exists(canned))
        {
            foreach (var r in JsonNode.Parse(File.ReadAllText(canned))!.AsArray())
            {
                var want = r!["args"]!.AsArray().Select(a => a!.GetValue<string>()).ToList();
                if (want.Count > rest.Count || !want.SequenceEqual(rest.Take(want.Count))) continue;
                if (r["delay_ms"]?.GetValue<int>() is int delay) Thread.Sleep(delay);
                if (r["output"] is null && r["ok"] is null) continue;
                return (r["ok"]?.GetValue<bool>() == false ? 1 : 0, r["output"]?.GetValue<string>() ?? "");
            }
        }
        if (Environment.GetEnvironmentVariable("KC9K_FAKE_REAL") is { Length: > 0 } real) return RunReal(real, args, stdin);
        if (rest.Count > 0 && rest[0] == "gui-state")
        {
            var state = File.ReadAllText(Path.Combine(dir, "gui-state.json"));
            // W60 (12): the state's words are the CLI's, on the GUI's clock:
            // a real kc9k words it (a test's changed state too).
            if (Environment.GetEnvironmentVariable("KC9K_PARSE_EXE") is not { Length: > 0 } parser) return (0, state);
            var words = new List<string> { "gui-words" };
            foreach (var flag in new[] { "--clock", "--first-day" })
                if (rest.IndexOf(flag) is var i && i >= 0 && i + 1 < rest.Count) words.AddRange([flag, rest[i + 1]]);
            return RunReal(parser, [.. words], state, db: Path.Combine(dir, "parse.db"), log: false);
        }
        if (rest.Count > 0 && rest[0] == "stats" && rest.Contains("--json"))
        {
            var stats = StatsUpToToday(File.ReadAllText(Path.Combine(dir, "stats.json")));
            // W60 (12): its sums and words are the CLI's, for the moved days.
            if (Environment.GetEnvironmentVariable("KC9K_PARSE_EXE") is not { Length: > 0 } parser) return (0, stats);
            string? Arg(string flag) => rest.IndexOf(flag) is var i && i >= 0 && i + 1 < rest.Count ? rest[i + 1] : null;
            return RunReal(parser, ["gui-words", "--stats", "--top", Arg("--top") ?? "15"], InFrame(stats, Arg("--days"), Arg("--from"), Arg("--to")),
                db: Path.Combine(dir, "parse.db"), log: false);
        }
        if (rest.Count > 0 && rest[0] is "--version" or "version") return (0, "kc9k fake (windows/amd64)");
        // Other reads the GUI makes, each from its fixture.
        foreach (var (want, file) in new[] { (new[] { "circadian", "show", "--json" }, "circadian.json"),
                     (["guided-setup", "--json"], "guided-setup.json"), (["firmware-lock", "--json"], "firmware-lock.json") })
            if (rest.SequenceEqual(want) && File.Exists(Path.Combine(dir, file))) return (0, File.ReadAllText(Path.Combine(dir, file)));
        return (0, "Done (fake kc9k): kc9k " + string.Join(' ', rest));
    }

    /// <summary>The recorded fortnight moved so its last day is today: the
    /// fixture's dates are fixed, the GUI's "last 7 days" are not.</summary>
    static string StatsUpToToday(string json)
    {
        var root = JsonNode.Parse(json)!.AsObject();
        if (root["until"]?.GetValue<string>() is not { } until || !DateOnly.TryParse(until, System.Globalization.CultureInfo.InvariantCulture, out var last)) return json;
        var shift = DateOnly.FromDateTime(DateTime.Today).DayNumber - last.DayNumber;
        string Move(string day) => DateOnly.TryParse(day, System.Globalization.CultureInfo.InvariantCulture, out var d)
            ? d.AddDays(shift).ToString("yyyy-MM-dd", System.Globalization.CultureInfo.InvariantCulture) : day;
        foreach (var key in new[] { "since", "until" })
            if (root[key]?.GetValue<string>() is { } v) root[key] = Move(v);
        foreach (var row in root["rows"]?.AsArray() ?? [])
            if (row?["day"]?.GetValue<string>() is { } v) row["day"] = Move(v);
        return root.ToJsonString(new System.Text.Json.JsonSerializerOptions { WriteIndented = true });
    }

    /// <summary>The time frame the GUI asked for (--days N, or --from and
    /// --to), as `kc9k stats` would set it: its days are the ones worded.</summary>
    static string InFrame(string json, string? days, string? from, string? to)
    {
        var root = JsonNode.Parse(json)!.AsObject();
        var today = DateOnly.FromDateTime(DateTime.Today);
        string Day(DateOnly d) => d.ToString("yyyy-MM-dd", System.Globalization.CultureInfo.InvariantCulture);
        if (from is not null)
        {
            root["since"] = from;
            root["until"] = to ?? Day(today);
        }
        else if (int.TryParse(days ?? "7", out var n))
        {
            root["since"] = Day(today.AddDays(-(n - 1)));
            root["until"] = Day(today);
        }
        return root.ToJsonString();
    }

    static (int Code, string Output) RunReal(string exe, string[] args, string stdin, string? db = null, bool log = true)
    {
        var info = new System.Diagnostics.ProcessStartInfo(exe)
        {
            UseShellExecute = false, RedirectStandardInput = true, RedirectStandardOutput = true, RedirectStandardError = true,
            StandardOutputEncoding = Encoding.UTF8, StandardErrorEncoding = Encoding.UTF8,
        };
        foreach (var a in args) info.ArgumentList.Add(a);
        info.Environment.Remove("KC9K_FAKE_REAL");
        if (db is not null) info.Environment["KC9K_DB"] = db; // runs here, not in the service
        using var p = System.Diagnostics.Process.Start(info)!;
        var stdout = p.StandardOutput.ReadToEndAsync();
        var stderr = p.StandardError.ReadToEndAsync();
        p.StandardInput.Write(stdin);
        p.StandardInput.Close();
        p.WaitForExit();
        var answer = (p.ExitCode, (stdout.Result + stderr.Result).TrimEnd());
        // What the real CLI said, for a failing test's log.
        var dir = Environment.GetEnvironmentVariable("KC9K_FAKE_DIR");
        if (log && !string.IsNullOrEmpty(dir))
            try { File.AppendAllText(Path.Combine(dir, "real.log"), $"kc9k {string.Join(' ', args)} -> {answer.ExitCode}: {(answer.Item2.Length > 300 ? answer.Item2[..300] + "…" : answer.Item2)}\n"); }
            catch (IOException) { }
        return answer;
    }

    /// <summary>The commands recorded in a log, oldest first.</summary>
    public static List<(List<string> Args, string Stdin)> ReadLog(string log)
    {
        var output = new List<(List<string>, string)>();
        if (!File.Exists(log)) return output;
        foreach (var l in File.ReadAllLines(log))
        {
            if (l.Trim().Length == 0) continue;
            var node = JsonNode.Parse(l)!;
            output.Add((node["args"]!.AsArray().Select(a => a!.GetValue<string>()).ToList(), node["stdin"]?.GetValue<string>() ?? ""));
        }
        return output;
    }
}
