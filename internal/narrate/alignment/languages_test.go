package alignment

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/chmouel/liseur-sync/internal/narrate/ctc"
	"github.com/chmouel/liseur-sync/internal/narrate/epub"
)

// Use only the model symbols needed by the sample so these checks run offline.
func sampleVocab(t *testing.T, symbols string) *ctc.Vocab {
	t.Helper()
	var raw strings.Builder
	seen := map[rune]bool{}
	for _, r := range symbols {
		if !seen[r] {
			fmt.Fprintf(&raw, "%c %d\n", r, len(seen))
			seen[r] = true
		}
	}
	fmt.Fprintf(&raw, "<blk> %d\n", len(seen))
	v, err := ctc.ParseVocabTxt([]byte(raw.String()))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestShortAndSlowPassages(t *testing.T) {
	for _, tc := range []struct {
		name, opening, sentence string
		count, pace             int
	}{
		{"short", "天亮以后我们一起沿着河边慢慢走回家。", "我们走到%c村。", 180, 3},
		{"slow", "", "今天我们去%c村看望朋友再回%c村里休息。", 60, 20},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var text strings.Builder
			text.WriteString(tc.opening)
			for i := range tc.count {
				text.WriteString(strings.ReplaceAll(tc.sentence, "%c", string(rune('一'+i))))
			}
			v := sampleVocab(t, strings.ReplaceAll(text.String(), "。", ""))
			b, err := epub.BuildBook("sample", "zh", []epub.Chapter{{Href: "ch.xhtml", Text: text.String()}})
			if err != nil {
				t.Fatal(err)
			}
			if err := b.NormalizeWith(v.NormalizeWord); err != nil {
				t.Fatal(err)
			}
			em := makeSyntheticEmissions(v, b.NormText, 5, tc.pace, 5, 0)
			res, err := AlignBook(b, []*ctc.Emissions{em}, v, em.EndMS)
			if err != nil || len(res.Passages) != len(b.Passages) {
				t.Fatalf("aligned %d of %d passages: %v", len(res.Passages), len(b.Passages), err)
			}
			if got, want := res.Passages[len(res.Passages)-1].EndMS, em.EndMS-100; got != want {
				t.Fatalf("last passage ends at %d ms, want %d", got, want)
			}
		})
	}
}

