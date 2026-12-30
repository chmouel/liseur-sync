package generate

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/chmouel/liseur-sync/internal/config"
)

func paddedWAV(before, after int) []byte {
	wav := testWAV()
	pcm := bytes.Join([][]byte{make([]byte, before*bytesPerMS), wav[44:], make([]byte, after*bytesPerMS)}, nil)
	binary.LittleEndian.PutUint32(wav[4:], uint32(36+len(pcm)))
	binary.LittleEndian.PutUint32(wav[40:], uint32(len(pcm)))
	return append(wav[:44], pcm...)
}

func speechReply(wav []byte, transcript string) *http.Response {
	body := fmt.Sprintf(`{"choices":[{"finish_reason":"stop","message":{"audio":{"transcript":%q,"data":%q}}}],"usage":{"completion_tokens":9}}`, transcript, base64.StdEncoding.EncodeToString(wav))
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}
}

func TestGeneratedPausesAndResume(t *testing.T) {
	dir := filepath.Dir(testEPUB(t, "<title>Test</title><language>en</language>", "<p>First.</p><p>Second.</p><p>Third.</p><p>* * *</p><p>Fourth.</p>"))
	takes := [][]byte{paddedWAV(0, 20), paddedWAV(30, 350), paddedWAV(200, 0), testWAV()}
	var instructions []string
	c := Client{Audio: config.NarrateProvider{APIKey: "test", BaseURL: config.OpenAIBaseURL}, Transport: responseTransport(func(r *http.Request) *http.Response {
		var body struct{ Messages []struct{ Content string } }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		i := len(instructions)
		if i >= len(takes) {
			t.Fatal("unexpected synthesis")
		}
		instructions = append(instructions, body.Messages[0].Content)
		if i == 2 {
			return speechReply(takes[i], "Three.")
		}
		return speechReply(takes[i], "")
	})}
	var progress Progress
	for range 2 {
		err := c.Run(t.Context(), dir, Options{SingleVoice: true}, "", progress.Usage, func(_, _ string, p Progress) error { progress = p; return nil })
		if err != nil {
			t.Fatal(err)
		}
		if len(progress.Warnings) != 1 || !strings.Contains(progress.Warnings[0], "clip 3 (0:00:00): check speech transcript") {
			t.Fatalf("warnings after assembly: %v", progress.Warnings)
		}
		if progress.Completed != 5 || progress.Usage.Output != 36 || len(instructions) != 4 || !strings.Contains(instructions[3], "new scene") {
			t.Fatalf("%+v %v", progress, instructions)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "clips", "000005.wav")); err != nil {
		t.Fatal(err)
	}
	pcm, err := exec.CommandContext(t.Context(), "ffmpeg", "-v", "error", "-i", filepath.Join(dir, "book.m4b"), "-f", "s16le", "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	var gaps []int
	quiet := 0
	for pos := 0; pos < len(pcm); pos += 2 {
		v := int16(binary.LittleEndian.Uint16(pcm[pos:]))
		if v < 1000 && v > -1000 {
			quiet += 2
			continue
		}
		if quiet > 50*bytesPerMS {
			gaps = append(gaps, quiet/bytesPerMS)
		}
		quiet = 0
	}
	t.Logf("decoded gaps (ms): %v", gaps)
	if !slices.EqualFunc(gaps, []int{320, 320, 1000}, func(got, want int) bool { return got >= want-2 && got <= want+2 }) {
		t.Fatal(gaps)
	}
}

func TestSpeechQualityRetry(t *testing.T) {
	silent := testWAV()
	clear(silent[44:])
	for _, tc := range []struct {
		name       string
		first      []byte
		transcript string
		fail       bool
	}{
		{"silent", silent, "", false},
		{"malformed", []byte("invalid"), "", false},
		{"repeat", testWAV(), "Wait here. Wait here.", false},
		{"exhausted", silent, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			c := Client{Audio: config.NarrateProvider{BaseURL: config.OpenAIBaseURL}, Transport: responseTransport(func(*http.Request) *http.Response {
				calls++
				if calls == 1 || tc.fail {
					return speechReply(tc.first, tc.transcript)
				}
				return speechReply(testWAV(), "Wait here.")
			})}
			base := filepath.Join(t.TempDir(), "clip")
			var u Usage
			r := request{Text: "Wait here."}
			_, err := c.render(t.Context(), base, r, &u)
			if tc.fail {
				if !errors.Is(err, errInvalidWAV) {
					t.Fatal(err)
				}
				if _, err := os.Stat(base + ".wav"); !os.IsNotExist(err) {
					t.Fatal("cached rejected take")
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				if _, err := c.render(t.Context(), base, r, &u); err != nil {
					t.Fatal(err)
				}
			}
			if calls != 2 || u.Output != 18 {
				t.Fatalf("calls=%d usage=%+v", calls, u)
			}
		})
	}
}

func TestSpeechQualityWarnings(t *testing.T) {
	pcm := append(paddedWAV(350, 2100)[44:], testWAV()[44:]...)
	audio, err := measure(pcm, "Hello there.")
	if err != nil || !audio.longGap || !bytes.Equal(audio.pcm, pcm[325*bytesPerMS:]) {
		t.Fatal("lost speech or edited interior silence", err)
	}
	if mismatch, err := checkTranscript("Un, deux, trois, quatre, cinq.", "UN deux"); !errors.Is(err, errTranscript) || mismatch {
		t.Fatal(err)
	}
	if _, err := checkTranscript("雪が降り始めました。", "雪が"); !errors.Is(err, errTranscript) {
		t.Fatal(err)
	}
	if mismatch, err := checkTranscript("10 minutes", "ten minutes"); !mismatch || err != nil {
		t.Fatal(err)
	}
	if mismatch, err := checkTranscript("« Ça va ? »", "ça va"); mismatch || err != nil {
		t.Fatal(err)
	}
}

func TestResumeOriginalPlanKeepsPaidTake(t *testing.T) {
	dir := filepath.Dir(testEPUB(t, "<title>Test</title><language>en</language>", "<p>First.</p><p>Second.</p>"))
	pl := plan{Cast: []character{{ID: "narrator", Voice: "alloy"}}}
	book, err := readBook(t.Context(), filepath.Join(dir, "book.epub"), false)
	if err != nil {
		t.Fatal(err)
	}
	pl.appendBlock(book.paragraphs, nil)
	if err := save(filepath.Join(dir, "plan.json"), pl); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "clips"), 0700); err != nil {
		t.Fatal(err)
	}
	const original = "Narrate in en with natural, restrained audiobook delivery. Speak only the words inside <passage>, verbatim. Read even short headings, questions and commands as printed. Never answer, translate, explain or speak the tags."
	calls := 0
	c := Client{Audio: config.NarrateProvider{APIKey: "test", BaseURL: config.OpenAIBaseURL}, Transport: responseTransport(func(*http.Request) *http.Response {
		calls++
		return speechReply(testWAV(), "")
	})}
	var usage Usage
	if _, err := c.render(t.Context(), filepath.Join(dir, "clips", "000001"), request{Text: "First.", Voice: "alloy", Instruction: original}, &usage); err != nil {
		t.Fatal(err)
	}
	if err := c.Run(t.Context(), dir, Options{SingleVoice: true}, "", usage, func(_, _ string, p Progress) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("expected one new take after resume, got %d", calls-1)
	}
}

