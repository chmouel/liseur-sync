//go:build cgo

package ctc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	ort "github.com/yalue/onnxruntime_go"
)

const (
	// QuartzNetSampleRate is the required 16 kHz mono input sample rate.
	QuartzNetSampleRate = 16000
	// QuartzNetStrideSamples is the default 20 ms frame stride (320 samples at 16 kHz).
	QuartzNetStrideSamples = 320
	// QuartzNetPreEmphasis is the verified pre-emphasis coefficient (0.97).
	QuartzNetPreEmphasis = 0.97
	// QuartzNetReflectPad is the verified 256-sample reflection pad on each side (total +512).
	QuartzNetReflectPad = 256
)

var (
	ortInitMu   sync.Mutex
	ortInitDone bool
)

// InitORT initializes the ONNX Runtime shared library once per process.
func InitORT(libPath string) error {
	ortInitMu.Lock()
	defer ortInitMu.Unlock()
	if ortInitDone {
		return nil
	}
	if libPath == "" {
		libPath = discoverORTLib()
	}
	if libPath != "" {
		ort.SetSharedLibraryPath(libPath)
	}
	if err := ort.InitializeEnvironment(); err != nil {
		return fmt.Errorf("initialize onnxruntime (lib=%q): %w", libPath, err)
	}
	ortInitDone = true
	return nil
}

func discoverORTLib() string {
	if p := os.Getenv("LISEUR_ORT_LIB"); p != "" {
		return p
	}
	if p := os.Getenv("ONNXRUNTIME_SHARED_LIBRARY_PATH"); p != "" {
		return p
	}
	var candidates []string
	if home, err := os.UserHomeDir(); err == nil {
		cache := os.Getenv("XDG_CACHE_HOME")
		if cache == "" {
			cache = filepath.Join(home, ".cache")
		}
		candidates = append(candidates,
			filepath.Join(cache, "liseur-narrate", "ort", "libonnxruntime.so"),
		)
	}
	candidates = append(candidates,
		"/usr/local/lib/libonnxruntime.so",
		"/usr/lib/libonnxruntime.so",
		"/usr/lib/x86_64-linux-gnu/libonnxruntime.so",
		"/usr/lib/aarch64-linux-gnu/libonnxruntime.so",
	)
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c
		}
	}
	return ""
}

// QuartzNetConfig mirrors Storyteller's onnx/config.json metadata.
type QuartzNetConfig struct {
	Architecture    string `json:"architecture"`
	SampleRate      int    `json:"sampleRate"`
	MelBins         int    `json:"melBins"`
	SamplesPerFrame int    `json:"samplesPerFrame"`
	Blank           int    `json:"blank"`
	Classes         int    `json:"classes"`
}

// Emitter runs QuartzNet 15x5 CTC acoustic emission inference through a reusable ONNX Runtime session.
type Emitter struct {
	mu      sync.Mutex
	session *ort.DynamicAdvancedSession
	vocab   *Vocab
	info    ModelInfo
}

