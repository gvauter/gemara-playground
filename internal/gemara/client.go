package gemara

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os/exec"

	"github.com/gvauter/gemara-playground/internal/config"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Client struct {
	session *mcp.ClientSession
}

type ValidationResult struct {
	Valid   bool     `json:"valid"`
	Errors []string `json:"errors,omitempty"`
	Message string  `json:"message"`
}

func NewClient(ctx context.Context, cfg *config.Config) (*Client, error) {
	var cmd *exec.Cmd
	if cfg.GemaraMCPImage != "" {
		slog.Info("connecting to gemara-mcp via docker", "image", cfg.GemaraMCPImage)
		cmd = exec.Command("docker", "run", "--rm", "-i", cfg.GemaraMCPImage, "serve")
	} else {
		slog.Info("connecting to gemara-mcp binary", "path", cfg.GemaraMCPBinary)
		cmd = exec.Command(cfg.GemaraMCPBinary, "serve")
	}

	transport := &mcp.CommandTransport{Command: cmd}
	client := mcp.NewClient(
		&mcp.Implementation{Name: "gemara-playground", Version: "1.0.0"},
		nil,
	)

	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to gemara-mcp: %w", err)
	}

	return &Client{session: session}, nil
}

func (c *Client) Validate(ctx context.Context, artifactYAML, definition string) (*ValidationResult, error) {
	params := &mcp.CallToolParams{
		Name: "validate_gemara_artifact",
		Arguments: map[string]any{
			"artifact_content": artifactYAML,
			"definition":      definition,
		},
	}

	result, err := c.session.CallTool(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("gemara-mcp validate call failed: %w", err)
	}

	if result.IsError {
		if errMsg := result.GetError(); errMsg != nil {
			return nil, fmt.Errorf("gemara-mcp validation error: %w", errMsg)
		}
		return nil, fmt.Errorf("gemara-mcp validation returned an error")
	}

	if result.StructuredContent != nil {
		b, err := json.Marshal(result.StructuredContent)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal structured content: %w", err)
		}
		var vr ValidationResult
		if err := json.Unmarshal(b, &vr); err != nil {
			return nil, fmt.Errorf("failed to parse structured content: %w", err)
		}
		return &vr, nil
	}

	for _, content := range result.Content {
		if tc, ok := content.(*mcp.TextContent); ok {
			var vr ValidationResult
			if err := json.Unmarshal([]byte(tc.Text), &vr); err != nil {
				return nil, fmt.Errorf("failed to parse validation result: %w", err)
			}
			return &vr, nil
		}
	}

	return nil, fmt.Errorf("gemara-mcp returned no parseable content")
}

// ReadResource fetches a resource by URI from the gemara-mcp server.
func (c *Client) ReadResource(ctx context.Context, uri string) (string, error) {
	result, err := c.session.ReadResource(ctx, &mcp.ReadResourceParams{URI: uri})
	if err != nil {
		return "", fmt.Errorf("failed to read resource %s: %w", uri, err)
	}

	if len(result.Contents) == 0 {
		return "", fmt.Errorf("no content returned for resource %s", uri)
	}

	return result.Contents[0].Text, nil
}

func (c *Client) Close() error {
	if c.session != nil {
		return c.session.Close()
	}
	return nil
}
