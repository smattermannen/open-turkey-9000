// The one changed span between two lists (principle 9; owner 2026-12-16:
// editing a block was slow). Mirrors the GTK EditableList._replace.
namespace Kc9k.Core;

public static class ListDiff
{
    /// <summary>Where shown and wanted differ: the rows from Start, Gone of them taken out of
    /// shown and Added (wanted[Start..Start+Added]) put in. Equal lists give Gone = Added = 0.</summary>
    public static (int Start, int Gone, int Added) Span(IReadOnlyList<string> shown, IReadOnlyList<string> wanted)
    {
        int n = Math.Min(shown.Count, wanted.Count), start = 0, end = 0;
        while (start < n && shown[start] == wanted[start]) start++;
        while (end < n - start && shown[shown.Count - 1 - end] == wanted[wanted.Count - 1 - end]) end++;
        return (start, shown.Count - start - end, wanted.Count - start - end);
    }
}