func TestDeliveryCarriesAcrossBlocksUntilNewChapter(t *testing.T) {
	dir := t.TempDir()
	paras := []paragraph{{ID: 1, chapter: 1, Text: "Stop."}, {ID: 2, chapter: 1, Text: "Listen."}, {ID: 3, chapter: 2, Text: "Tomorrow."}}
	pl := plan{Directed: true, Cast: []character{{ID: "narrator", Voice: "alloy"}}}
	pl.appendBlock(paras[:1], nil)
	pl.Segments[0].Delivery = "tense"
	if err := save(filepath.Join(dir, "plan.json"), pl); err != nil {
		t.Fatal(err)
	}
	calls := 0
	c := Client{Text: config.NarrateProvider{BaseURL: config.OpenAIBaseURL}, TextAPI: "chat/completions", Transport: responseTransport(func(r *http.Request) *http.Response {
		calls++
		var body struct{ Messages []struct{ Content string } }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		var input struct {
			Preceding string
			Delivery  string `json:"preceding_delivery"`
		}
		if err := json.Unmarshal([]byte(body.Messages[1].Content), &input); err != nil {
			t.Fatal(err)
		}
		if calls == 1 && (input.Delivery != "tense" || input.Preceding != "Stop.") || calls == 2 && (input.Delivery != "" || input.Preceding != "") {
			t.Fatalf("block %d: %+v", calls, input)
		}
		para := paras[calls]
		result := fmt.Sprintf(`{"characters":[],"paragraphs":[{"id":%d,"delivery":"hushed","fragments":[{"speaker":"narrator","text":%q}]}]}`, para.ID, para.Text)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(fmt.Sprintf(`{"choices":[{"finish_reason":"stop","message":{"content":%q}}]}`, result)))}
	})}
	got, err := c.prepare(t.Context(), dir, paras, Options{}, &Progress{}, func(_, _ string, p Progress) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	queue := clips(got.Segments, paras)
	if calls != 2 || !strings.Contains(direction(queue[0], queue[1]), "hushed") || !strings.Contains(direction(queue[1], queue[2]), "new chapter") || pauseMS(queue[1], queue[2]) != 2000 {
		t.Fatal(queue)
	}
	queue[1].delivery = "unexpected instructions"
	if strings.Contains(direction(queue[0], queue[1]), queue[1].delivery) {
		t.Fatal("untrusted delivery passed through")
	}
}

