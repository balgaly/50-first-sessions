# 50 First Sessions

> Like the morning video in *50 First Dates* — for your git repos.

You open a project you haven't touched in three weeks. You stare at the code. Nothing. You've forgotten everything.

**50 First Sessions** reads your git history and generates a beautiful narrative catch-up brief — the story of your project, where you left off, and exactly what to do next.

```
╔══════════════════════════════════════════════════════╗
║  50 FIRST SESSIONS  ·  agents-hr                     ║
╚══════════════════════════════════════════════════════╝

  13 commits · 81 days since last touch · Python

THE STORY
─────────────────────────────────────────────
  agents-hr is an AI code review agent called Sentry that
  automatically reviews GitHub pull requests — tough on
  bugs, kind to developers.

CHAPTER TIMELINE
─────────────────────────────────────────────
◦  2026-03  Initial scaffold — FastAPI app with health
             endpoint and bearer auth established
◦  2026-03  Core review engine — Claude integration with
             Sentry personality and rule filtering
◦  2026-03  Infrastructure — Terraform IaC for GCP Cloud
             Run, Secret Manager, and IAM deployed
▶  2026-03  Scout module — Pipeline dashboard and Docker
             deployment config shipped as final commit

WHERE YOU LEFT OFF
─────────────────────────────────────────────
  The last sprint added a full CRM-style pipeline tracker
  with discovery, outreach, and conversion metrics. The
  Scout module found GitHub builders and scored them.
  Docker deployment config was the final piece shipped.

OPEN THREADS
─────────────────────────────────────────────
  ⚑  Scout pipeline — Discovery and outreach endpoints
     added but no tests written
  ⚑  Docker deployment — Config present, deployment
     status unknown

NEXT SCENE
─────────────────────────────────────────────
  Start by running the Docker container locally to verify
  the Scout pipeline endpoints are functional, then write
  one integration test for the GitHub discovery engine.
```

## Install

```bash
# macOS / Linux
brew install snir-balgaly/tap/fifty

# Go users
go install github.com/snir-balgaly/fifty/cmd/fifty@latest

# Windows (Scoop)
scoop bucket add snir-balgaly https://github.com/snir-balgaly/scoop-bucket
scoop install fifty
```

Or download a pre-built binary from [Releases](https://github.com/snir-balgaly/fifty/releases).

## Usage

```bash
# In any git repo
cd your-project
fifty

# Point at a specific repo
fifty /path/to/repo

# Use a faster/cheaper model
fifty --model claude-haiku-4-5-20251001

# Raw JSON output (pipe to jq, etc.)
fifty --json | jq .next_scene

# Only look at recent history
fifty --since 30

# Plain text (no colors)
fifty --no-color
```

## Setup

`fifty` needs an LLM API key to generate the narrative. Set one of:

```bash
# Anthropic (Claude) — recommended
export ANTHROPIC_API_KEY=sk-ant-...

# OpenAI
export OPENAI_API_KEY=sk-...
fifty --provider openai --model gpt-4o-mini
```

Get an Anthropic key at [console.anthropic.com](https://console.anthropic.com). Each brief costs ~$0.006 with claude-haiku.

## How it works

```
git repo
  └── git log + tags + branches
        └── structured context JSON
              └── Claude API (narrative synthesis)
                    └── beautiful terminal output
                          └── brief.md saved to repo root
```

1. **Collect** — reads git history: commits, authors, tags, branches, file types
2. **Synthesize** — sends structured context to Claude, gets back a narrative JSON brief
3. **Render** — displays the brief with Lipgloss terminal styling and saves `brief.md`

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--model` | `claude-haiku-4-5-20251001` | LLM model |
| `--provider` | `anthropic` | LLM provider: `anthropic`, `openai` |
| `--save` | `true` | Save `brief.md` to repo root |
| `--since N` | `0` (all time) | Limit to last N days |
| `--json` | `false` | Output raw JSON |
| `--no-color` | `false` | Plain text output |

## Contributing

PRs welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

MIT — see [LICENSE](LICENSE).

---

*Named after the 2004 film [50 First Dates](https://en.wikipedia.org/wiki/50_First_Dates).*
