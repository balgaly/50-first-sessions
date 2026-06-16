package renderer

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/snir-balgaly/fifty/internal/collector"
	"github.com/snir-balgaly/fifty/internal/synthesizer"
)

func Render(ctx *collector.RepoContext, brief *synthesizer.Brief) string {
	var sb strings.Builder

	// Header
	title := fmt.Sprintf("  50 FIRST SESSIONS  ·  %s  ", ctx.Name)
	sb.WriteString("\n")
	sb.WriteString(styleHeader.Render(title))
	sb.WriteString("\n")

	subtitle := fmt.Sprintf("  %d commits · %d days since last touch · %s",
		ctx.TotalCommits, ctx.DaysSinceLastCommit, ctx.PrimaryLanguage)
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

	// Footer hints
	sb.WriteString("\n")
	hints := []string{
		"fifty --save     saves brief.md to this directory",
		"fifty --share    copy shareable snippet to clipboard",
		"fifty --json     raw JSON output",
	}
	for _, h := range hints {
		sb.WriteString(styleHint.Render("  " + h))
		sb.WriteString("\n")
	}
	sb.WriteString("\n")

	return sb.String()
}

func renderSection(label, content string, style lipgloss.Style) string {
	var sb strings.Builder
	sb.WriteString("\n")
	sb.WriteString(styleSectionLabel.Render(label))
	sb.WriteString("\n")
	sb.WriteString(styleRule.Render(strings.Repeat("─", 50)))
	sb.WriteString("\n")
	sb.WriteString(style.Render(wordWrap(content, 72)))
	sb.WriteString("\n")
	return sb.String()
}

func wordWrap(text string, width int) string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return ""
	}
	var lines []string
	line := words[0]
	for _, word := range words[1:] {
		if len(line)+1+len(word) > width {
			lines = append(lines, line)
			line = word
		} else {
			line += " " + word
		}
	}
	lines = append(lines, line)
	return strings.Join(lines, "\n  ")
}
