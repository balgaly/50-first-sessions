package synthesizer

import (
	"encoding/json"
	"fmt"

	"github.com/balgaly/50-first-sessions/internal/collector"
)

func buildPrompt(ctx *collector.RepoContext) string {
	ctxJSON, _ := json.MarshalIndent(ctx, "", "  ")

	return fmt.Sprintf(`You are a technical storyteller helping a developer return to a project after time away.

Given the repository context below, produce a "50 First Sessions" brief — a warm, human narrative that answers:
- What IS this project, in plain English?
- What were the major chapters of its history?
- Where did the developer leave off?
- What loose threads are still open?
- What should they do first when they sit down today?

Repository context:
%s

Respond with ONLY valid JSON matching this exact schema — no markdown fences, no commentary:
{
  "project_identity": "1-2 sentences describing what this project is and what it does",
  "timeline": [
    {
      "date": "YYYY-MM or YYYY-MM-DD",
      "title": "Short milestone title (5-8 words)",
      "summary": "One sentence describing what happened"
    }
  ],
  "last_chapter": "2-3 sentences about the most recent work — what was being built, changed, or fixed",
  "open_threads": [
    {
      "title": "Short thread title",
      "detail": "One sentence detail (optional)"
    }
  ],
  "next_scene": "A specific, actionable recommendation for the developer's first step today (1-2 sentences)"
}

Rules:
- timeline should have 3-7 entries representing meaningful project milestones, ordered oldest to newest
- open_threads should have 1-5 entries for unresolved work visible in recent commits or branch names
- Be warm and human, not robotic — write like a knowledgeable colleague, not a commit log
- If the project has very few commits, still produce a meaningful brief from what's available
- Never invent facts not present in the context`, string(ctxJSON))
}
