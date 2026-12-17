package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "liseur-sync.toml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestShippedExampleParsesIntoTheSettingsItNames is the regression test
// for a config file that looked correct and did nothing: every top-level
// key in the example sat below a [table] header, so TOML bound it to that
// table. Setting insecure_http = true in the shipped example left the
// server refusing plain HTTP with no indication why.
func TestShippedExampleParsesIntoTheSettingsItNames(t *testing.T) {
	body, err := os.ReadFile("../../liseur-sync.example.toml")
	if err != nil {
		t.Fatal(err)
	}
	// Flip every top-level default so a key bound to the wrong table
	// cannot pass by coincidentally matching the default.
	text := string(body)
	for from, to := range map[string]string{
		"insecure_http = false":                                "insecure_http = true",
		"pairing_code_ttl_min = 15":                            "pairing_code_ttl_min = 42",
		"web_session_ttl_days = 180":                           "web_session_ttl_days = 30",
		`# trusted_proxies = ["10.0.0.0/8", "192.168.0.0/16"]`: `trusted_proxies = ["10.0.0.0/8"]`,
		`# cors_allowed_origins = ["https://app.example.com"]`: `cors_allowed_origins = ["https://app.example.com"]`,
		`# reader_origin = "https://read.example.com"`:         `reader_origin = "https://read.example.com"`,
	} {
		if !strings.Contains(text, from) {
			t.Fatalf("example config no longer contains %q", from)
		}
		text = strings.Replace(text, from, to, 1)
	}
	cfg, err := Load(writeConfig(t, text))
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.InsecureHTTP {
		t.Fatal("insecure_http did not reach the top-level setting")
	}
	if cfg.PairingCodeTTLMin != 42 {
		t.Fatalf("pairing_code_ttl_min: got %d", cfg.PairingCodeTTLMin)
	}
	if len(cfg.TrustedProxies) != 1 || cfg.TrustedProxies[0] != "10.0.0.0/8" {
		t.Fatalf("trusted_proxies: got %v", cfg.TrustedProxies)
	}
	if len(cfg.CORSAllowedOrigins) != 1 {
		t.Fatalf("cors_allowed_origins: got %v", cfg.CORSAllowedOrigins)
	}
	if cfg.ReaderOrigin != "https://read.example.com" {
		t.Fatalf("reader_origin: got %q", cfg.ReaderOrigin)
	}
	if cfg.WebSessionTTLDays != 30 {
		t.Fatalf("web_session_ttl_days: got %d", cfg.WebSessionTTLDays)
	}
}

// TestUnknownKeyIsAStartupError keeps the silent-ignore behavior from
// coming back. A security setting that is read but not applied is worse
// than one that is rejected.
func TestUnknownKeyIsAStartupError(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{
			"top-level key below a table header",
			"[content]\nroot = \"c\"\ninsecure_http = true\n",
			"top-level setting",
		},
		{
			"misspelled key",
			"insecure_htp = true\n",
			"insecure_htp",
		},
		{
			"unknown table",
			"[nonsense]\nvalue = 1\n",
			"nonsense.value",
		},
		{
			"removed open registration",
			"open_registration = true\n",
			"open_registration",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Load(writeConfig(t, tc.body))
			if err == nil {
				t.Fatal("unknown key accepted")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not mention %q", err, tc.want)
			}
		})
	}
}

func TestRemovedOpenRegistrationEnvironmentVariableHasNoEffect(t *testing.T) {
	want, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("LISEUR_OPEN_REGISTRATION", "true")
	got, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("removed environment variable changed config:\n got: %+v\nwant: %+v", got, want)
	}
}

func TestKnownKeysAreNotReportedAsUnknown(t *testing.T) {
	cfg, err := Load(writeConfig(t,
		"insecure_http = true\n[content]\ncache_dir = \"c\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.InsecureHTTP || cfg.Content.CacheDir != "c" {
		t.Fatalf("valid config not applied: %+v", cfg)
	}
}

// TestTopLevelKeysMatchTheExampleFile pins the derived set against an
// independent source, so neither the derivation nor the example can drift
// alone. Anything the example writes above its first [table] header is a
// top-level key by definition.
func TestTopLevelKeysMatchTheExampleFile(t *testing.T) {
	body, err := os.ReadFile("../../liseur-sync.example.toml")
	if err != nil {
		t.Fatal(err)
	}
	fromExample := map[string]bool{}
	for line := range strings.SplitSeq(string(body), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			break
		}
		// Commented-out optional settings still name a real key.
		line = strings.TrimSpace(strings.TrimPrefix(line, "#"))
		key, _, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		if key = strings.TrimSpace(key); key != "" && !strings.Contains(key, " ") {
			fromExample[key] = true
		}
	}
	if len(fromExample) == 0 {
		t.Fatal("example config has no top-level keys to compare against")
	}
	for key := range fromExample {
		if !topLevelKeys[key] {
			t.Errorf("%q is top-level in the example but not derived from Config", key)
		}
	}
	for key := range topLevelKeys {
		if !fromExample[key] {
			t.Errorf("%q is a top-level setting but the example does not document it", key)
		}
	}
}

