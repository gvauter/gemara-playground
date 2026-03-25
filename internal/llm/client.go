package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gvauter/gemara-playground/internal/config"
)

type Client interface {
	Extract(ctx context.Context, systemPrompt, userPrompt string) (map[string]any, error)
}

func NewClient(cfg *config.Config) (Client, error) {
	switch cfg.LLMProvider {
	case "openai":
		if cfg.OpenAIAPIKey == "" {
			return nil, fmt.Errorf("PLAYGROUND_OPENAI_API_KEY is required for the openai provider")
		}
		return newOpenAIClient(cfg.OpenAIAPIKey, cfg.LLMModel), nil
	case "anthropic":
		if cfg.AnthropicKey == "" {
			return nil, fmt.Errorf("PLAYGROUND_ANTHROPIC_API_KEY is required for the anthropic provider")
		}
		return newAnthropicClient(cfg.AnthropicKey, cfg.LLMModel), nil
	case "anthropic-vertex":
		if cfg.GoogleCloudProject == "" {
			return nil, fmt.Errorf("PLAYGROUND_GOOGLE_CLOUD_PROJECT is required for the anthropic-vertex provider")
		}
		return newAnthropicVertexClient(cfg.GoogleCloudRegion, cfg.GoogleCloudProject, cfg.LLMModel)
	default:
		return nil, fmt.Errorf("unknown LLM provider: %s", cfg.LLMProvider)
	}
}

func parseJSONResponse(raw string) (map[string]any, error) {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "```") {
		lines := strings.Split(raw, "\n")
		if len(lines) > 2 {
			raw = strings.Join(lines[1:len(lines)-1], "\n")
		}
	}
	var result map[string]any
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return nil, fmt.Errorf("LLM returned invalid JSON: %w", err)
	}
	return result, nil
}
