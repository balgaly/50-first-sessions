package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/balgaly/50-first-sessions/internal/collector"
	"github.com/balgaly/50-first-sessions/internal/renderer"
	"github.com/balgaly/50-first-sessions/internal/synthesizer"
	"github.com/spf13/cobra"
	"golang.design/x/clipboard"
)

var version = "dev"

func main() {
	cmd := rootCmd()
	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	var (
		flagModel       string
		flagProvider    string
		flagSave        bool
		flagNoColor     bool
		flagJSON        bool
		flagSince       int
		flagCollectOnly bool
		flagDemo        bool
		flagShare       bool
	)

	cmd := &cobra.Command{
		Use:   "fifty",
		Short: "Your project's morning video — a beautiful AI catch-up brief for any git repo",
		Long: `50 First Sessions reads your git history and generates a narrative catch-up brief.
Like the morning video in 50 First Dates — for developers returning to a project.`,
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if flagDemo {
				ctx := demoContext()
				brief := demoBrief()
				fmt.Print(renderer.Render(ctx, brief))
				return nil
			}

			repoPath, err := getRepoPath(args)
			if err != nil {
				return err
			}

			// Step 1: collect
			fmt.Fprintf(os.Stderr, "  Collecting repository history...\n")
			ctx, err := collector.Collect(repoPath, flagSince)
			if err != nil {
				return fmt.Errorf("collection failed: %w", err)
			}

			if flagCollectOnly {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(ctx)
			}

			// Step 2: synthesize
			cfg := synthesizer.DefaultConfig()
			if flagModel != "" {
				cfg.Model = flagModel
			}
			if flagProvider != "" {
				cfg.Provider = flagProvider
			}
			// support OPENAI_API_KEY as fallback
			if cfg.APIKey == "" && flagProvider == "openai" {
				cfg.APIKey = os.Getenv("OPENAI_API_KEY")
			}

			fmt.Fprintf(os.Stderr, "  Generating brief with %s/%s...\n", cfg.Provider, cfg.Model)
			brief, err := synthesizer.Synthesize(ctx, cfg)
			if err != nil {
				var noKey *synthesizer.NoAPIKeyError
				if errors.As(err, &noKey) {
					printOnboarding(cfg.Provider)
					os.Exit(1)
				}
				return fmt.Errorf("synthesis failed: %w", err)
			}

			// Step 3: render
			if flagJSON {
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(brief)
			}

			if !flagNoColor {
				fmt.Print(renderer.Render(ctx, brief))
			} else {
				printPlainText(ctx, brief)
			}

			// Step 4: save brief.md
			if flagSave {
				path, err := renderer.SaveMarkdown(repoPath, ctx, brief)
				if err != nil {
					fmt.Fprintf(os.Stderr, "  Warning: could not save brief.md: %v\n", err)
				} else {
					fmt.Fprintf(os.Stderr, "  Saved → %s\n", path)
				}
			}

			// Step 5: copy share snippet to clipboard
			if flagShare {
				if err := clipboard.Init(); err == nil {
					snippet := renderer.ShareSnippet(ctx, brief)
					clipboard.Write(clipboard.FmtText, []byte(snippet))
					fmt.Fprintf(os.Stderr, "  Copied to clipboard. Paste on Twitter/X with #50FirstSessions\n")
				} else {
					fmt.Fprintf(os.Stderr, "  Warning: clipboard not available: %v\n", err)
				}
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&flagModel, "model", "", "LLM model override (default: claude-haiku-4-5-20251001)")
	cmd.Flags().StringVar(&flagProvider, "provider", "", "LLM provider: anthropic|bedrock|openai (auto-detected)")
	cmd.Flags().BoolVar(&flagSave, "save", true, "Save brief.md to repo root")
	cmd.Flags().BoolVar(&flagNoColor, "no-color", false, "Plain text output")
	cmd.Flags().BoolVar(&flagJSON, "json", false, "Output raw JSON (Brief struct)")
	cmd.Flags().IntVar(&flagSince, "since", 0, "Limit history to N most recent days (0 = all time)")
	cmd.Flags().BoolVar(&flagCollectOnly, "collect-only", false, "Output collected repo context JSON and exit")
	cmd.Flags().BoolVar(&flagDemo, "demo", false, "Show a sample brief (no API key or repo required)")
	cmd.Flags().BoolVar(&flagShare, "share", false, "Copy shareable Twitter/X snippet to clipboard")

	return cmd
}

func getRepoPath(args []string) (string, error) {
	if len(args) > 0 {
		return args[0], nil
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("cannot determine working directory: %w", err)
	}
	return wd, nil
}

func printPlainText(ctx *collector.RepoContext, brief *synthesizer.Brief) {
	fmt.Printf("50 FIRST SESSIONS — %s\n", ctx.Name)
	fmt.Printf("%d commits · %d days since last touch\n\n", ctx.TotalCommits, ctx.DaysSinceLastCommit)
	fmt.Printf("THE STORY\n%s\n\n", brief.ProjectIdentity)
	fmt.Printf("TIMELINE\n")
	for _, ch := range brief.Timeline {
		fmt.Printf("  %s  %s — %s\n", ch.Date, ch.Title, ch.Summary)
	}
	fmt.Printf("\nWHERE YOU LEFT OFF\n%s\n\n", brief.LastChapter)
	if len(brief.OpenThreads) > 0 {
		fmt.Printf("OPEN THREADS\n")
		for _, t := range brief.OpenThreads {
			fmt.Printf("  ⚑ %s — %s\n", t.Title, t.Detail)
		}
	}
	fmt.Printf("\nNEXT SCENE\n%s\n", brief.NextScene)
}
