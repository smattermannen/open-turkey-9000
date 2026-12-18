// Phrases (§4.3) and imported files, as the GTK GUI words and reads them.
namespace Kc9k.Core;

/// <summary>What a file to import holds, from `kc9k list read PATH`.</summary>
public sealed class ImportFound
{
    public List<string> Phrases { get; set; } = [];
    public List<string> Entries { get; set; } = [];
    public List<string> Sites { get; set; } = [];
    public List<string> Terms { get; set; } = [];
    public List<string> Skipped { get; set; } = [];

    public static ImportFound Parse(string json) => Kc9kJson.Parse<ImportFound>(json);

    /// <summary>'3 phrases, 2 sites'.</summary>
    public string Describe()
    {
        var parts = new List<string>();
        foreach (var (list, one, many) in new[] { (Phrases, "phrase", "phrases"), (Sites, "site", "sites"),
                     (Terms, "rendered term", "rendered terms"), (Skipped, "line KC9K can't use", "lines KC9K can't use") })
            if (list.Count > 0) parts.Add($"{list.Count} {(list.Count == 1 ? one : many)}");
        return parts.Count > 0 ? string.Join(", ", parts) : "nothing";
    }
}

public static class PhraseText
{
    /// <summary>A phrase as it is typed: "Cars: [Colour: red, blue] [car, bike]
    /// [today]? :3" (db.Phrase.String): names that aren't the defaults (Phrase N,
    /// Term set i at place i) are written.</summary>
    public static string Of(IEnumerable<(IReadOnlyList<string> Terms, bool Necessary)> sets, int length = 0) =>
        Of(sets.Select(s => (s.Terms, s.Necessary, "")), length, "");

    public static string Of(IEnumerable<(IReadOnlyList<string> Terms, bool Necessary, string Name)> sets, int length, string name)
    {
        var parts = new List<string>();
        var necessary = 0;
        var i = 0;
        foreach (var (terms, needed, setName) in sets)
        {
            i++;
            if (needed) necessary++;
            var clean = CleanName(setName);
            var label = clean.Length > 0 && clean != $"Term set {i}" ? clean + ": " : "";
            parts.Add("[" + label + string.Join(", ", terms) + "]" + (needed ? "" : "?"));
        }
        var text = string.Join(" ", parts);
        if (length != 0 && length != Math.Max(necessary, 2)) text = $"{text} :{length}";
        var phrase = CleanName(name);
        return phrase.Length > 0 && !DefaultName.IsMatch(phrase) ? $"{phrase}: {text}" : text;
    }

    /// <summary>The phrase without its names (what makes it the phrase it is).</summary>
    public static string Of(Phrase p) => Of(p.Sets.Select(s => ((IReadOnlyList<string>)s.Terms, s.Necessary)), p.Length);

    /// <summary>The phrase with its names.</summary>
    public static string Named(Phrase p) => Of(p.Sets.Select(s => ((IReadOnlyList<string>)s.Terms, s.Necessary, s.Name)), p.Length, p.Name);

    static readonly System.Text.RegularExpressions.Regex DefaultName = new("^Phrase [0-9]+$");

    /// <summary>A name as the command keeps it: [ ] : , become spaces (db cleanName).</summary>
    public static string CleanName(string? name) =>
        string.Join(" ", (name ?? "").Replace('[', ' ').Replace(']', ' ').Replace(':', ' ').Replace(',', ' ')
            .Split((char[]?)null, StringSplitOptions.RemoveEmptyEntries));

    /// <summary>The first "Phrase N" no phrase has (db DefaultNames).</summary>
    public static string NextName(IEnumerable<Phrase> phrases)
    {
        var names = phrases.Select(p => p.Name).ToHashSet();
        var n = 1;
        while (names.Contains($"Phrase {n}")) n++;
        return $"Phrase {n}";
    }

    /// <summary>What the set's list shows for a phrase: its name.</summary>
    public static string Shown(Phrase p) => p.Name.Length > 0 ? p.Name : p.Text;

    /// <summary>A phrase's text for comparing: letter case and spacing don't count.</summary>
    public static string Key(string? text) =>
        string.Join(" ", (text ?? "").ToLowerInvariant().Replace(",", ", ").Split((char[]?)null, StringSplitOptions.RemoveEmptyEntries));

    /// <summary>Terms for one term set from lines (one term each): # comments,
    /// blanks and duplicates dropped; brackets and commas can't be in a term.</summary>
    public static List<string> WordSetTerms(IEnumerable<string> lines)
    {
        var output = new List<string>();
        foreach (var line in lines)
        {
            var term = string.Join(" ", line.Split('#', 2)[0].Replace("[", " ").Replace("]", " ")
                .Split((char[]?)null, StringSplitOptions.RemoveEmptyEntries));
            foreach (var raw in term.Split(','))
            {
                var part = raw.Trim();
                if (part.Length > 0 && part.Trim('*', '-', ' ').Length > 0 &&
                    !output.Any(t => string.Equals(t, part, StringComparison.OrdinalIgnoreCase)))
                    output.Add(part);
            }
        }
        return output;
    }
}

public static class BlockLine
{
    /// <summary>SPEC §4.2: what differs from a plain block, in a line (the GTK
    /// GUI's block_meta): lifted now, its first window (or Automated), its
    /// breaks, its lock kinds; "" when plain.</summary>
    public static string Meta(Block b)
    {
        var parts = new List<string>();
        if (b.Active && !b.Enabled) parts.Add("Lifted now");
        if (!b.Continuous)
        {
            var w = b.Words.Windows;
            parts.Add(w.Count > 0 ? w[0] + (w.Count > 1 ? $" +{w.Count - 1}" : "") : "Automated");
        }
        if (b.Words.Breaks.Length > 0 && b.Words.Breaks != "No breaks") parts.Add(b.Words.Breaks);
        parts.AddRange(b.Words.Pills.Where(p => p.Kind is "locked" or "warn").Select(p => p.Text));
        return string.Join(" · ", parts);
    }
}