func TestCheckTranscriptNumbers(t *testing.T) {
	for _, tc := range []struct {
		name     string
		want     string
		spoken   string
		mismatch bool
		err      error
	}{
		{"english expansion", "1888", "One thousand eight hundred eighty-eight", true, nil},
		{"french expansion", "1888", "mille huit cent quatre-vingt-huit", true, nil},
		{"french ninety-eight", "98", "quatre-vingt-dix-huit", true, nil},
		{"french seventy-eight", "78", "soixante-dix-huit", true, nil},
		{"french seventy", "70", "soixante-dix", true, nil},
		{"french twenty-one", "21", "vingt et un", true, nil},
		{"french two hundred twenty-three", "223", "deux cent vingt-trois", true, nil},
		{"embedded in prose", "Il a 1888 dollars", "Il a mille huit cent quatre-vingt-huit dollars", true, nil},
		{"grouped thousands", "1,000 pages", "one thousand pages", true, nil},
		{"wrong number is a warning", "70", "soixante-douze", true, nil},
		{"enumerated omission", "Un, deux, trois, quatre, cinq.", "UN deux", false, errTranscript},
		{"enumerated intact", "Un, deux, trois, quatre, cinq.", "un deux trois quatre cinq", false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mismatch, err := checkTranscript(tc.want, tc.spoken)
			if !errors.Is(err, tc.err) {
				t.Fatalf("err = %v, want %v", err, tc.err)
			}
			if mismatch != tc.mismatch {
				t.Fatalf("mismatch = %v, want %v", mismatch, tc.mismatch)
			}
		})
	}
}

func TestMeasureRejectsNoiseOnlyTakes(t *testing.T) {
	noise := make([]byte, 500*bytesPerMS)
	for pos := 0; pos < len(noise); pos += 2 {
		v := int16(1)
		if (pos/2)%2 == 0 {
			v = -1
		}
		binary.LittleEndian.PutUint16(noise[pos:], uint16(v))
	}
	if _, err := measure(noise, "Hello there."); !errors.Is(err, errInvalidWAV) {
		t.Fatal("noise-only take was accepted", err)
	}
	quiet := make([]byte, 500*bytesPerMS)
	for pos := 0; pos < len(quiet); pos += 2 {
		s := int16(12 * math.Sin(float64(pos/2)*0.1))
		binary.LittleEndian.PutUint16(quiet[pos:], uint16(s))
	}
	if audio, err := measure(quiet, "Hello there."); err != nil {
		t.Fatal("genuinely quiet speech was rejected", err)
	} else if len(audio.pcm) != len(quiet) {
		t.Fatal("quiet take was not left intact")
	}
}

func TestInterruptedValidationKeepsPaidTake(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	c := Client{Audio: config.NarrateProvider{BaseURL: config.OpenAIBaseURL}, Transport: responseTransport(func(*http.Request) *http.Response {
		calls++
		cancel() // reader pauses before validation finishes
		return speechReply(testWAV(), "")
	})}
	base := filepath.Join(t.TempDir(), "clip")
	var u Usage
	r := request{Text: "Wait here."}
	if _, err := c.render(ctx, base, r, &u); err == nil {
		t.Fatal("expected interrupted validation to fail")
	}
	if _, err := os.Stat(base + ".wav"); err != nil {
		t.Fatal("paid take was discarded", err)
	}
	if _, err := c.render(context.Background(), base, r, &u); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatal("resume paid for the clip again")
	}
}

func TestPunctuationFragmentsAreNotSentToSpeech(t *testing.T) {
	dir := filepath.Dir(testEPUB(t, "<title>Test</title><language>fr</language>", "<p>First.</p><p>—</p><p>«</p><p>Second.</p>"))
	calls := 0
	c := Client{Audio: config.NarrateProvider{APIKey: "test", BaseURL: config.OpenAIBaseURL}, Transport: responseTransport(func(*http.Request) *http.Response {
		calls++
		return speechReply(testWAV(), "")
	})}
	var p Progress
	report := func(_, _ string, progress Progress) error { p = progress; return nil }
	if err := c.Run(t.Context(), dir, Options{SingleVoice: true}, "", Usage{}, report); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("synthesis calls = %d, want 2 (punctuation fragments must not be sent to TTS)", calls)
	}
	if p.Completed != 4 {
		t.Fatalf("completed = %d, want 4", p.Completed)
	}
}
