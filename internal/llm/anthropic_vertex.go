package llm

import (
	"context"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/vertex"
)

type anthropicVertexClient struct {
	client anthropic.Client
	model  string
}

func newAnthropicVertexClient(region, projectID, model string) (*anthropicVertexClient, error) {
	client := anthropic.NewClient(
		vertex.WithGoogleAuth(context.Background(), region, projectID),
	)
	return &anthropicVertexClient{client: client, model: model}, nil
}

func (c *anthropicVertexClient) Extract(ctx context.Context, systemPrompt, userPrompt string) (map[string]any, error) {
	stream := c.client.Messages.NewStreaming(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(c.model),
		MaxTokens: int64(32768),
		System:    []anthropic.TextBlockParam{{Text: systemPrompt}},
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(userPrompt))},
	})

	var buf strings.Builder
	for stream.Next() {
		event := stream.Current()
		if event.Type == "content_block_delta" {
			delta := event.AsContentBlockDelta()
			if delta.Delta.Type == "text_delta" {
				buf.WriteString(delta.Delta.Text)
			}
		}
	}
	if err := stream.Err(); err != nil {
		return nil, fmt.Errorf("Anthropic Vertex AI streaming failed: %w", err)
	}

	content := buf.String()
	if content == "" {
		return nil, fmt.Errorf("Anthropic Vertex AI returned empty response")
	}
	return parseJSONResponse(content)
}
