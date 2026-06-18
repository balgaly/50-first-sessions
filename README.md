# 50 First Sessions

[![Go Report Card](https://goreportcard.com/badge/github.com/balgaly/50-first-sessions)](https://goreportcard.com/report/github.com/balgaly/50-first-sessions)
[![License: MIT](https://img.shields.io/badge/License-MIT-indigo.svg)](LICENSE)
[![GitHub release](https://img.shields.io/github/v/release/balgaly/50-first-sessions)](https://github.com/balgaly/50-first-sessions/releases)

![fifty demo](demo/fifty-demo.gif)

> Like the morning video in *50 First Dates* — for your git repos.

You open a project you haven't touched in three weeks. You stare at the code. Nothing. You've forgotten everything.

**50 First Sessions** reads your git history and generates a beautiful narrative catch-up brief — the story of your project, where you left off, and exactly what to do next.

```
  50 FIRST SESSIONS  ·  contest-watch-buddy
  104 commits · 32 days since last touch · JavaScript

THE STORY
──────────────────────────────────────────────────
  Contest Watch Buddy (rebranded as EuroBuddy) is a real-time
  collaborative voting and scoreboarding app built for watching
  Eurovision, where users can create private rooms to vote on songs
  together and see live leaderboards with animated emoji reactions.

CHAPTER TIMELINE
──────────────────────────────────────────────────
  ◦  2025-03-07  Project initialized — Foundation laid as a fresh React project.
  ◦  2026-05-02  Global rankings + CI/CD — THIS ROOM / EVERYONE toggle and GitHub Actions.
  ◦  2026-05-09  Rebranded to EuroBuddy — presence heartbeat, 180s detection.
  ◦  2026-05-12  Core features shipped — emoji reactions, scoring, monitor controls.
  ◦  2026-05-15  Semi-final 2 prep — SF2 default, emoji polish, border flash coding.
  ▶  2026-05-17  Final night + farewell UX — phantom scores fixed, contest closed.

WHERE YOU LEFT OFF
──────────────────────────────────────────────────
  In mid-May, the project was live during Eurovision finals with rapid
  iteration on bugs. The most recent commit added farewell copy to the
  closed voting screen — the event concluded, final polish done.

OPEN THREADS
──────────────────────────────────────────────────
  ⚑  Post-event cleanup — 32 days since last touch, no retrospective yet.
  ⚑  Phantom votes — root cause unclear from QA report (commit 9e69542).
  ⚑  Emoji performance at scale — degradation at 100 users, untested peak.

NEXT SCENE
──────────────────────────────────────────────────
  Review the QA report from May 15 and the farewell commit. Check
  for post-event feedback before the project goes dormant until
  next Eurovision cycle.
```

## Install

```bash
# macOS / Linux
brew install balgaly/tap/fifty

# Go users
go install github.com/balgaly/50-first-sessions/cmd/fifty@latest

# Windows (download from Releases)
# https://github.com/balgaly/50-first-sessions/releases
```

Or download a pre-built binary from [Releases](https://github.com/balgaly/50-first-sessions/releases).

## Usage

```bash
# In any git repo
cd your-project
fifty

# Point at a specific repo
fifty /path/to/repo

# No API key? See a sample brief
fifty --demo

# Copy shareable snippet to clipboard
fifty --share

# Raw JSON output (pipe to jq)
fifty --json | jq .next_scene

# Only recent history
fifty --since 90

# Plain text (no colors)
fifty --no-color
```

## Setup

`fifty` needs an LLM API key. Set one of:

```bash
# Anthropic (Claude) — recommended
export ANTHROPIC_API_KEY=sk-ant-...

# AWS Bedrock (auto-detected if CLAUDE_CODE_USE_BEDROCK=1)
# Uses your AWS profile — no extra config needed
fifty --provider bedrock

# OpenAI
export OPENAI_API_KEY=sk-...
fifty --provider openai --model gpt-4o-mini
```

Get an Anthropic key at [console.anthropic.com](https://console.anthropic.com). Each brief costs ~$0.006 with claude-haiku.

## How it works

```
git repo  →  collector (commits, tags, branches)
          →  Claude API (narrative synthesis)
          →  Lipgloss terminal output + brief.md
```

1. **Collect** — reads git history: commits, authors, tags, branches, file types
2. **Synthesize** — sends structured context to Claude, gets back a narrative brief
3. **Render** — displays with Lipgloss terminal styling, saves `brief.md`

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--model` | `claude-haiku-4-5-20251001` | LLM model |
| `--provider` | auto-detected | `anthropic`, `bedrock`, or `openai` |
| `--save` | `true` | Save `brief.md` to repo root |
| `--share` | `false` | Copy shareable Twitter/X snippet to clipboard |
| `--since N` | `0` (all time) | Limit to last N days of history |
| `--json` | `false` | Output raw JSON |
| `--no-color` | `false` | Plain text output |
| `--demo` | `false` | Show sample brief (no key/repo needed) |

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT — see [LICENSE](LICENSE).

---

*Named after the 2004 film [50 First Dates](https://en.wikipedia.org/wiki/50_First_Dates).*
