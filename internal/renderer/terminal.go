package renderer

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/balgaly/50-first-sessions/internal/collector"
	"github.com/balgaly/50-first-sessions/internal/synthesizer"
)

func Render(ctx *collector.RepoContext, brief *synthesizer.Brief) string {
	var sb strings.Builder

	// Header
	title := fmt.Sprintf("  50 FIRST SESSIONS  ·  %s  ", ctx.Name)
	sb.WriteString("\n")
	sb.WriteString(styleHeader.Render(title))
	sb.WriteString("\n")

	lang := ctx.PrimaryLanguage
	if lang == "" {
		lang = "unknown"
	}
	subtitle := fmt.Sprintf("  %d commits · %d days since last touch · %s",
		ctx.TotalCommits, ctx.DaysSinceLastCommit, lang)
	sb.WriteString(styleMeta.Render(subtitle))
	sb.WriteString("\n")

	// THE STORY
	sb.WriteString(renderSection("THE STORY", brief.ProjectIdentity, styleBody))

	// CHAPTER TIMELINE
	sb.WriteString("\n")
	sb.WriteString(styleSectionLabel.Render("CHAPTER TIMELINE"))
	sb.WriteString("\n")
	sb.WriteString(styleRule.Render(strings.Repeat("─", 50)))
	sb.WriteString("\n")
	for i, chapter := range brief.Timeline {
		var marker string
		if i == len(brief.Timeline)-1 {
			marker = "▶"
		} else {
			marker = "◦"
		}
		line := fmt.Sprintf("%s  %s  %s — %s", marker, chapter.Date, chapter.Title, chapter.Summary)
		sb.WriteString(styleTimeline.Render(line))
		sb.WriteString("\n")
	}

	// WHERE YOU LEFT OFF
	sb.WriteString(renderSection("WHERE YOU LEFT OFF", brief.LastChapter, styleBody))

	// OPEN THREADS
	if len(brief.OpenThreads) > 0 {
		sb.WriteString("\n")
		sb.WriteString(styleSectionLabel.Render("OPEN THREADS"))
		sb.WriteString("\n")
		sb.WriteString(styleRule.Render(strings.Repeat("─", 50)))
		sb.WriteString("\n")
		for _, thread := range brief.OpenThreads {
			line := "⚑  " + thread.Title
			if thread.Detail != "" {
				line += " — " + thread.Detail
			}
			sb.WriteString(styleThread.Render(line))
			sb.WriteString("\n")
		}
	}

	// NEXT SCENE
	sb.WriteString(renderSection("NEXT SCENE", brief.NextScene, styleNextScene))

	// Footer hints — rendered as one block to avoid per-line padding gaps
	hintBlock := "fifty --save     save brief.md to this directory\n" +
		"fifty --share    copy shareable snippet to clipboard\n" +
		"fifty --json     raw JSON output"
	sb.WriteString("\n")
	sb.WriteString(styleHint.Render(hintBlock))
	sb.WriteString("\n\n")

	return sb.String()
}

func renderSection(label, content string, style lipgloss.Style) string {
	var sb strings.Builder
	sb.WriteString("\n")
	sb.WriteString(styleSectionLabel.Render(label))
	sb.WriteString("\n")
	sb.WriteString(styleRule.Render(strings.Repeat("─", 50)))
	sb.WriteString("\n")
	sb.WriteString(style.Width(70).Render(content))
	sb.WriteString("\n")
	return sb.String()
}