// NewEmitter loads a Storyteller QuartzNet 15x5 ONNX model from modelDir.
// Expected files in modelDir: model.onnx, vocab.txt, and config.json.
func NewEmitter(modelDir, lang, ortLibPath string, threads int) (*Emitter, error) {
	if err := InitORT(ortLibPath); err != nil {
		return nil, err
	}
	modelPath := filepath.Join(modelDir, "model.onnx")
	vocabPath := filepath.Join(modelDir, "vocab.txt")
	cfgPath := filepath.Join(modelDir, "config.json")

	if _, err := os.Stat(modelPath); err != nil {
		return nil, fmt.Errorf("model file missing at %s: %w", modelPath, err)
	}
	vocab, err := LoadVocab(vocabPath)
	if err != nil {
		return nil, err
	}

	cfg := QuartzNetConfig{
		Architecture:    "quartznet15x5",
		SampleRate:      QuartzNetSampleRate,
		SamplesPerFrame: QuartzNetStrideSamples,
		Blank:           vocab.BlankID,
		Classes:         vocab.Size(),
	}
	if rawCfg, err := os.ReadFile(cfgPath); err == nil {
		if err := json.Unmarshal(rawCfg, &cfg); err != nil {
			return nil, fmt.Errorf("parse config.json: %w", err)
		}
		if cfg.SampleRate <= 0 {
			cfg.SampleRate = QuartzNetSampleRate
		}
		if cfg.SamplesPerFrame <= 0 {
			cfg.SamplesPerFrame = QuartzNetStrideSamples
		}
		if cfg.Classes > 0 && cfg.Classes != vocab.Size() {
			return nil, fmt.Errorf("config.json classes %d != vocab.txt size %d", cfg.Classes, vocab.Size())
		}
		vocab.BlankID = cfg.Blank
	}

	inputs, outputs, err := ort.GetInputOutputInfo(modelPath)
	if err != nil {
		return nil, fmt.Errorf("inspect model I/O: %w", err)
	}
	if len(inputs) != 1 || len(outputs) < 1 {
		return nil, fmt.Errorf("unexpected QuartzNet I/O count: %d inputs, %d outputs", len(inputs), len(outputs))
	}
	inputNames := []string{inputs[0].Name}
	outputNames := []string{outputs[0].Name}

	opts, err := ort.NewSessionOptions()
	if err != nil {
		return nil, fmt.Errorf("create session options: %w", err)
	}
	defer func() { _ = opts.Destroy() }()
	if threads < 1 {
		threads = 1
	}
	if err := opts.SetIntraOpNumThreads(threads); err != nil {
		return nil, err
	}
	if err := opts.SetInterOpNumThreads(1); err != nil {
		return nil, err
	}
	if err := opts.SetGraphOptimizationLevel(ort.GraphOptimizationLevelEnableAll); err != nil {
		return nil, err
	}

	sess, err := ort.NewDynamicAdvancedSession(modelPath, inputNames, outputNames, opts)
	if err != nil {
		return nil, fmt.Errorf("create onnx session: %w", err)
	}

	hash, err := fileSHA256(modelPath)
	if err != nil {
		_ = sess.Destroy()
		return nil, err
	}

	normLang := NormalizeLanguage(lang)
	modelID := "quartznet15x5-fp32"
	if spec, ok := Registry[normLang]; ok {
		modelID = spec.ID
	} else if normLang != "" {
		modelID = "quartznet15x5-" + normLang + "-fp32"
	}

	return &Emitter{
		session: sess,
		vocab:   vocab,
		info: ModelInfo{
			ID:            modelID,
			Language:      normLang,
			Path:          modelPath,
			SHA256:        hash,
			InputNames:    inputNames,
			OutputNames:   outputNames,
			SampleRate:    cfg.SampleRate,
			StrideSamples: cfg.SamplesPerFrame,
			VocabSize:     vocab.Size(),
			BlankID:       vocab.BlankID,
		},
	}, nil
}

// Close releases the underlying ONNX Runtime session.
func (e *Emitter) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.session != nil {
		err := e.session.Destroy()
		e.session = nil
		return err
	}
	return nil
}

// Info returns verified metadata about the loaded ONNX model.
func (e *Emitter) Info() ModelInfo {
	return e.info
}

// Vocab returns the loaded CTC vocabulary.
func (e *Emitter) Vocab() *Vocab {
	return e.vocab
}

// PreprocessQuartzNet converts signed 16-bit LE mono PCM bytes into the verified
// QuartzNet input tensor: float32 in [-1, 1], pre-emphasis (0.97), followed by
// 256 samples of reflection padding on each side (total length N + 512).
func PreprocessQuartzNet(pcm []byte) []float32 {
	n := len(pcm) / 2
	if n == 0 {
		return make([]float32, 2*QuartzNetReflectPad+QuartzNetStrideSamples)
	}
	// Scale s16le PCM to [-1, 1] and apply pre-emphasis y[t] = x[t] - 0.97*x[t-1].
	emph := make([]float32, n)
	prev := float32(int16(uint16(pcm[0])|uint16(pcm[1])<<8)) / 32768.0
	emph[0] = prev
	for i := 1; i < n; i++ {
		cur := float32(int16(uint16(pcm[i*2])|uint16(pcm[i*2+1])<<8)) / 32768.0
		emph[i] = cur - QuartzNetPreEmphasis*prev
		prev = cur
	}
	return ReflectPad1D(emph, QuartzNetReflectPad)
}

// ReflectPad1D pads x with pad samples on both sides using reflection padding
// (PyTorch/NumPy reflect mode), safely handling short inputs where len(x) <= pad.
func ReflectPad1D(x []float32, pad int) []float32 {
	n := len(x)
	out := make([]float32, n+2*pad)
	if n == 0 {
		return out
	}
	copy(out[pad:pad+n], x)
	if n == 1 {
		for i := 0; i < pad; i++ {
			out[i] = x[0]
			out[pad+n+i] = x[0]
		}
		return out
	}
	reflectIdx := func(i int) int {
		for i < 0 || i >= n {
			if i < 0 {
				i = -i
			}
			if i >= n {
				i = 2*(n-1) - i
			}
		}
		return i
	}
	for i := 0; i < pad; i++ {
		out[pad-1-i] = x[reflectIdx(i+1)]
		out[pad+n+i] = x[reflectIdx(n-2-i)]
	}
	return out
}

