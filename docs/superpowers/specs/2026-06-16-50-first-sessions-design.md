---
title: 50 First Sessions — Design Spec
date: 2026-06-16
status: approved
---

# 50 First Sessions — Design Spec

## Problem

Developers frequently return to projects after days, weeks, or months away. Reconstructing context — what the project does, what was being worked on, what's unresolved — wastes time and breaks flow. No existing tool addresses this with a narrative, human-readable catch-up brief.

## Solution

A CLI tool (`fifty`) that reads any git repo and generates a beautiful terminal narrative: the project's story, key milestones, where you left off, open threads, and a recommended first action. Like the morning video in *50 First Dates*.

## Architecture

Three internal packages:

- **`internal/collector`** — reads git history via `git` CLI: commits, tags, branches, file types, remote URL, description (from package.json/pyproject.toml)
- **`internal/synthesizer`** — sends structured `RepoContext` JSON to Claude API, receives structured `Brief` JSON back
- **`internal/renderer`** — renders `Brief` to terminal (Lipgloss) and saves `brief.md`

## Data Model

```
RepoContext → Brief
```

`RepoContext`: name, remote URL, description, total commits, first/last commit, top authors, recent 50 commits, tags, branches, primary language, days since last commit.

`Brief`: project identity (2 sentences), timeline (3-7 chapters), last chapter (2-3 sentences), open threads (1-5), next scene (1-2 sentences).

## Output

- **Terminal**: Lipgloss-styled with 5 sections (story, timeline, last chapter, open threads, next scene). Deep indigo header, amber timeline, green next scene.
- **brief.md**: Markdown equivalent, saved to repo root (gitignored).
- **Shareable snippet**: `--share` flag copies Twitter-ready text to clipboard.
- **GIF**: `--gif` flag runs VHS to record the generation.

## LLM Strategy

- Default: Anthropic (`claude-haiku-4-5-20251001`) — fast, cheap (~$0.006/run)
- Quality mode: `--model claude-sonnet-4-6`
- Configurable: `--provider openai` with `OPENAI_API_KEY`
- No bundled key — user supplies via env var
- First-run without key: beautiful Lipgloss onboarding screen

## Distribution

- Homebrew tap (primary, macOS/Linux)
- `go install` (Go users)
- GitHub Releases binaries for Windows/Linux/macOS via GoReleaser
- Single static binary, no runtime dependencies

## Virality Mechanics

1. Beautiful terminal output → screenshots naturally shared
2. `--gif` auto-generates VHS recording for README/Twitter
3. Movie reference in name explains itself without explanation
4. Near-zero friction: one command in any git repo

## Success Criteria (6 months)

- 500+ GitHub stars
- HN "Show HN" front page
- Listed in awesome-cli-tools or similar curated lists
