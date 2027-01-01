# supertoken-go

Thin Go factory for [SUPERTOKEN](https://supertoken.id) — prepaid AI API
credits (not crypto) behind one OpenAI-compatible API key. It returns a
plain client from the official
[openai-go](https://github.com/openai/openai-go) SDK, preconfigured with the
SUPERTOKEN base URL, so the full SDK surface works unchanged.

> Disclosure: maintained by Yan ([@yanstd888](https://github.com/yanstd888)),
> who runs SUPERTOKEN.

## Install

```sh
go get github.com/yanstd888/supertoken-go
```

Requires Go 1.22+. The wrapper pins `openai-go/v3 v3.44.0`, the last line
supporting Go 1.22–1.24; applications on Go 1.26+ can `go get -u
github.com/openai/openai-go/v3@latest` alongside it.

## Usage

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/openai/openai-go/v3"
	"github.com/yanstd888/supertoken-go"
)

func main() {
	// Reads SUPERTOKEN_API_KEY; base URL defaults to https://api.supertoken.id/v1
	client, err := supertoken.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	resp, err := client.Chat.Completions.New(context.Background(), openai.ChatCompletionNewParams{
		Model:    supertoken.ExampleModel, // supertoken/glm-5.3-flash; see supertoken.id for the catalog
		Messages: []openai.ChatCompletionMessageParamUnion{openai.UserMessage("Hello!")},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(resp.Choices[0].Message.Content)
}
```

Or pass the key explicitly, plus any openai-go options (timeout, retries,
custom HTTP client, custom base URL):

```go
client := supertoken.NewClient(os.Getenv("SUPERTOKEN_API_KEY"),
	option.WithRequestTimeout(30*time.Second),
	option.WithMaxRetries(2),
)
```

## Why a wrapper at all?

You can call SUPERTOKEN with bare openai-go:
`openai.NewClient(option.WithBaseURL("https://api.supertoken.id/v1"), option.WithAPIKey(...))`.
This package just saves those two lines, names the env var, and fails fast
when the key is missing. Nothing is proxied or hidden.

## License

MIT
