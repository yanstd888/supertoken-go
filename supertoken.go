// Package supertoken is a thin factory over the official OpenAI Go SDK
// (github.com/openai/openai-go) preconfigured for SUPERTOKEN
// (https://supertoken.id), a prepaid AI API credit service — not crypto.
//
// Disclosure: this package is maintained by Yan (github.com/yanstd888),
// who runs SUPERTOKEN.
//
// The returned value is a plain openai.Client, so the full openai-go API
// surface (chat completions, streaming, models, ...) works unchanged;
// only the base URL and API key differ from calling OpenAI directly.
package supertoken

import (
	"errors"
	"os"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

// DefaultBaseURL is the OpenAI-compatible SUPERTOKEN API endpoint.
const DefaultBaseURL = "https://api.supertoken.id/v1"

// EnvAPIKey is the environment variable NewClient reads when no key is given.
const EnvAPIKey = "SUPERTOKEN_API_KEY"

// ExampleModel is one model ID from the SUPERTOKEN catalog, shown in the
// README example. See https://supertoken.id for the current catalog.
const ExampleModel = "supertoken/glm-5.3-flash"

// ErrMissingAPIKey is returned by NewClientFromEnv when SUPERTOKEN_API_KEY is unset.
var ErrMissingAPIKey = errors.New("supertoken: SUPERTOKEN_API_KEY is not set")

// NewClient returns an openai.Client pointed at SUPERTOKEN using apiKey.
// Extra openai-go options (timeouts, retries, HTTP client, a custom base
// URL, ...) can be passed through; they are applied after the defaults, so
// they win on conflict.
func NewClient(apiKey string, opts ...option.RequestOption) openai.Client {
	all := make([]option.RequestOption, 0, len(opts)+2)
	all = append(all,
		option.WithBaseURL(DefaultBaseURL),
		option.WithAPIKey(apiKey),
	)
	all = append(all, opts...)
	return openai.NewClient(all...)
}

// NewClientFromEnv is NewClient with the key read from SUPERTOKEN_API_KEY.
// It returns ErrMissingAPIKey instead of building a client that would only
// fail on its first request.
func NewClientFromEnv(opts ...option.RequestOption) (openai.Client, error) {
	key := os.Getenv(EnvAPIKey)
	if key == "" {
		return openai.Client{}, ErrMissingAPIKey
	}
	return NewClient(key, opts...), nil
}