func TestSilenceInsideChineseSentence(t *testing.T) {
	const first, last = "天亮以后我们", "沿着河边走回家"
	v := sampleVocab(t, first+last)
	b, err := epub.BuildBook("sample", "zh", []epub.Chapter{{Href: "ch.xhtml", Text: first + last + "。"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.NormalizeWith(v.NormalizeWord); err != nil {
		t.Fatal(err)
	}
	a := makeSyntheticEmissions(v, first, 5, 8, 600, 0)
	c := makeSyntheticEmissions(v, last, 0, 8, 5, a.EndMS)
	res, err := AlignBook(b, []*ctc.Emissions{a, c}, v, c.EndMS)
	if err == nil || len(res.Passages) != 0 || res.Evidence[0].Reason != "internal_gap" {
		t.Fatalf("expected rejection for 12 seconds of silence: %+v, %v", res.Evidence, err)
	}
}

func TestRegisteredLanguagePassages(t *testing.T) {
	samples := map[string]struct{ text, norm string }{
		"ar": {"هل تشرق الشمس فوق الجبال؟", "هلتشرقالشمسفوقالجبال"},
		"ca": {"El matí és molt tranquil.", "elmatíésmolttranquil"},
		"de": {"Die Straße führt über Hügel.", "diestraßeführtüberhügel"},
		"en": {"The sky turned blue.", "theskyturnedblue"},
		"es": {"El niño cruzó el río.", "elniñocruzóelrío"},
		"fo": {"Sólin skín á fjørðin.", "sólinskínáfjørðin"},
		"fr": {"L’été éclairait la forêt.", "l'étééclairaitlaforêt"},
		"hy": {"Արևը ծագեց լեռների վրա։", "արևըծագեցլեռներիվրա"},
		"is": {"Sólin skein á fjöllin.", "sólinskeináfjöllin"},
		"it": {"La città è già sveglia.", "lacittàègiàsveglia"},
		"ja": {"夜空の星が静かに輝いていました。", "夜空の星が静かに輝いていました。"},
		"kk": {"Күн таудың үстінен шықты.", "күнтаудыңүстіненшықты"},
		"mt": {"Ix-xemx telgħet fuq l-għolja.", "ix-xemxtelgħetfuql-għolja"},
		"pl": {"Łódź płynie wzdłuż brzegu.", "łódźpłyniewzdłużbrzegu"},
		"pt": {"O coração da cidade.", "ocoracaodacidade"},
		"ru": {"За окном шёл снег.", "заокномшёлснег"},
		"zh": {"abc天亮以后我们一起沿着河边慢慢走回家。", "ABC天亮以后我们一起沿着河边慢慢走回家"},
	}
	if len(samples) != len(ctc.Registry) {
		t.Fatal("language samples and registry differ")
	}
	for _, lang := range ctc.SupportedLanguages() {
		t.Run(lang, func(t *testing.T) {
			s, ok := samples[lang]
			if !ok {
				t.Fatal("missing vocabulary sample")
			}
			symbols := "▁" + s.norm
			if lang == "ja" {
				symbols = s.norm
			}
			v := sampleVocab(t, symbols)
			text := "🌙 " + s.text
			b, err := epub.BuildBook("sample", lang, []epub.Chapter{{Href: "ch.xhtml", Text: text}})
			if err != nil {
				t.Fatal(err)
			}
			if err := b.NormalizeWith(v.NormalizeWord); err != nil {
				t.Fatal(err)
			}
			if b.NormText != s.norm {
				t.Fatalf("got %q, want %q", b.NormText, s.norm)
			}
			pace := 3
			if lang == "ja" || lang == "zh" {
				pace = 20
			}
			em := makeSyntheticEmissions(v, s.norm, 3, pace, 3, 0)
			res, err := AlignBook(b, []*ctc.Emissions{em}, v, em.EndMS)
			if err != nil {
				t.Fatal(err)
			}
			p := res.Passages[0]
			if p.Text != text || p.EndOffset != len(utf16.Encode([]rune(text))) || p.Words[0][0] != 3 || p.EndMS != em.EndMS-60 {
				t.Fatalf("unexpected passage or word boundaries: %+v, audio ends at %d", p, em.EndMS-60)
			}
		})
	}
}

func TestPassageTimingAcrossEditionDifferences(t *testing.T) {
	const latin = "▁abcdefghijklmnopqrstuvwxyz'"
	for _, fixture := range []struct {
		lang                       string
		vocab                      *ctc.Vocab
		first, middle, last, extra string
	}{
		{"en", ctc.DefaultEnglishVocab(),
			"The morning sun rose quietly over the northern ridge while birds crossed the valley.",
			"The gardener carefully watered the roses beside the old wooden fence.",
			"She walked along the stone wall listening to the wind moving through tall pines.",
			"A submarine drifted silently beneath the frozen ocean."},
		{"fr", ctc.DefaultFrenchVocab(),
			"Le soleil éclairait déjà les collines au nord de la vallée.",
			"Le jardinier arrosait les roses près de la vieille clôture.",
			"Elle marchait le long du mur en écoutant le vent dans les pins.",
			"Un sous-marin glissait sous la surface de l’océan gelé."},
		{"es", sampleVocab(t, latin+"áéíóúñü"),
			"El sol de la mañana iluminaba las colinas del norte.",
			"El jardinero regaba las rosas junto a la vieja cerca.",
			"Caminaba junto al muro de piedra escuchando el viento entre los pinos.",
			"Un submarino navegaba bajo el océano helado."},
		{"it", sampleVocab(t, latin+"àéèíìîóòúù"),
			"Il sole del mattino illuminava le colline a nord della città.",
			"Il giardiniere annaffiava le rose vicino alla vecchia recinzione.",
			"Camminava lungo il muro di pietra ascoltando il vento fra i pini.",
			"Un sommergibile scivolava sotto la superficie del mare ghiacciato."},
	} {
		lang, vocab := fixture.lang, fixture.vocab
		first, middle, last, extra := fixture.first, fixture.middle, fixture.last, fixture.extra
		for _, tc := range []struct {
			name, printed, spoken string
		}{
			{"control", middle, middle},
			{"replacement", middle, extra},
			{"omission", middle, ""},
			{"insertion", "", extra},
		} {
			t.Run(lang+"/"+tc.name, func(t *testing.T) {
				book, err := epub.BuildBook("editions", lang, []epub.Chapter{{
					Href: "ch.xhtml", Text: first + "\n" + tc.printed + "\n" + last,
				}})
				if err != nil {
					t.Fatal(err)
				}
				if err := book.NormalizeWith(vocab.NormalizeWord); err != nil {
					t.Fatal(err)
				}
				spoken := vocab.NormalizeWord(first + tc.spoken + last)
				em := makeSyntheticEmissions(vocab, spoken, 5, 3, 5, 0)
				res, err := AlignBook(book, []*ctc.Emissions{em}, vocab, em.EndMS)
				if err != nil {
					t.Fatal(err)
				}
				decoded := ctc.GreedyDecodeChars(em, vocab)
				wantEnd := decoded[len([]rune(vocab.NormalizeWord(first)))-1].EndMS
				wantStart := decoded[len([]rune(vocab.NormalizeWord(first+tc.spoken)))].StartMS
				if tc.name == "control" {
					if len(res.Passages) != 3 || res.Passages[1].Text != middle || res.Summary.MatchedText != 1 || res.Summary.MatchedSpeech != 1 {
						t.Fatalf("lost clean passage: %+v", res.Summary)
					}
				} else if len(res.Passages) != 2 {
					t.Errorf("published %d passages, want only the two shared ones", len(res.Passages))
				}
				a, c := res.Passages[0], res.Passages[len(res.Passages)-1]
				if a.Text != first || c.Text != last || a.EndMS != wantEnd || c.StartMS != wantStart {
					t.Errorf("shared passage boundaries = %d, %d ms, want %d, %d ms", a.EndMS, c.StartMS, wantEnd, wantStart)
				}
				if tc.printed == middle && tc.spoken != middle && res.Evidence[1].Reason == "" {
					t.Error("missing rejection reason for the middle passage")
				}
				if tc.spoken == extra {
					if res.Summary.MatchedSpeech == 1 || len(res.Gaps) != 1 || res.Gaps[0].StartMS != wantEnd || res.Gaps[0].EndMS != wantStart {
						t.Errorf("expected unmapped speech between the two passages, got %+v", res.Gaps)
					}
				}
			})
		}
	}
}

func TestPassageBoundaryAcrossLongInsertion(t *testing.T) {
	v := ctc.DefaultEnglishVocab()
	const first = "The road turned sharply and the travellers stopped beside an ancient stone."
	const last = "In the valley far below them they could see a narrow river winding between the fields."
	b, err := epub.BuildBook("insertion", "en", []epub.Chapter{{Href: "ch.xhtml", Text: first + " " + last}})
	if err != nil {
		t.Fatal(err)
	}
	// A misheard ending and the announcement's final word make "tonein"
	// appear to match across the two printed sentences.
	a := makeSyntheticEmissions(v, v.NormalizeWord(strings.Replace(first, "stone", "stane", 1)), 3, 3, 20, 0)
	extra := makeSyntheticEmissions(v, strings.Repeat("thisrecordingwasmadeforthelibrary", 6)+"tone", 0, 5, 20, a.EndMS)
	c := makeSyntheticEmissions(v, v.NormalizeWord(last), 0, 3, 3, extra.EndMS)
	res, err := AlignBook(b, []*ctc.Emissions{a, extra, c}, v, c.EndMS)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Passages) != 2 || res.Passages[0].EndMS > a.EndMS || res.Passages[1].StartMS != c.StartMS {
		t.Fatalf("lost passage boundary across insertion: %+v", res.Evidence)
	}
}

func TestOmissionAfterNoisyPassage(t *testing.T) {
	const first = "Bonjour tout le monde, nous marchions ensemble sur le petit chemin qui mène vers la rivière."
	const neighbour = "Un vent léger traversait la vallée calme autour du vieux village de pierre."
	const omitted = "Le prochain train devait arriver à la gare peu après minuit."
	const last = "Les habitants ouvraient leurs volets en bois peint sur la place centrale."
	v := ctc.DefaultFrenchVocab()
	// Break every six-character anchor in the neighbour while retaining
	// enough acoustic evidence to identify it between the two clean clips.
	noisy := []rune(v.NormalizeWord(neighbour))
	for i := 4; i < len(noisy); i += 5 {
		noisy[i] = 'x'
	}
	a := makeSyntheticEmissions(v, v.NormalizeWord(first), 5, 2, 25, 0)
	b := makeSyntheticEmissions(v, string(noisy), 0, 2, 25, a.EndMS)
	c := makeSyntheticEmissions(v, v.NormalizeWord(last), 0, 2, 5, b.EndMS)
	for _, middle := range []string{"", omitted} {
		book, err := epub.BuildBook("probe", "fr", []epub.Chapter{{
			Href: "ch.xhtml", Text: strings.Join([]string{first, neighbour, middle, last}, "\n"),
		}})
		if err != nil {
			t.Fatal(err)
		}
		if err := book.NormalizeWith(v.NormalizeWord); err != nil {
			t.Fatal(err)
		}
		res, err := AlignBook(book, []*ctc.Emissions{a, b, c}, v, c.EndMS)
		if err != nil || len(res.Passages) != 3 {
			t.Fatalf("middle %q: %v, evidence %+v", middle, err, res.Evidence)
		}
		for i, want := range []struct {
			text       string
			start, end int64
		}{
			{first, 100, a.EndMS - 500},
			{neighbour, b.StartMS, b.EndMS - 500},
			{last, c.StartMS, c.EndMS - 100},
		} {
			p := res.Passages[i]
			if p.Text != want.text || p.StartMS != want.start || p.EndMS != want.end {
				t.Errorf("got %s %d–%d, want %+v", p.Text, p.StartMS, p.EndMS, want)
			}
		}
		if middle != "" && (res.Evidence[2].Reason == "" || res.Summary.MatchedText == 1 || res.Passages[2].StartOffset != book.Passages[3].StartOffset) {
			t.Fatalf("lost original text coordinates or trusted omitted passage: %+v", res.Evidence)
		}
	}
}

func TestAnnouncementRepeatsWordEnding(t *testing.T) {
	const first = "Les fenêtres donnaient sur les arbres du jardin."
	const middle = "Un vent léger traversait la vallée calme autour du vieux village de pierre."
	const last = "Les habitants ouvraient leurs volets en bois peint sur la place centrale."
	v := ctc.DefaultFrenchVocab()
	book, err := epub.BuildBook("probe", "fr", []epub.Chapter{{Href: "ch.xhtml", Text: first + "\n" + middle + "\n" + last}})
	if err != nil {
		t.Fatal(err)
	}
	if err := book.NormalizeWith(v.NormalizeWord); err != nil {
		t.Fatal(err)
	}
	a := makeSyntheticEmissions(v, v.NormalizeWord(first), 5, 3, 10, 0)
	noisy := []rune(v.NormalizeWord(strings.TrimSuffix(middle, "pierre.")))
	for i := 4; i < len(noisy); i += 5 {
		noisy[i] = 'x'
	}
	b := makeSyntheticEmissions(v, string(noisy), 0, 3, 2, a.EndMS)
	// Greedy decoding collapses the double r. The announcement also
	// starts with "re", after 700 ms of silence.
	end := makeSyntheticEmissions(v, "piere", 0, 2, 35, b.EndMS)
	extra := makeSyntheticEmissions(v, "recordingmadeforthelibrary", 0, 3, 25, end.EndMS)
	c := makeSyntheticEmissions(v, v.NormalizeWord(last), 0, 3, 5, extra.EndMS)
	res, err := AlignBook(book, []*ctc.Emissions{a, b, end, extra, c}, v, c.EndMS)
	if err != nil || len(res.Passages) != 3 || res.Passages[1].EndMS != end.EndMS-700 || len(res.Gaps) != 1 || res.Gaps[0].EndMS != c.StartMS {
		t.Fatalf("announcement changed a passage boundary: %+v %+v %v", res.Evidence, res.Gaps, err)
	}
}
