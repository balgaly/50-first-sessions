package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	obHeader = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#F9FAFB")).
			Background(lipgloss.Color("#6366F1")).
			Padding(0, 2)

	obBody = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F9FAFB")).
		MarginLeft(2)

	obCode = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#F59E0B")).
		MarginLeft(4)

	obMuted = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6B7280")).
		MarginLeft(2)
)

func printOnboarding(provider string) {
	fmt.Println()
	fmt.Println(obHeader.Render("  50 FIRST SESSIONS — SETUP REQUIRED  "))
	fmt.Println()
	fmt.Println(obBody.Render("No API key found. To generate your first brief, set up a provider:"))
	fmt.Println()

	fmt.Println(obBody.Render("Option 1 — Anthropic (Claude) — Recommended"))
	fmt.Println(obCode.Render("export ANTHROPIC_API_KEY=sk-ant-..."))
	fmt.Println(obMuted.Render("  Get a key at console.anthropic.com · ~$0.006 per brief"))
	fmt.Println()

	fmt.Println(obBody.Render("Option 2 — OpenAI"))
	fmt.Println(obCode.Render("export OPENAI_API_KEY=sk-..."))
	fmt.Println(obCode.Render("fifty --provider openai --model gpt-4o-mini"))
	fmt.Println()

	fmt.Println(obMuted.Render(strings.Repeat("─", 50)))
	fmt.Println(obMuted.Render("Then run `fifty` again in any git repo."))
	fmt.Println()
}
