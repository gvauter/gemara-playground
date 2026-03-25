# gemara-playground

An interactive web playground for writing, validating, and learning [Gemara](https://gemara.openssf.org) security compliance artifacts.

## Features

- **Editor** — Write Gemara YAML with syntax highlighting and validate against the CUE schema via [gemara-mcp](https://github.com/gemaraproj/gemara-mcp)
- **Learn** — Browse example artifacts, schema definitions, and the Gemara lexicon
- **Convert** — Upload documents (PDF, CSV, DOCX) and convert them into Gemara artifacts using AI

## Quick Start

### Docker (recommended)

```bash
# With Anthropic via Vertex AI
PLAYGROUND_GOOGLE_CLOUD_PROJECT=my-project-id docker compose up --build

# With Anthropic API key
PLAYGROUND_LLM_PROVIDER=anthropic \
PLAYGROUND_ANTHROPIC_API_KEY=sk-... \
docker compose up --build

# With OpenAI
PLAYGROUND_LLM_PROVIDER=openai \
PLAYGROUND_LLM_MODEL=gpt-4o \
PLAYGROUND_OPENAI_API_KEY=sk-... \
docker compose up --build
```

Open http://localhost:3001

### Local development

```bash
# Backend
go run .

# Frontend (separate terminal)
cd frontend && npm run dev
```

The Vite dev server on port 3000 proxies `/api` to the Go backend on port 3001.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PLAYGROUND_LLM_PROVIDER` | `anthropic-vertex` | LLM provider (`openai`, `anthropic`, `anthropic-vertex`) |
| `PLAYGROUND_LLM_MODEL` | `claude-sonnet-4@20250514` | Model name |
| `PLAYGROUND_OPENAI_API_KEY` | — | OpenAI API key |
| `PLAYGROUND_ANTHROPIC_API_KEY` | — | Anthropic API key |
| `PLAYGROUND_GOOGLE_CLOUD_PROJECT` | — | GCP project ID (for `anthropic-vertex`) |
| `PLAYGROUND_GOOGLE_CLOUD_REGION` | `us-east5` | GCP region |
| `PLAYGROUND_GEMARA_MCP_BINARY` | `gemara-mcp` | Path to gemara-mcp binary |
| `PLAYGROUND_GEMARA_MCP_IMAGE` | `ghcr.io/gemaraproj/gemara-mcp:latest` | Docker image (overrides binary) |
| `PLAYGROUND_HOST` | `0.0.0.0` | Server bind address |
| `PLAYGROUND_PORT` | `3001` | Server port |

## Architecture

```
┌──────────────────────────────────────────────┐
│  gemara-playground                           │
│                                              │
│  ┌─────────────┐     ┌────────────────────┐  │
│  │ React SPA   │────▶│  Go API Server     │  │
│  │ (Monaco     │     │                    │  │
│  │  Editor)    │     │  /api/validate ────┼──┼──▶ gemara-mcp (subprocess)
│  │             │     │  /api/schema   ────┼──┼──▶ gemara-mcp (subprocess)
│  │             │     │  /api/convert  ────┼──┼──▶ LLM API + gemara-mcp
│  │             │     │  /api/examples     │  │
│  └─────────────┘     └────────────────────┘  │
└──────────────────────────────────────────────┘
```

- **Frontend**: React + TypeScript + Vite + Monaco Editor + Tailwind CSS
- **Backend**: Go + chi router
- **Validation**: gemara-mcp spawned as subprocess, communicates over MCP (stdio)
- **Conversion**: LLM-powered extraction (OpenAI / Anthropic / Vertex AI)

## License

Apache-2.0
