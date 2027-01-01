// Command example sends one chat completion through SUPERTOKEN.
// Run: SUPERTOKEN_API_KEY=... go run ./example
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/openai/openai-go/v3"
	"github.com/yanstd888/supertoken-go"
)

func main() {
	client, err := supertoken.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	resp, err := client.Chat.Completions.New(context.Background(), openai.ChatCompletionNewParams{
		Model:    supertoken.ExampleModel, // e.g. supertoken/glm-5.3-flash
		Messages: []openai.ChatCompletionMessageParamUnion{openai.UserMessage("Hello!")},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(resp.Choices[0].Message.Content)
}