// TestEveryTopLevelKeyIsNamedInTheHint keeps the diagnostic honest: a new
// top-level setting that is not listed would be misplaced just as easily
// but reported without the explanation.
func TestEveryTopLevelKeyIsNamedInTheHint(t *testing.T) {
	for key := range topLevelKeys {
		body := "[content]\nroot = \"c\"\n" + key + " = 1\n"
		_, err := Load(writeConfig(t, body))
		if err == nil {
			t.Fatalf("%s: misplaced key accepted", key)
		}
		if !strings.Contains(err.Error(), "top-level setting") {
			t.Fatalf("%s: no hint in %q", key, err)
		}
	}
}

// TestARetiredSpeechToTextSectionStillLoads: live speech-to-text was
// removed (ADR-0075), but a deployment that still carries the table must
// start. The values are decoded and ignored.
func TestARetiredSpeechToTextSectionStillLoads(t *testing.T) {
	cfg, err := Load(writeConfig(t,
		"[speech_to_text]\nenabled = true\nurl = \"https://stt.example/v1\"\napi_key = \"k\"\nmodel = \"whisper-small\"\n"))
	if err != nil {
		t.Fatalf("a stale [speech_to_text] table refused to load: %v", err)
	}
	// Decoded only so the decoder does not call the table an unknown key;
	// nothing reads it, and no live setting moved.
	if cfg.Transcribe.Enabled != true || cfg.RetiredSpeechToText["model"] != "whisper-small" {
		t.Fatalf("unexpected configuration: %+v %+v", cfg.Transcribe, cfg.RetiredSpeechToText)
	}
}

// TestARetiredSpeechToTextTableLoadsWhateverKeysItHolds: the table is
// absorbed whole, so a key nobody ever defined is not an unknown-key error
// either (ADR-0075).
func TestARetiredSpeechToTextTableLoadsWhateverKeysItHolds(t *testing.T) {
	cfg, err := Load(writeConfig(t,
		"[speech_to_text]\ntimeout = \"30s\"\nlanes = 4\nnested = { a = [1, 2] }\n\n[content]\ncache_dir = \"covers\"\n"))
	if err != nil {
		t.Fatalf("an unfamiliar [speech_to_text] key refused to load: %v", err)
	}
	if cfg.RetiredSpeechToText["timeout"] != "30s" || cfg.RetiredSpeechToText["lanes"] != int64(4) {
		t.Fatalf("the table was not absorbed whole: %+v", cfg.RetiredSpeechToText)
	}
}

// TestAnUnknownKeyOutsideTheRetiredTableIsStillRefused: absorption is
// bounded to [speech_to_text]; everywhere else a typo still stops startup.
func TestAnUnknownKeyOutsideTheRetiredTableIsStillRefused(t *testing.T) {
	_, err := Load(writeConfig(t,
		"[speech_to_text]\ntimeout = \"30s\"\n\n[content]\ncache_dirs = \"covers\"\n"))
	if err == nil || !strings.Contains(err.Error(), "content.cache_dirs") {
		t.Fatalf("an unknown key outside the retired table was accepted: %v", err)
	}
}

// TestLegacyAudiobookshelfSpeechToTextKeysStillLoad: the same settings used
// to sit under [audiobookshelf]. They are ignored rather than refused, so an
// upgrade cannot stop a working server.
func TestLegacyAudiobookshelfSpeechToTextKeysStillLoad(t *testing.T) {
	cfg, err := Load(writeConfig(t,
		"[audiobookshelf]\nenabled = false\nstt_url = \"https://stt.example/v1\"\nstt_api_key = \"k\"\nstt_model = \"whisper-small\"\n"))
	if err != nil {
		t.Fatalf("legacy audiobookshelf speech-to-text keys refused to load: %v", err)
	}
	// The keys land in the retired fields and nowhere else: they never
	// become a base URL, an account or a credential.
	if cfg.Audiobookshelf.BaseURL != "" || cfg.Audiobookshelf.APIKey != "" ||
		cfg.Audiobookshelf.RetiredSTTModel != "whisper-small" {
		t.Fatalf("unexpected configuration: %+v", cfg.Audiobookshelf)
	}
}

// TestRetiredSpeechToTextEnvironmentStillLoads: a deployment that still
// exports the variables must boot, from either spelling.
func TestRetiredSpeechToTextEnvironmentStillLoads(t *testing.T) {
	for _, name := range []string{"LISEUR_STT_API_KEY", "LISEUR_ABS_STT_API_KEY"} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(name, "k")
			if _, err := Load(writeConfig(t, "[content]\ncache_dir = \"covers\"\n")); err != nil {
				t.Fatalf("%s refused to load: %v", name, err)
			}
		})
	}
}
