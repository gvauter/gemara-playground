package converter

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/gvauter/gemara-playground/internal/config"
	"github.com/gvauter/gemara-playground/internal/llm"
	"github.com/gvauter/gemara-playground/internal/parser"
)

type Result struct {
	ArtifactYAML   string `json:"artifact_yaml"`
	ArtifactType   string `json:"artifact_type"`
	SourceFilename string `json:"source_filename"`
}

func Convert(ctx context.Context, content []byte, filename, layer string, cfg *config.Config) (*Result, error) {
	slog.Info("parsing document", "filename", filename)
	doc, err := parser.Parse(content, filename)
	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}

	client, err := llm.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("LLM client error: %w", err)
	}

	var prompt string
	var artifactType string
	switch layer {
	case "control-catalog":
		prompt = fmt.Sprintf(llm.ControlCatalogPrompt, doc.TextContent)
		artifactType = "ControlCatalog"
	case "guidance-catalog":
		prompt = fmt.Sprintf(llm.GuidanceCatalogPrompt, doc.TextContent)
		artifactType = "GuidanceCatalog"
	default:
		return nil, fmt.Errorf("unknown target layer: %s", layer)
	}

	slog.Info("extracting via LLM", "artifact_type", artifactType, "provider", cfg.LLMProvider)
	extracted, err := client.Extract(ctx, llm.SystemPrompt, prompt)
	if err != nil {
		return nil, fmt.Errorf("LLM extraction error: %w", err)
	}

	gemaraVersion := "v0.5.0"
	var yamlOutput string
	switch layer {
	case "control-catalog":
		yamlOutput, err = BuildControlCatalogYAML(extracted, gemaraVersion)
	case "guidance-catalog":
		yamlOutput, err = BuildGuidanceCatalogYAML(extracted, gemaraVersion)
	}
	if err != nil {
		return nil, fmt.Errorf("YAML build error: %w", err)
	}

	return &Result{
		ArtifactYAML:   yamlOutput,
		ArtifactType:   artifactType,
		SourceFilename: filename,
	}, nil
}
