package santa

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// PublicName is how a member is shown to other people: their first name and
// the initial of their last name ("Carla Gómez" -> "Carla G."). Full last
// names and email addresses are never shown to other members.
func PublicName(full string) string {
	full = strings.TrimSpace(full)
	parts := strings.Fields(full)
	if at := strings.IndexByte(full, '@'); at >= 0 {
		// Accounts without a display name fall back to their email address:
		// use the part before the @, split like a name ("jane.doe" -> "Jane D.").
		local, _, _ := strings.Cut(full[:at], "+") // drop "+tag" sub-addresses
		parts = strings.FieldsFunc(local, func(r rune) bool {
			return unicode.IsSpace(r) || strings.ContainsRune("._-", r)
		})
		if len(parts) > 0 {
			first, size := utf8.DecodeRuneInString(parts[0])
			parts[0] = string(unicode.ToUpper(first)) + parts[0][size:]
		}
	}
	switch len(parts) {
	case 0:
		return "?"
	case 1:
		return parts[0]
	}
	last := parts[len(parts)-1]
	initial, _ := utf8.DecodeRuneInString(last)
	return parts[0] + " " + string(unicode.ToUpper(initial)) + "."
}
