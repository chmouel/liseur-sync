package epub

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// NormalizeForModel converts canonical EPUB text into the MMS CTC model's
// Romanized character alphabet ([a-z] and ').
//
// It handles:
//   - French/European ligatures (œ -> oe, æ -> ae, ß -> ss, ﬁ -> fi, ﬂ -> fl)
//   - NFKD accent folding (é -> e, ç -> c, ï -> i, à -> a, etc.)
//   - Typographic apostrophes (’ ‘ ʼ -> ')
//   - Case folding to ASCII lowercase
//   - Dropping punctuation, spaces, and symbols not spoken as letters
func NormalizeForModel(s string) string {
	if s == "" {
		return ""
	}
	// First expand ligatures and normalize apostrophes before NFKD.
	var pre strings.Builder
	pre.Grow(len(s))
	for _, r := range strings.ToLower(s) {
		switch r {
		case 'œ':
			pre.WriteString("oe")
		case 'æ':
			pre.WriteString("ae")
		case 'ß':
			pre.WriteString("ss")
		case '’', '‘', 'ʼ', 'ʹ':
			pre.WriteByte('\'')
		case 'ﬁ':
			pre.WriteString("fi")
		case 'ﬂ':
			pre.WriteString("fl")
		case 'ﬀ':
			pre.WriteString("ff")
		case 'ﬃ':
			pre.WriteString("ffi")
		case 'ﬄ':
			pre.WriteString("ffl")
		default:
			pre.WriteRune(r)
		}
	}

	folded := norm.NFKD.String(pre.String())
	var out strings.Builder
	out.Grow(len(folded))
	for _, r := range folded {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		if (r >= 'a' && r <= 'z') || r == '\'' {
			out.WriteRune(r)
		}
	}
	// Trim leading/trailing bare apostrophes that came from single quotes.
	return strings.Trim(out.String(), "'")
}
