// Typed fields read by the CLI (R-GUI-1, ROADMAP W60 (12)): what a person
// types in a length, number, time or entry field goes to `kc9k gui-parse`
// (internal/cli/guiparse.go), which says what's wrong or gives the value,
// its words and its argument; GTK asks the same. Answers are kept per text,
// so a field reads them back at once; one not known yet is asked for (several
// together) and Answered tells the fields to look again.
using System.Text.Json;
using System.Text.Json.Serialization;

namespace Kc9k.Core;

/// <summary>One field for `kc9k gui-parse`: kind length, number, time, end
/// (a window's end: 24:00 or 12:00 AM is midnight) or entries.</summary>
public sealed record ParseRequest(string Kind, string Text, long Min = 0, long Max = 0, string? Zero = null,
    long Bare = 0, string? WhyMax = null, bool Phrases = false)
{
    internal string Key => JsonSerializer.Serialize(this, Parser.Json);
}

/// <summary>The CLI's answer: Problem, or Value with Arg (as the commands take
/// it), Words and, for entries, Entries.</summary>
public sealed record ParseAnswer
{
    public string? Problem { get; init; }
    public long Value { get; init; }
    public string? Arg { get; init; }
    public string? Words { get; init; }
    public List<string>? Entries { get; init; }
}

public static class Parser
{
    internal static readonly JsonSerializerOptions Json = new()
    {
        PropertyNamingPolicy = JsonNamingPolicy.SnakeCaseLower,
        DefaultIgnoreCondition = JsonIgnoreCondition.WhenWritingDefault,
    };

    /// <summary>How the CLI is run: the GUI's kc9k (Controller sets it).</summary>
    public static ICliProcess? Process { get; set; }

    /// <summary>Raised (on the asking thread) once answers come in.</summary>
    public static event Action? Answered;

    public const string CouldNotRead = "Killer Chicken 9000 couldn't read this field (kc9k gui-parse didn't answer).";

    static readonly object gate = new();
    static readonly Dictionary<string, ParseAnswer> known = [];
    static readonly Dictionary<string, ParseRequest> waiting = [];
    static readonly HashSet<string> asked = [];
    static readonly List<Action> onAnswer = [];
    static bool flushing;
    static Task flush = Task.CompletedTask;

    static string Clock24 => Clock.Use24 ? "24" : "12";
    static string KeyOf(ParseRequest r) => Clock24 + r.Key;

    /// <summary>The answer when known; otherwise null, and it is asked for.</summary>
    public static ParseAnswer? Known(ParseRequest request)
    {
        var key = KeyOf(request);
        lock (gate)
        {
            if (known.TryGetValue(key, out var answer)) return answer;
            if (!asked.Contains(key) && waiting.TryAdd(key, request) && !flushing)
            {
                flushing = true;
                flush = FlushSoon();
            }
        }
        return null;
    }

    /// <summary>Runs once, on the asking thread, when the next answers come
    /// in (before Answered): a field still waiting looks again then.</summary>
    public static void WhenAnswered(Action again)
    {
        lock (gate) onAnswer.Add(again);
    }

    /// <summary>Whether answers are still being asked for.</summary>
    public static bool Busy { get { lock (gate) return flushing || asked.Count > 0; } }

    /// <summary>Waits until every field asked about has its answer.</summary>
    public static async Task SettleAsync()
    {
        while (true)
        {
            Task current;
            lock (gate) current = flush;
            await current;
            if (!Busy) return;
        }
    }

    /// <summary>The answers for these fields, asking the CLI for those not known.</summary>
    public static async Task<List<ParseAnswer>> AskAsync(IReadOnlyList<ParseRequest> requests)
    {
        List<ParseRequest> missing;
        lock (gate) missing = requests.Where(r => !known.ContainsKey(KeyOf(r))).DistinctBy(KeyOf).ToList();
        if (missing.Count > 0) await Fetch(missing);
        lock (gate)
            return [.. requests.Select(r => known.TryGetValue(KeyOf(r), out var a) ? a
                : new ParseAnswer { Problem = CouldNotRead })];
    }

    public static async Task<ParseAnswer> AskAsync(ParseRequest request) => (await AskAsync([request]))[0];

    static async Task FlushSoon()
    {
        await Task.Delay(30); // the fields changed together go in one call
        List<ParseRequest> batch;
        lock (gate)
        {
            batch = [.. waiting.Values];
            waiting.Clear();
            foreach (var r in batch) asked.Add(KeyOf(r));
            flushing = false;
        }
        await Fetch(batch);
        List<Action> again;
        lock (gate)
        {
            foreach (var r in batch) asked.Remove(KeyOf(r));
            again = [.. onAnswer];
            onAnswer.Clear();
        }
        foreach (var a in again) a();
        Answered?.Invoke();
    }

    static async Task Fetch(List<ParseRequest> batch)
    {
        if (batch.Count == 0) return;
        var clock = Clock24;
        List<ParseAnswer>? answers = null;
        if (Process is { } p)
        {
            var result = await p.RunAsync(["gui-parse", "--clock", clock], JsonSerializer.Serialize(batch, Json) + "\n");
            if (result.Ok)
                try { answers = JsonSerializer.Deserialize<List<ParseAnswer>>(result.Stdout[Math.Max(result.Stdout.IndexOf('['), 0)..], Json); }
                catch (JsonException) { }
        }
        // The CLI couldn't answer: each field says so (asked again when its
        // text changes).
        if (answers is null || answers.Count != batch.Count)
            answers = [.. batch.Select(_ => new ParseAnswer { Problem = CouldNotRead })];
        lock (gate)
        {
            if (known.Count > 2000) known.Clear();
            for (var i = 0; i < batch.Count; i++) known[clock + batch[i].Key] = answers[i];
        }
    }
}