// EmitPCM16 runs QuartzNet CTC inference on a mono 16kHz s16le PCM slice spanning [startMS, endMS).
func (e *Emitter) EmitPCM16(pcm []byte, startMS, endMS int64) (*Emissions, error) {
	padded := PreprocessQuartzNet(pcm)
	return e.EmitSignal(padded, startMS, endMS)
}

// EmitSignal runs QuartzNet CTC inference on a pre-emphasized, reflect-padded signal [1, 1, len(padded)].
// QuartzNet's ONNX graph outputs logprobs [1, T, classes] directly; no extra log-softmax is applied.
func (e *Emitter) EmitSignal(padded []float32, startMS, endMS int64) (*Emissions, error) {
	if len(padded) <= 2*QuartzNetReflectPad {
		return nil, fmt.Errorf("input signal too short: %d samples", len(padded))
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.session == nil {
		return nil, errors.New("emitter session is closed")
	}

	inputTensor, err := ort.NewTensor(ort.NewShape(1, 1, int64(len(padded))), padded)
	if err != nil {
		return nil, fmt.Errorf("create signal tensor: %w", err)
	}
	defer func() { _ = inputTensor.Destroy() }()

	outputs := []ort.Value{nil}
	if err := e.session.Run([]ort.Value{inputTensor}, outputs); err != nil {
		return nil, fmt.Errorf("run quartznet inference: %w", err)
	}
	if outputs[0] == nil {
		return nil, errors.New("onnx inference returned nil output")
	}
	defer func() { _ = outputs[0].Destroy() }()

	outTensor, ok := outputs[0].(*ort.Tensor[float32])
	if !ok {
		return nil, fmt.Errorf("unexpected output tensor type %T", outputs[0])
	}
	shape := outTensor.GetShape()
	if len(shape) != 3 || shape[0] != 1 {
		return nil, fmt.Errorf("unexpected output tensor shape %v", shape)
	}
	frames := int(shape[1])
	vocabSize := int(shape[2])
	if vocabSize != e.vocab.Size() {
		return nil, fmt.Errorf("output vocab %d != loaded vocab %d", vocabSize, e.vocab.Size())
	}

	raw := outTensor.GetData()
	data := make([]float32, len(raw))
	copy(data, raw)

	return &Emissions{
		StartMS:       startMS,
		EndMS:         endMS,
		SampleRate:    e.info.SampleRate,
		StrideSamples: e.info.StrideSamples,
		Frames:        frames,
		Vocab:         vocabSize,
		Data:          data,
	}, nil
}

// ModelManager keeps at most one QuartzNet ONNX session loaded at a time,
// reusing it across consecutive jobs of the same language and downloading
// missing language packs on demand into the persistent cache.
type ModelManager struct {
	CacheDir      string
	ModelDir      string // optional explicit single-model override directory
	ORTLibPath    string
	Threads       int
	AllowDownload bool

	mu      sync.Mutex
	curLang string
	cur     *Emitter
}

// Acquire returns a ready-to-use *Emitter for lang, reusing the currently loaded
// session if it matches lang, or closing the previous session and loading lang.
func (m *ModelManager) Acquire(ctx context.Context, lang string) (*Emitter, error) {
	code := NormalizeLanguage(lang)
	if code == "" {
		return nil, errors.New("no language specified and EPUB metadata has no language")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.cur != nil && m.curLang == code {
		return m.cur, nil
	}

	dir := m.ModelDir
	if dir == "" {
		dir = ModelDirFor(m.CacheDir, code)
		if _, err := EnsureModel(ctx, dir, code, m.AllowDownload); err != nil {
			return nil, err
		}
	}

	// Close previous model before allocating the new session so peak RAM stays bounded.
	if m.cur != nil {
		_ = m.cur.Close()
		m.cur = nil
		m.curLang = ""
	}

	em, err := NewEmitter(dir, code, m.ORTLibPath, m.Threads)
	if err != nil {
		return nil, err
	}
	m.cur = em
	m.curLang = code
	return em, nil
}

// Close releases the currently loaded ONNX session, if any.
func (m *ModelManager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cur != nil {
		err := m.cur.Close()
		m.cur = nil
		m.curLang = ""
		return err
	}
	return nil
}
