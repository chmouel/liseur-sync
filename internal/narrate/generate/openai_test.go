package generate

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/chmouel/liseur-sync/internal/config"
)

func TestSeparateChatProviders(t *testing.T) {
	n := config.Default().Narrate
	n.TextBaseURL, n.TextAPIKey, n.TextModel = "https://text.example/gateway/v1/", "text-key", "dialogue-model"
	n.AudioBaseURL, n.AudioAPIKey, n.AudioModel = "https://audio.example/v1", "audio-key", "speech-model"
	c := Client{Text: n.TextProvider(), Audio: n.AudioProvider(), TextAPI: "chat/completions"}
	c.Transport = responseTransport(func(r *http.Request) *http.Response {
		var req struct {
			Model    string
			Messages []struct{ Role, Content string }
			Format   struct {
				Type   string
				Schema struct {
					Name   string
					Strict bool
					Schema json.RawMessage
				} `json:"json_schema"`
			} `json:"response_format"`
			Audio struct{ Format string }
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		var body string
		switch r.URL.String() {
		case "https://text.example/gateway/v1/chat/completions":
			if r.Header.Get("Authorization") != "Bearer text-key" || req.Model != "dialogue-model" ||
				req.Format.Type != "json_schema" || !req.Format.Schema.Strict || req.Format.Schema.Name != "dialogue" ||
				len(req.Format.Schema.Schema) == 0 || len(req.Messages) != 2 || req.Messages[0].Role != "system" ||
				!strings.Contains(req.Messages[1].Content, "Hello") {
				t.Fatal("wrong text credentials, model or structured request")
			}
			data := `{"characters":[],"paragraphs":[{"id":1,"fragments":[{"speaker":"narrator","text":"Hello"}]}]}`
			body = fmt.Sprintf(`{"choices":[{"finish_reason":"stop","message":{"content":%q}}],"usage":{"prompt_tokens":3}}`, data)
		case "https://audio.example/v1/chat/completions":
			if r.Header.Get("Authorization") != "Bearer audio-key" || req.Model != "speech-model" || req.Audio.Format != "wav" {
				t.Fatal("wrong speech credentials, model or audio format")
			}
			body = `{"choices":[{"finish_reason":"stop","message":{"audio":{"data":"YWJj","transcript":"Hello"}}}]}`
		default:
			t.Fatal("unexpected provider URL", r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}
	})
	var usage Usage
	result, err := c.analyze(t.Context(), "en", "", "", nil, []paragraph{{ID: 1, Text: "Hello"}}, &usage)
	if err != nil || result == nil || usage.Input != 3 {
		t.Fatal("dialogue analysis failed", err)
	}
	audio, _, err := c.speech(t.Context(), request{Model: c.Audio.Model, Text: "Hello"}, &usage)
	if err != nil || string(audio) != "abc" {
		t.Fatal("speech failed", err)
	}
}

func TestProviderRedirectRefused(t *testing.T) {
	n := config.Default().Narrate
	n.OpenAIKey = "shared"
	c := Client{Text: n.TextProvider(), Transport: responseTransport(func(r *http.Request) *http.Response {
		if r.URL.String() != "https://api.openai.com/v1/responses" || r.Header.Get("Authorization") != "Bearer shared" {
			t.Fatal("unexpected destination or authorization")
		}
		return &http.Response{StatusCode: 307, Header: http.Header{"Location": {"https://other.example/"}}, Body: http.NoBody}
	})}
	if _, err := c.structured(t.Context(), "dialogue", "prompt", analysisSchema, "book text", &Usage{}); err == nil {
		t.Fatal("accepted redirect")
	}
}
