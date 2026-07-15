# go-research-swarm

A multi-agent research tool built in Go. Give it a topic and three agents (Researcher, Analyst, Writer) work through it in sequence and produce a Markdown report.

Built as a learning project to explore agentic workflows and tool calling with LLMs.

## Setup

```bash
cp .env.example .env
# add your API keys to .env
```

## Usage

**Web UI:**
```bash
go run ./cmd/swarm --api --port 8080
# open http://localhost:8080/web/index.html
```

**CLI:**
```bash
go run ./cmd/swarm --topic "AI trends in 2025" --provider openai --output report.md
```

## Config

```
OPENAI_API_KEY=
ANTHROPIC_API_KEY=
LLM_PROVIDER=openai
```

## Stack

- Go — backend + agent logic
- OpenAI / Anthropic — LLM providers
- DuckDuckGo — web search (no API key needed)
- Vanilla JS — frontend
