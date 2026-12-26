package config

import (
	"fmt"
	"log/slog"
	"os"
	"reflect"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

// Load reads the TOML file at path (if it exists) over the defaults,
// then applies env overrides, then validates.
//
// A key the decoder did not recognize is a startup error rather than a
// warning. TOML binds a bare key to the table above it, so writing
// insecure_http below [content] silently produces content.insecure_http
// and leaves the real setting at its default — the operator asked for
// something and got the opposite with no indication. Refusing to start is
// the only outcome that cannot be missed.
func Load(path string) (Config, error) {
	c := Default()
	meta := toml.MetaData{}
	if path != "" {
		if _, err := os.Stat(path); err == nil {
			decoded, err := toml.DecodeFile(path, &c)
			if err != nil {
				return c, err
			}
			meta = decoded
			if err := unknownKeyError(path, undecodedUnknown(meta)); err != nil {
				return c, err
			}
			// The single entry only exists when the file says so. Its
			// default name would otherwise look like a peer nobody
			// configured, and would refuse a list entry the same name.
			c.mirrorDefined = keyDefined(meta, "mirror")
		} else if !os.IsNotExist(err) {
			return c, err
		}
	}
	warnRetiredSpeechToText(meta)
	if keyDefined(meta, "narrate", "url") || keyDefined(meta, "narrate", "socket") || os.Getenv("LISEUR_NARRATE_URL") != "" || os.Getenv("LISEUR_NARRATE_SOCKET") != "" {
		slog.Warn("standalone Narrate settings ignored. Configure embedded processing in Administration > Narration")
	}
	c.applyEnv()
	return c, c.Validate()
}

// retiredSpeechToTextEnv are the variables the removed live
// speech-to-text feature read. A deployment still exporting them must
// boot: they are ignored, and one warning says so.
var retiredSpeechToTextEnv = []string{
	"LISEUR_STT_ENABLED", "LISEUR_STT_URL", "LISEUR_STT_API_KEY", "LISEUR_STT_MODEL",
	"LISEUR_ABS_STT_URL", "LISEUR_ABS_STT_API_KEY", "LISEUR_ABS_STT_MODEL",
}

// warnRetiredSpeechToText names every setting still in the file or the
// environment for live speech-to-text, which ADR-0075 removed. It is one
// warning rather than a refusal: the settings no longer do anything, and
// stopping a working deployment over them would not.
func warnRetiredSpeechToText(meta toml.MetaData) {
	var ignored []string
	if keyDefined(meta, "speech_to_text") {
		ignored = append(ignored, "[speech_to_text]")
	}
	for _, key := range []string{"stt_url", "stt_api_key", "stt_model"} {
		if keyDefined(meta, "audiobookshelf", key) {
			ignored = append(ignored, "audiobookshelf."+key)
		}
	}
	for _, name := range retiredSpeechToTextEnv {
		if _, ok := os.LookupEnv(name); ok {
			ignored = append(ignored, name)
		}
	}
	if len(ignored) == 0 {
		return
	}
	sort.Strings(ignored)
	slog.Warn("live speech-to-text was removed; these settings are ignored. "+
		"Generate a transcript with liseur-narrate for text-synced audio",
		"ignored", strings.Join(ignored, ", "))
}

// keyDefined reports whether the file names path, whatever case each
// part was written in. The decoder binds a key to a struct field by
// folding case, while MetaData.IsDefined matches exactly, so a [Mirror]
// header fills the struct and looks absent at the same time.
func keyDefined(meta toml.MetaData, path ...string) bool {
	for _, key := range meta.Keys() {
		if len(key) < len(path) {
			continue
		}
		match := true
		for i, part := range path {
			if !strings.EqualFold(key[i], part) {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

// undecodedUnknown is meta.Undecoded() without the retired
// [speech_to_text] table. That table is decoded into a map and ignored, so
// its keys are not this server's to know — not even the ones nested inside
// a value, which the decoder leaves unrecorded (ADR-0075).
func undecodedUnknown(meta toml.MetaData) []toml.Key {
	var unknown []toml.Key
	for _, key := range meta.Undecoded() {
		if len(key) == 2 && strings.EqualFold(key[0], "narrate") && (strings.EqualFold(key[1], "url") || strings.EqualFold(key[1], "socket")) {
			continue
		}
		if len(key) > 0 && strings.EqualFold(key[0], "speech_to_text") {
			continue
		}
		unknown = append(unknown, key)
	}
	return unknown
}

func unknownKeyError(path string, undecoded []toml.Key) error {
	if len(undecoded) == 0 {
		return nil
	}
	keys := make([]string, 0, len(undecoded))
	for _, key := range undecoded {
		keys = append(keys, key.String())
	}
	sort.Strings(keys)
	hint := ""
	// The overwhelmingly likely cause is a top-level key written below a
	// table header, so name that case instead of leaving the operator to
	// work out why a key they can see in the example file is unknown.
	for _, key := range keys {
		if hint != "" {
			break
		}
		if base := key[strings.LastIndex(key, ".")+1:]; base != key &&
			isTopLevelKey(base) {
			hint = fmt.Sprintf(
				"; %q is a top-level setting and must appear "+
					"before the first [table] header", base)
			break
		}
	}
	return fmt.Errorf("%s: unknown configuration key(s): %s%s",
		path, strings.Join(keys, ", "), hint)
}

// topLevelKeys are the settings that live outside any table: exactly the
// ones whose position in the file decides whether they take effect. It is
// derived from the struct rather than listed, so a new top-level setting
// gets the diagnostic without anyone remembering to add it here.
var topLevelKeys = func() map[string]bool {
	keys := map[string]bool{}
	t := reflect.TypeOf(Config{})
	for i := range t.NumField() {
		field := t.Field(i)
		name, _, _ := strings.Cut(field.Tag.Get("toml"), ",")
		if name == "" || name == "-" {
			continue
		}
		if field.Type.Kind() == reflect.Struct || field.Type.Kind() == reflect.Map {
			continue // a [table] header, not a bare key
		}
		keys[name] = true
	}
	return keys
}()

func isTopLevelKey(name string) bool { return topLevelKeys[name] }
