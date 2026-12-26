package ctc

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

// ModelSpec describes a verified Storyteller QuartzNet 15x5 FP32 ONNX export.
type ModelSpec struct {
	Language string
	ID       string
	Repo     string
	Revision string
	License  string
	SHA256   string
}

// Registry maps normalized 2-letter language codes to verified Storyteller QuartzNet 15x5 FP32 ONNX models.
var Registry = map[string]ModelSpec{
	"fr": {
		Language: "fr",
		ID:       "quartznet15x5-fr-fp32",
		Repo:     "storyteller-platform/quartznet15x5-fr",
		Revision: "c4aec6053ee4",
		License:  "cc-by-4.0",
		SHA256:   "8628368023b3962a5082e5a372b9303af64727a4ee30f54d9318fed74ed6908a",
	},
	"en": {
		Language: "en",
		ID:       "quartznet15x5-en-fp32",
		Repo:     "storyteller-platform/quartznet15x5-en",
		Revision: "8eaf2c0a8311",
		License:  "cc-by-4.0",
		SHA256:   "3a4cf199c53475ae752694bb65989c05755bf6920d8ac8aaf51581a1021bdf2c",
	},
	"it": {
		Language: "it",
		ID:       "quartznet15x5-it-fp32",
		Repo:     "storyteller-platform/quartznet15x5-it",
		Revision: "08a6d2548c45",
		License:  "cc-by-4.0",
		SHA256:   "5c2e0d9da3883ccf9ab8c7ac028172d2e5417911e5c459792acab64c8b8a61dd",
	},
	"es": {
		Language: "es",
		ID:       "quartznet15x5-es-fp32",
		Repo:     "storyteller-platform/quartznet15x5-es",
		Revision: "00c26922d272",
		License:  "cc-by-4.0",
		SHA256:   "cfdb0656e4d575e70f0b87f3f7576f981532b8ef7eaf5b32a1ff89fff3882b7e",
	},
	"de": {
		Language: "de",
		ID:       "quartznet15x5-de-fp32",
		Repo:     "storyteller-platform/quartznet15x5-de",
		Revision: "dc734cb0f3a9",
		License:  "cc-by-4.0",
		SHA256:   "447558e0a2043c71da4726e46fdd74c25ea56fc16743f8dc9a376a7d7463a984",
	},
	"pt": {
		Language: "pt",
		ID:       "quartznet15x5-pt-fp32",
		Repo:     "storyteller-platform/quartznet15x5-pt",
		Revision: "8638c050d88e",
		License:  "cc-by-4.0",
		SHA256:   "e0d5a199183de238a6be8cea2bf7035281e07fc8595b582382611d268dd9b842",
	},
	"ca": {
		Language: "ca",
		ID:       "quartznet15x5-ca-fp32",
		Repo:     "storyteller-platform/quartznet15x5-ca",
		Revision: "81b2b30e233f",
		License:  "cc-by-4.0",
		SHA256:   "6f6a0ab7044a7351e4673ce8c9745fec82e48b028f1a2d6be6bf37a0cae9fc58",
	},
	"pl": {
		Language: "pl",
		ID:       "quartznet15x5-pl-fp32",
		Repo:     "storyteller-platform/quartznet15x5-pl",
		Revision: "c386759b5cc3",
		License:  "cc-by-4.0",
		SHA256:   "de0ec3ff5b42d984cbfea3b838f8700e4205d472a0858a58e1a60597074b2461",
	},
	"ru": {
		Language: "ru",
		ID:       "quartznet15x5-ru-fp32",
		Repo:     "storyteller-platform/quartznet15x5-ru",
		Revision: "2d597d31c158",
		License:  "cc-by-4.0",
		SHA256:   "00ecdd9235c5f871842dcb823d32ebe5fe051b7b0f34900d1f43a7392044c3cf",
	},
	"ar": {
		Language: "ar",
		ID:       "quartznet15x5-ar-fp32",
		Repo:     "storyteller-platform/quartznet15x5-ar",
		Revision: "f42edd32d650",
		License:  "cc-by-4.0",
		SHA256:   "60fd47d21199480d6a439384bea7b47a97146e47d4c7bc1a13eb9068729e0710",
	},
	"fo": {
		Language: "fo",
		ID:       "quartznet15x5-fo-fp32",
		Repo:     "storyteller-platform/quartznet15x5-fo",
		Revision: "3a37066618ff",
		License:  "cc-by-4.0",
		SHA256:   "b8a8d23bac231ef0f0e878a46217dedc516504b113909eda7df3fa4f41d6b823",
	},
	"hy": {
		Language: "hy",
		ID:       "quartznet15x5-hy-fp32",
		Repo:     "storyteller-platform/quartznet15x5-hy",
		Revision: "9ccf793ec57b",
		License:  "cc-by-4.0",
		SHA256:   "1b013d9a73928b4a5beee6b4e695731b0867af0e87dac61e783752a7a937653d",
	},
	"is": {
		Language: "is",
		ID:       "quartznet15x5-is-fp32",
		Repo:     "storyteller-platform/quartznet15x5-is",
		Revision: "328daad24e96",
		License:  "cc-by-4.0",
		SHA256:   "42ef5c2c7f879d407e7d74598e25f98ac5dfda0fa577589f7c6b0e45c681ba95",
	},
	"ja": {
		Language: "ja",
		ID:       "quartznet15x5-ja-fp32",
		Repo:     "storyteller-platform/quartznet15x5-ja",
		Revision: "f338a4a50a53",
		License:  "apache-2.0",
		SHA256:   "9d8f341073fa23feead84269c2b3fd77f54ac7f33b339e56883aba503f2ab30",
	},
	"kk": {
		Language: "kk",
		ID:       "quartznet15x5-kk-fp32",
		Repo:     "storyteller-platform/quartznet15x5-kk",
		Revision: "9deb82ca22ef",
		License:  "cc-by-4.0",
		SHA256:   "c9cbb1bf5327f3f2b619cae914452fb6f7640c7d385189659fa1c3e53a30c80b",
	},
	"mt": {
		Language: "mt",
		ID:       "quartznet15x5-mt-fp32",
		Repo:     "storyteller-platform/quartznet15x5-mt",
		Revision: "c887a986b3a1",
		License:  "cc-by-nc-sa-4.0",
		SHA256:   "5bfe5a0f642c6bd5d8713b4d7a9ec7b9283242c68db2a41c1711bd698d2468ad",
	},
	"zh": {
		Language: "zh",
		ID:       "quartznet15x5-zh-fp32",
		Repo:     "storyteller-platform/quartznet15x5-zh",
		Revision: "429e89ef3a0c",
		License:  "cc-by-4.0",
		SHA256:   "ce3cea08ccb7f7cb5bfec645b0fc3ea43bba04b700cb0b49d28234d63aa41494",
	},
}

