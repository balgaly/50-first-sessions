# Contributing to 50 First Sessions

## Run locally

```bash
git clone https://github.com/balgaly/50-first-sessions
cd 50-first-sessions
go build -o fifty ./cmd/fifty
./fifty --demo          # test without API key
./fifty /path/to/repo   # test on a real repo (needs ANTHROPIC_API_KEY or AWS Bedrock)
```

## Submit a PR

1. Fork the repo
2. Create a branch: `git checkout -b feat/your-feature`
3. Make changes, verify `go build ./...` passes
4. Commit with conventional format: `feat:`, `fix:`, `docs:`, etc.
5. Open a PR — describe what it does and why

## Project structure

```
cmd/fifty/          CLI entrypoint (Cobra flags, demo mode, share)
internal/collector/ Git history reader → RepoContext
internal/synthesizer/ LLM call → Brief JSON (Anthropic / Bedrock)
internal/renderer/  Lipgloss terminal output + brief.md writer
```

## LLM providers

- `ANTHROPIC_API_KEY` — direct Claude API
- AWS Bedrock — auto-detected when `CLAUDE_CODE_USE_BEDROCK=1` or pass `--provider bedrock`
- OpenAI — `OPENAI_API_KEY` + `--provider openai`
