package ctc

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Vocab maps between CTC token symbols and integer IDs for a QuartzNet model.
type Vocab struct {
	TokenToID map[string]int
	IDToToken []string
	BlankID   int
	SpaceID   int
}

// LoadVocab loads a Storyteller QuartzNet vocab.txt file ("<symbol> <id>" per line).
func LoadVocab(path string) (*Vocab, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read vocab: %w", err)
	}
	return ParseVocabTxt(raw)
}

// ParseVocabTxt parses a QuartzNet vocab.txt payload ("<symbol> <id>" per line).
func ParseVocabTxt(raw []byte) (*Vocab, error) {
	m := make(map[string]int)
	maxID := -1
	sc := bufio.NewScanner(strings.NewReader(string(raw)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		idx := strings.LastIndexByte(line, ' ')
		if idx <= 0 {
			return nil, fmt.Errorf("malformed vocab line %q", line)
		}
		tok := line[:idx]
		id, err := strconv.Atoi(strings.TrimSpace(line[idx+1:]))
		if err != nil || id < 0 {
			return nil, fmt.Errorf("invalid vocab id in %q", line)
		}
		m[tok] = id
		if id > maxID {
			maxID = id
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(m) == 0 {
		return nil, fmt.Errorf("empty vocabulary")
	}

	idToToken := make([]string, maxID+1)
	for tok, id := range m {
		idToToken[id] = tok
	}

	blankID := maxID
	if id, ok := m["<blk>"]; ok {
		blankID = id
	} else if id, ok := m["<blank>"]; ok {
		blankID = id
	}

	spaceID := -1
	if id, ok := m["▁"]; ok {
		spaceID = id
	} else if id, ok := m[" "]; ok {
		spaceID = id
	}

	return &Vocab{
		TokenToID: m,
		IDToToken: idToToken,
		BlankID:   blankID,
		SpaceID:   spaceID,
	}, nil
}

// Size returns the number of classes in the vocabulary.
func (v *Vocab) Size() int {
	return len(v.IDToToken)
}

// CharID returns the token ID for a single lowercase character, or (-1, false) if absent.
func (v *Vocab) CharID(r rune) (int, bool) {
	id, ok := v.TokenToID[string(r)]
	return id, ok
}

// IsSpecial reports whether id is a blank or multi-character special token (not a letter/space).
func (v *Vocab) IsSpecial(id int) bool {
	if id < 0 || id >= len(v.IDToToken) {
		return true
	}
	if id == v.BlankID {
		return true
	}
	tok := v.IDToToken[id]
	return len([]rune(tok)) != 1
}

// IsSpace reports whether id is the word-separator space token (▁).
func (v *Vocab) IsSpace(id int) bool {
	return v.SpaceID >= 0 && id == v.SpaceID
}

// NormalizeWord normalizes a canonical printed word into characters supported by this vocabulary.
// Native accented letters present in the vocabulary (e.g. é, ç, à, ñ) are preserved verbatim;
// accents not in the vocabulary are NFKD-folded to their base letter if supported.
func (v *Vocab) NormalizeWord(s string) string {
	if s == "" {
		return ""
	}
	// Apply NFC + lowercase first, expanding common ligatures and normalizing apostrophes.
	var pre strings.Builder
	pre.Grow(len(s))
	for _, r := range strings.ToLower(norm.NFC.String(s)) {
		switch r {
		case 'œ':
			if _, ok := v.CharID('œ'); ok {
				pre.WriteRune('œ')
			} else {
				pre.WriteString("oe")
			}
		case 'æ':
			if _, ok := v.CharID('æ'); ok {
				pre.WriteRune('æ')
			} else {
				pre.WriteString("ae")
			}
		case 'ß':
			if _, ok := v.CharID('ß'); ok {
				pre.WriteRune('ß')
			} else {
				pre.WriteString("ss")
			}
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

	var out strings.Builder
	out.Grow(pre.Len())
	for _, r := range pre.String() {
		if r == '▁' || unicode.IsSpace(r) {
			continue
		}
		if _, ok := v.CharID(r); ok {
			out.WriteRune(r)
			continue
		}
		// Some vocabularies represent Latin letters only in uppercase.
		if upper := unicode.ToUpper(r); upper != r {
			if _, ok := v.CharID(upper); ok {
				out.WriteRune(upper)
				continue
			}
		}
		// Fallback: NFKD-decompose and keep supported base letters.
		for _, dr := range norm.NFKD.String(string(r)) {
			if unicode.Is(unicode.Mn, dr) {
				continue
			}
			if _, ok := v.CharID(dr); ok {
				out.WriteRune(dr)
			}
		}
	}
	return strings.Trim(out.String(), "'")
}

// DefaultEnglishVocab returns the exact 29-token vocabulary of storyteller-platform/quartznet15x5-en.
func DefaultEnglishVocab() *Vocab {
	raw := []byte("▁ 0\na 1\nb 2\nc 3\nd 4\ne 5\nf 6\ng 7\nh 8\ni 9\nj 10\nk 11\nl 12\nm 13\nn 14\no 15\np 16\nq 17\nr 18\ns 19\nt 20\nu 21\nv 22\nw 23\nx 24\ny 25\nz 26\n' 27\n<blk> 28\n")
	v, err := ParseVocabTxt(raw)
	if err != nil {
		panic(err)
	}
	return v
}

// DefaultFrenchVocab returns the exact 43-token vocabulary of storyteller-platform/quartznet15x5-fr.
func DefaultFrenchVocab() *Vocab {
	raw := []byte("▁ 0\na 1\nb 2\nc 3\nd 4\ne 5\nf 6\ng 7\nh 8\ni 9\nj 10\nk 11\nl 12\nm 13\nn 14\no 15\np 16\nq 17\nr 18\ns 19\nt 20\nu 21\nv 22\nw 23\nx 24\ny 25\nz 26\n' 27\nç 28\né 29\nâ 30\nê 31\nî 32\nô 33\nû 34\nà 35\nè 36\nù 37\në 38\nï 39\nü 40\nÿ 41\n<blk> 42\n")
	v, err := ParseVocabTxt(raw)
	if err != nil {
		panic(err)
	}
	return v
}
