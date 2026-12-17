package audiomap

import (
	"bytes"
	"encoding/xml"
	"strings"
	"unicode"
	"unicode/utf8"
)

type docWord struct {
	norm      string
	startRune int
	endRune   int
}

// MatchLocatorTextInXHTML locates a Readium locator text context (before +
// highlight + after) inside an EPUB XHTML document's visible text.
func MatchLocatorTextInXHTML(doc []byte, before, highlight, after string) (fraction float64, confidence float64, ok bool) {
	full := strings.TrimSpace(before + highlight + after)
	qWords := tokenizeWords(full)
	if len(qWords) < 4 {
		return 0, 0, false
	}
	words, runes := extractXHTMLWords(doc)
	totalRunes := len(runes)
	if len(words) < len(qWords) || totalRunes <= 0 {
		return 0, 0, false
	}

	qLen := len(qWords)
	qSet := make(map[string]int, qLen)
	qBigrams := make(map[string]int, qLen)
	for i, w := range qWords {
		qSet[w]++
		if i+1 < qLen {
			qBigrams[w+" "+qWords[i+1]]++
		}
	}

	winSize := qLen + qLen/3
	if winSize > len(words) {
		winSize = len(words)
	}

	bestScore := 0.0
	bestStart := 0
	bestLastHit := 0

	for start := 0; start <= len(words)-qLen; start++ {
		end := start + winSize
		if end > len(words) {
			end = len(words)
		}
		hits := 0
		seen := make(map[string]int, qLen)
		bigramHits := 0
		seenBigrams := make(map[string]int, qLen)
		firstHit := -1
		lastHit := start
		for i := start; i < end; i++ {
			w := words[i].norm
			if maxCnt, exists := qSet[w]; exists && seen[w] < maxCnt {
				seen[w]++
				hits++
				if firstHit < 0 {
					firstHit = i
				}
				lastHit = i
			}
			if i+1 < end {
				bg := w + " " + words[i+1].norm
				if maxBg, exists := qBigrams[bg]; exists && seenBigrams[bg] < maxBg {
					seenBigrams[bg]++
					bigramHits++
				}
			}
		}
		wordRecall := float64(hits) / float64(qLen)
		bigramRecall := 0.0
		if qLen > 1 {
			bigramRecall = float64(bigramHits) / float64(qLen-1)
		}
		score := 0.65*wordRecall + 0.35*bigramRecall
		if score > bestScore {
			bestScore = score
			if firstHit >= 0 {
				bestStart = firstHit
			} else {
				bestStart = start
			}
			bestLastHit = lastHit
		}
	}

	if bestScore < 0.65 {
		return 0, bestScore, false
	}
	targetIdx := bestLastHit
	if prefixWords := len(tokenizeWords(before + highlight)); prefixWords > 0 {
		if idx := bestStart + prefixWords - 1; idx >= bestStart && idx <= bestLastHit {
			targetIdx = idx
		}
	}
	return clamp01(float64(words[targetIdx].endRune) / float64(totalRunes)), bestScore, true
}

func extractXHTMLWords(doc []byte) ([]docWord, []rune) {
	dec := xml.NewDecoder(bytes.NewReader(doc))
	dec.Strict = false
	dec.Entity = xml.HTMLEntity
	var (
		words     []docWord
		runes     []rune
		skipDepth int
	)
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if skipDepth > 0 {
				skipDepth++
				continue
			}
			switch strings.ToLower(t.Name.Local) {
			case "head", "style", "script":
				skipDepth = 1
			}
		case xml.EndElement:
			if skipDepth > 0 {
				skipDepth--
			}
		case xml.CharData:
			if skipDepth == 0 {
				s := string(t)
				var normBuf strings.Builder
				wordStart := 0
				for _, r := range s {
					runes = append(runes, r)
					total := len(runes)
					if unicode.IsLetter(r) || unicode.IsDigit(r) {
						if normBuf.Len() == 0 {
							wordStart = total - 1
						}
						normBuf.WriteRune(foldRune(unicode.ToLower(r)))
					} else if normBuf.Len() > 0 {
						words = append(words, docWord{
							norm:      normBuf.String(),
							startRune: wordStart,
							endRune:   total - 1,
						})
						normBuf.Reset()
					}
				}
				if normBuf.Len() > 0 {
					words = append(words, docWord{
						norm:      normBuf.String(),
						startRune: wordStart,
						endRune:   len(runes),
					})
				}
			}
		}
	}
	return words, runes
}

func tokenizeWords(s string) []string {
	var out []string
	var cur strings.Builder
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			cur.WriteRune(foldRune(unicode.ToLower(r)))
		} else if cur.Len() > 0 {
			if utf8.RuneCountInString(cur.String()) > 0 {
				out = append(out, cur.String())
			}
			cur.Reset()
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func foldRune(r rune) rune {
	switch r {
	case 'à', 'á', 'â', 'ã', 'ä', 'å':
		return 'a'
	case 'ç':
		return 'c'
	case 'è', 'é', 'ê', 'ë':
		return 'e'
	case 'ì', 'í', 'î', 'ï':
		return 'i'
	case 'ñ':
		return 'n'
	case 'ò', 'ó', 'ô', 'õ', 'ö', 'ø':
		return 'o'
	case 'ù', 'ú', 'û', 'ü':
		return 'u'
	case 'ý', 'ÿ':
		return 'y'
	}
	return r
}