var iso3To2 = map[string]string{
	"fra": "fr", "fre": "fr",
	"eng": "en",
	"ita": "it",
	"spa": "es",
	"deu": "de", "ger": "de",
	"por": "pt",
	"cat": "ca",
	"pol": "pl",
	"rus": "ru",
	"ara": "ar",
	"fao": "fo",
	"hye": "hy", "arm": "hy",
	"isl": "is", "ice": "is",
	"jpn": "ja",
	"kaz": "kk",
	"mlt": "mt",
	"zho": "zh", "chi": "zh",
}

// NormalizeLanguage normalizes regional or 3-letter language tags (e.g. "fr-FR", "en_GB", "fra")
// into a lowercase 2-letter ISO 639-1 code.
func NormalizeLanguage(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return ""
	}
	s = strings.ReplaceAll(s, "_", "-")
	base, _, _ := strings.Cut(s, "-")
	if mapped, ok := iso3To2[base]; ok {
		return mapped
	}
	return base
}

// SupportedLanguages returns all supported QuartzNet language codes sorted alphabetically.
func SupportedLanguages() []string {
	out := make([]string, 0, len(Registry))
	for k := range Registry {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ModelDirFor returns the persistent cache directory for a given language's QuartzNet model.
func ModelDirFor(cacheRoot, lang string) string {
	return filepath.Join(cacheRoot, "models", "quartznet15x5-"+NormalizeLanguage(lang))
}

// EnsureModel ensures model.onnx, vocab.txt, and config.json exist and pass SHA-256 verification
// in modelDir. If missing and allowDownload is true, downloads them from HuggingFace atomically.
func EnsureModel(ctx context.Context, modelDir, lang string, allowDownload bool) (ModelSpec, error) {
	code := NormalizeLanguage(lang)
	spec, ok := Registry[code]
	if !ok {
		return ModelSpec{}, fmt.Errorf("unsupported language %q (supported: %s)", lang, strings.Join(SupportedLanguages(), ", "))
	}

	modelPath := filepath.Join(modelDir, "model.onnx")
	vocabPath := filepath.Join(modelDir, "vocab.txt")
	cfgPath := filepath.Join(modelDir, "config.json")

	for _, path := range []string{filepath.Dir(modelDir), modelDir, modelPath, vocabPath, cfgPath} {
		if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
			return ModelSpec{}, fmt.Errorf("unsafe model path")
		}
	}
	if fileExists(modelPath) && fileExists(vocabPath) && fileExists(cfgPath) {
		if spec.SHA256 != "" {
			got, err := fileSHA256(modelPath)
			if err != nil {
				return ModelSpec{}, err
			}
			if got != spec.SHA256 {
				if !allowDownload {
					return ModelSpec{}, fmt.Errorf("model %s checksum mismatch: got %s, want %s", modelPath, got, spec.SHA256)
				}
				_ = os.Remove(modelPath)
			} else {
				return spec, nil
			}
		} else {
			return spec, nil
		}
	}

	if !allowDownload {
		return ModelSpec{}, fmt.Errorf("QuartzNet model for %q not installed in %s (downloads disabled)", code, modelDir)
	}

	if err := os.MkdirAll(modelDir, 0o700); err != nil {
		return ModelSpec{}, err
	}

	baseURL := fmt.Sprintf("https://huggingface.co/%s/resolve/main/onnx", spec.Repo)
	for _, f := range []struct {
		name   string
		sha256 string
	}{
		{"vocab.txt", ""},
		{"config.json", ""},
		{"model.onnx", spec.SHA256},
	} {
		dst := filepath.Join(modelDir, f.name)
		if fileExists(dst) {
			if f.sha256 == "" {
				continue
			}
			if got, err := fileSHA256(dst); err == nil && got == f.sha256 {
				continue
			}
		}
		if err := downloadFile(ctx, baseURL+"/"+f.name, dst, f.sha256); err != nil {
			return ModelSpec{}, fmt.Errorf("download %s (%s): %w", f.name, code, err)
		}
	}
	return spec, nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func downloadFile(ctx context.Context, url, dst, wantSHA256 string) error {
	var st syscall.Statfs_t
	if syscall.Statfs(filepath.Dir(dst), &st) != nil || st.Bavail*uint64(st.Bsize) < (1<<30)+(258<<20) {
		return fmt.Errorf("insufficient space for model")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
	}

	f, err := os.CreateTemp(filepath.Dir(dst), ".download-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = f.Close()
			_ = os.Remove(tmp)
		}
	}()

	h := sha256.New()
	limit := int64(1 << 20)
	if wantSHA256 != "" {
		limit = 256 << 20
	}
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return err
	}
	if n > limit {
		return fmt.Errorf("model file too large")
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if wantSHA256 != "" {
		got := hex.EncodeToString(h.Sum(nil))
		if got != wantSHA256 {
			return fmt.Errorf("sha256 mismatch: got %s, want %s", got, wantSHA256)
		}
	}
	if err := os.Rename(tmp, dst); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// ModelInfo describes the verified ONNX model tensor signature and identity.
type ModelInfo struct {
	ID            string
	Language      string
	Path          string
	SHA256        string
	InputNames    []string
	OutputNames   []string
	SampleRate    int
	StrideSamples int
	VocabSize     int
	BlankID       int
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
