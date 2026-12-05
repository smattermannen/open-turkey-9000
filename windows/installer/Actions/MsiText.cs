// MSI's formatted text (W58): a record's FormatString reads [name] as a
// property, so a refusal's own brackets are escaped as [\[] and [\]], each
// in one pass (escaping "[" first, then "]", garbled the "]" of "[\[]").
// No DTF here: Kc9k.Tests compiles this file too.
using System.Text;

namespace Kc9k.Installer
{
    public static class MsiText
    {
        public static string Escape(string text)
        {
            var b = new StringBuilder(text.Length);
            foreach (var c in text)
            {
                if (c == '[') b.Append(@"[\[]");
                else if (c == ']') b.Append(@"[\]]");
                else b.Append(c);
            }
            return b.ToString();
        }
    }
}
