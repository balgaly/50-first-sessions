package collector

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

func Collect(repoPath string, sincedays int) (*RepoContext, error) {
	if _, err := exec.LookPath("git"); err != nil {
		return nil, fmt.Errorf("git is not installed or not in PATH")
	}
	if err := validateGitRepo(repoPath); err != nil {
		return nil, err
	}

	ctx := &RepoContext{}
	ctx.Name = detectName(repoPath)
	ctx.RemoteURL = gitOutput(repoPath, "remote", "get-url", "origin")
	ctx.Description = detectDescription(repoPath)

	allCommits, err := loadCommits(repoPath, sincedays)
	if err != nil {
		return nil, fmt.Errorf("reading commits: %w", err)
	}
	if len(allCommits) == 0 {
		return nil, fmt.Errorf("no commits found in repository")
	}

	ctx.TotalCommits = len(allCommits)
	ctx.FirstCommit = allCommits[len(allCommits)-1]
	ctx.LastCommit = allCommits[0]
	ctx.DaysSinceLastCommit = int(math.Round(time.Since(ctx.LastCommit.Date).Hours() / 24))

	if len(allCommits) > 50 {
		ctx.RecentCommits = allCommits[:50]
	} else {
		ctx.RecentCommits = allCommits
	}

	ctx.TopAuthors = topAuthors(allCommits)
	ctx.Tags = loadTags(repoPath)
	ctx.Branches = loadBranches(repoPath)
	ctx.PrimaryLanguage = detectLanguage(repoPath)

	return ctx, nil
}

func validateGitRepo(path string) error {
	_, err := os.Stat(filepath.Join(path, ".git"))
	if err == nil {
		return nil // .git exists and is accessible
	}
	if !os.IsNotExist(err) {
		return fmt.Errorf("cannot access repository: %w", err)
	}
	// also check if we're inside a git worktree
	out := gitOutput(path, "rev-parse", "--git-dir")
	if out == "" {
		return fmt.Errorf("not a git repository: %s", path)
	}
	return nil
}

func gitOutput(repoPath string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func detectName(repoPath string) string {
	// try git remote name
	remote := gitOutput(repoPath, "remote", "get-url", "origin")
	if remote != "" {
		parts := strings.Split(strings.TrimSuffix(remote, ".git"), "/")
		if len(parts) > 0 {
			name := parts[len(parts)-1]
			if name != "" {
				return name
			}
		}
	}
	return filepath.Base(repoPath)
}

func detectDescription(repoPath string) string {
	// try package.json
	if data, err := os.ReadFile(filepath.Join(repoPath, "package.json")); err == nil {
		var pkg struct {
			Description string `json:"description"`
		}
		if json.Unmarshal(data, &pkg) == nil && pkg.Description != "" {
			return pkg.Description
		}
	}
	// try pyproject.toml (simple grep)
	if data, err := os.ReadFile(filepath.Join(repoPath, "pyproject.toml")); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "description") {
				parts := strings.SplitN(line, "=", 2)
				if len(parts) == 2 {
					return strings.Trim(strings.TrimSpace(parts[1]), `"'`)
				}
			}
		}
	}
	return ""
}

func loadCommits(repoPath string, sincedays int) ([]Commit, error) {
	// NUL-separated fields: hash, shorthash, author, email, unix timestamp, subject
	// NUL cannot appear in any of these fields, unlike "|" which can appear in author names.
	format := "%H%x00%h%x00%an%x00%ae%x00%ct%x00%s"
	args := []string{"log", "--format=" + format}
	if sincedays > 0 {
		args = append(args, fmt.Sprintf("--since=%d days ago", sincedays))
	}

	cmd := exec.Command("git", args...)
	cmd.Dir = repoPath
	out, err := cmd.Output()
	if err != nil {
		// surface git's stderr for actionable error messages (e.g. empty repo)
		if exitErr, ok := err.(*exec.ExitError); ok && len(exitErr.Stderr) > 0 {
			return nil, fmt.Errorf("%s", strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, err
	}

	var commits []Commit
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\x00", 6)
		if len(parts) < 6 {
			continue
		}
		ts, _ := strconv.ParseInt(parts[4], 10, 64)
		commits = append(commits, Commit{
			Hash:      parts[0],
			ShortHash: parts[1],
			Author:    parts[2],
			Email:     parts[3],
			Date:      time.Unix(ts, 0),
			Subject:   parts[5],
		})
	}
	return commits, nil
}

func topAuthors(commits []Commit) []string {
	counts := map[string]int{}
	for _, c := range commits {
		counts[c.Author]++
	}
	type pair struct {
		name  string
		count int
	}
	var pairs []pair
	for k, v := range counts {
		pairs = append(pairs, pair{k, v})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].count > pairs[j].count })
	authors := make([]string, 0, min(5, len(pairs)))
	for i := 0; i < min(5, len(pairs)); i++ {
		authors = append(authors, pairs[i].name)
	}
	return authors
}

func loadTags(repoPath string) []Tag {
	// get tags sorted by date descending
	out := gitOutput(repoPath, "tag", "--sort=-creatordate", "--format=%(refname:short)|%(creatordate:unix)|%(subject)")
	if out == "" {
		return nil
	}
	var tags []Tag
	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 3)
		if len(parts) < 2 {
			continue
		}
		ts, _ := strconv.ParseInt(parts[1], 10, 64)
		t := Tag{Name: parts[0], Date: time.Unix(ts, 0)}
		if len(parts) == 3 {
			t.Subject = parts[2]
		}
		tags = append(tags, t)
		if len(tags) >= 20 {
			break
		}
	}
	return tags
}

func loadBranches(repoPath string) []Branch {
	out := gitOutput(repoPath, "branch", "--format=%(refname:short)|%(committerdate:unix)")
	if out == "" {
		return nil
	}
	var branches []Branch
	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 2)
		name := parts[0]
		if name == "HEAD" {
			continue
		}
		var ts int64
		if len(parts) == 2 {
			ts, _ = strconv.ParseInt(parts[1], 10, 64)
		}
		branches = append(branches, Branch{
			Name:       name,
			LastCommit: time.Unix(ts, 0),
		})
		if len(branches) >= 10 {
			break
		}
	}
	return branches
}

func detectLanguage(repoPath string) string {
	// count file extensions
	counts := map[string]int{}
	entries, err := os.ReadDir(repoPath)
	if err != nil {
		return ""
	}
	// quick top-level scan + one level deep
	var scan func(string, int)
	scan = func(dir string, depth int) {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".") {
				continue
			}
			if e.IsDir() && depth < 2 {
				scan(filepath.Join(dir, e.Name()), depth+1)
				continue
			}
			ext := strings.ToLower(filepath.Ext(e.Name()))
			if ext != "" {
				counts[ext]++
			}
		}
	}
	_ = entries
	scan(repoPath, 0)

	langMap := map[string]string{
		".go":   "Go",
		".ts":   "TypeScript",
		".tsx":  "TypeScript",
		".js":   "JavaScript",
		".jsx":  "JavaScript",
		".py":   "Python",
		".rs":   "Rust",
		".java": "Java",
		".rb":   "Ruby",
		".cs":   "C#",
		".cpp":  "C++",
		".c":    "C",
		".zig":  "Zig",
		".ex":   "Elixir",
		".exs":  "Elixir",
	}

	best, bestCount := "", 0
	for ext, lang := range langMap {
		if counts[ext] > bestCount {
			best = lang
			bestCount = counts[ext]
		}
	}
	return best
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
