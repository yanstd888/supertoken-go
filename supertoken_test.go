package supertoken

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func TestNewClientFromEnvMissingKey(t *testing.T) {
	t.Setenv(EnvAPIKey, "")
	if _, err := NewClientFromEnv(); !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("expected ErrMissingAPIKey, got %v", err)
	}
}

// TestChatCompletionRequestShape points the factory client at a local test
// server (via the pass-through base URL option) and asserts the request the
// SDK sends: path, Bearer auth, and JSON body. No network, no real key.
func TestChatCompletionRequestShape(t *testing.T) {
	var gotPath, gotAuth string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"chatcmpl-test","object":"chat.completion","created":0,` +
			`"model":"` + ExampleModel + `","choices":[{"index":0,"finish_reason":"stop",` +
			`"message":{"role":"assistant","content":"hello"}}],` +
			`"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`))
	}))
	defer srv.Close()

	client := NewClient("test-key", option.WithBaseURL(srv.URL+"/v1"))
	resp, err := client.Chat.Completions.New(context.Background(), openai.ChatCompletionNewParams{
		Model:    ExampleModel,
		Messages: []openai.ChatCompletionMessageParamUnion{openai.UserMessage("hi")},
	})
	if err != nil {
		t.Fatalf("chat completion: %v", err)
	}
	if gotPath != "/v1/chat/completions" {
		t.Errorf("path = %q, want /v1/chat/completions", gotPath)
	}
	if gotAuth != "Bearer test-key" {
		t.Errorf("Authorization = %q, want Bearer test-key", gotAuth)
	}
	if gotBody["model"] != ExampleModel {
		t.Errorf("body model = %v, want %s", gotBody["model"], ExampleModel)
	}
	if len(resp.Choices) != 1 || !strings.Contains(resp.Choices[0].Message.Content, "hello") {
		t.Errorf("unexpected response: %+v", resp.Choices)
	}
}

func TestDefaults(t *testing.T) {
	if DefaultBaseURL != "https://api.supertoken.id/v1" {
		t.Errorf("DefaultBaseURL = %q", DefaultBaseURL)
	}
	if EnvAPIKey != "SUPERTOKEN_API_KEY" {
		t.Errorf("EnvAPIKey = %q", EnvAPIKey)
	}
}
