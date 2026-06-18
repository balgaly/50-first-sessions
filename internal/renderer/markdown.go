package renderer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/balgaly/50-first-sessions/internal/collector"
	"github.com/balgaly/50-first-sessions/internal/synthesizer"
)

func SaveMarkdown(repoPath string, ctx *collector.RepoContext, brief *synthesizer.Brief) (string, error) {
	content := buildMarkdown(ctx, brief)
	outPath := filepath.Join(repoPath, "brief.md")
	if err := os.WriteFile(outPath, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("writing brief.md: %w", err)
	}
	return outPath, nil
}

func buildMarkdown(ctx *collector.RepoContext, brief *synthesizer.Brief) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("# 50 First Sessions — %s\n\n", ctx.Name))
	sb.WriteString(fmt.Sprintf("*Generated %s · %d commits · %d days since last touch*\n\n",
		time.Now().Format("2006-01-02"), ctx.TotalCommits, ctx.DaysSinceLastCommit))

	sb.WriteString("## The Story\n\n")
	sb.WriteString(brief.ProjectIdentity)
	sb.WriteString("\n\n")

	sb.WriteString("## Chapter Timeline\n\n")
	for _, ch := range brief.Timeline {
		sb.WriteString(fmt.Sprintf("- **%s** — %s: %s\n", ch.Date, ch.Title, ch.Summary))
	}
	sb.WriteString("\n")

	sb.WriteString("## Where You Left Off\n\n")
	sb.WriteString(brief.LastChapter)
	sb.WriteString("\n\n")

	if len(brief.OpenThreads) > 0 {
		sb.WriteString("## Open Threads\n\n")
		for _, t := range brief.OpenThreads {
			if t.Detail != "" {
				sb.WriteString(fmt.Sprintf("- **%s** — %s\n", t.Title, t.Detail))
			} else {
				sb.WriteString(fmt.Sprintf("- **%s**\n", t.Title))
			}
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Next Scene\n\n")
	sb.WriteString(brief.NextScene)
	sb.WriteString("\n\n")

	sb.WriteString("---\n*Made with [50 First Sessions](https://github.com/balgaly/50-first-sessions) — your project's morning video.*\n")

	return sb.String()
}

func ShareSnippet(ctx *collector.RepoContext, brief *synthesizer.Brief) string {
	return fmt.Sprintf(`Just ran "fifty" on %s and got this catch-up brief in seconds:

> %s

> Next: %s

Like the morning video in 50 First Dates — for your git repos. #50FirstSessions
github.com/balgaly/50-first-sessions`, ctx.Name, brief.ProjectIdentity, brief.NextScene)
}
