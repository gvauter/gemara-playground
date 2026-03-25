package config

import (
	"os"
	"strconv"
)

type Config struct {
	LLMProvider        string
	LLMModel           string
	OpenAIAPIKey       string
	AnthropicKey       string
	GoogleCloudProject string
	GoogleCloudRegion  string
	GemaraMCPBinary    string
	GemaraMCPImage     string
	Host               string
	Port               int
	MaxFileSizeMB      int
}

func Load() *Config {
	return &Config{
		LLMProvider:        envOr("PLAYGROUND_LLM_PROVIDER", "anthropic-vertex"),
		LLMModel:           envOr("PLAYGROUND_LLM_MODEL", "claude-sonnet-4@20250514"),
		OpenAIAPIKey:       os.Getenv("PLAYGROUND_OPENAI_API_KEY"),
		AnthropicKey:       os.Getenv("PLAYGROUND_ANTHROPIC_API_KEY"),
		GoogleCloudProject: os.Getenv("PLAYGROUND_GOOGLE_CLOUD_PROJECT"),
		GoogleCloudRegion:  envOr("PLAYGROUND_GOOGLE_CLOUD_REGION", "us-east5"),
		GemaraMCPBinary:    envOr("PLAYGROUND_GEMARA_MCP_BINARY", "gemara-mcp"),
		GemaraMCPImage:     envOr("PLAYGROUND_GEMARA_MCP_IMAGE", "ghcr.io/gemaraproj/gemara-mcp:latest"),
		Host:               envOr("PLAYGROUND_HOST", "0.0.0.0"),
		Port:               envOrInt("PLAYGROUND_PORT", 3001),
		MaxFileSizeMB:      envOrInt("PLAYGROUND_MAX_FILE_SIZE_MB", 50),
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envOrInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
