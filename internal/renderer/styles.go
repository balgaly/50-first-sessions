package renderer

import "github.com/charmbracelet/lipgloss"

var (
	colorIndigo  = lipgloss.Color("#6366F1")
	colorAmber   = lipgloss.Color("#F59E0B")
	colorGreen   = lipgloss.Color("#10B981")
	colorRed     = lipgloss.Color("#EF4444")
	colorMuted   = lipgloss.Color("#6B7280")
	colorWhite   = lipgloss.Color("#F9FAFB")
	colorBg      = lipgloss.Color("#1E1E2E")

	styleHeader = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorWhite).
			Background(colorIndigo).
			Padding(0, 2)

	styleSectionLabel = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorIndigo).
				MarginTop(1)

	styleRule = lipgloss.NewStyle().
			Foreground(colorMuted)

	styleBody = lipgloss.NewStyle().
			Foreground(colorWhite).
			MarginLeft(2)

	styleTimeline = lipgloss.NewStyle().
			Foreground(colorAmber).
			MarginLeft(2)

	styleNextScene = lipgloss.NewStyle().
			Foreground(colorGreen).
			Bold(true).
			MarginLeft(2)

	styleThread = lipgloss.NewStyle().
			Foreground(colorRed).
			MarginLeft(2)

	styleMeta = lipgloss.NewStyle().
			Foreground(colorMuted).
			Italic(true).
			MarginLeft(2)

	styleHint = lipgloss.NewStyle().
			Foreground(colorMuted).
			MarginTop(1).
			MarginLeft(2)
)
