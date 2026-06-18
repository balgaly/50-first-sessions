package main

import (
	"time"

	"github.com/balgaly/50-first-sessions/internal/collector"
	"github.com/balgaly/50-first-sessions/internal/synthesizer"
)

func demoContext() *collector.RepoContext {
	return &collector.RepoContext{
		Name:            "agents-hr",
		RemoteURL:       "https://github.com/snir-balgaly/agents-hr",
		Description:     "Sentry – AI code review agent. Tough on bugs, kind to developers.",
		TotalCommits:    13,
		PrimaryLanguage: "Python",
		DaysSinceLastCommit: 81,
		FirstCommit: collector.Commit{
			Author:  "Snir Balgaly",
			Date:    mustParse("2026-03-24"),
			Subject: "feat: initial project setup with config and secret manager",
		},
		LastCommit: collector.Commit{
			Author:  "Snir Balgaly",
			Date:    mustParse("2026-03-27"),
			Subject: "feat(scout): pipeline dashboard and Docker deployment config",
		},
		TopAuthors: []string{"Snir Balgaly"},
	}
}

func demoBrief() *synthesizer.Brief {
	return &synthesizer.Brief{
		ProjectIdentity: "Sentry is an AI-powered GitHub code review agent that automatically reviews pull requests with the personality of a seasoned senior engineer — brutally honest about bugs, empathetic about developer effort. It runs on GCP Cloud Run and hooks into GitHub's webhook API.",
		Timeline: []synthesizer.Chapter{
			{Date: "2026-03-24", Title: "Project born", Summary: "FastAPI scaffold, bearer auth, and secret manager wired up in a single afternoon."},
			{Date: "2026-03-24", Title: "Sentry gets a brain", Summary: "Claude integration shipped with the 'Sentry personality' — rule-based filtering on top of raw AI output."},
			{Date: "2026-03-24", Title: "Infrastructure landed", Summary: "Full Terraform IaC for GCP: Cloud Run, Secret Manager, IAM, and Artifact Registry provisioned."},
			{Date: "2026-03-25", Title: "Scout module began", Summary: "GitHub discovery engine added — finds builders, scores them, feeds a CRM-style pipeline."},
			{Date: "2026-03-27", Title: "Pipeline dashboard shipped", Summary: "Docker deployment config and full Scout pipeline with conversion metrics — the last commit."},
		},
		LastChapter: "The final sprint built out the 'Scout' growth module — an autonomous agent that discovers promising GitHub developers, scores their profiles, and tracks them through an outreach pipeline. Docker deployment config was the last thing committed. The core review agent was already working end-to-end.",
		OpenThreads: []synthesizer.Thread{
			{Title: "Scout endpoints untested", Detail: "Discovery and outreach API routes added but no integration tests written."},
			{Title: "Docker deployment status unknown", Detail: "Config present in repo; unclear if it was ever deployed to production."},
			{Title: "Webhook idempotency edge cases", Detail: "Background processor handles retries but replay behavior under load never verified."},
		},
		NextScene: "Run `docker compose up` to verify the Scout pipeline is functional locally, then write one integration test for the GitHub discovery endpoint — that's the most dangerous untested surface right now.",
	}
}

func mustParse(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}
