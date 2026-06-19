package collector

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestNULSeparator(t *testing.T) {
	// Pipe characters in commit subjects or author names used to corrupt field parsing.
	// NUL separator fix should handle this correctly.
	dir := t.TempDir()
	mustRun(t, dir, "git", "init")
	mustRun(t, dir, "git", "config", "user.email", "test@example.com")
	mustRun(t, dir, "git", "config", "user.name", "Test|Author")
	writeFile(t, filepath.Join(dir, "README.md"), "hello")
	mustRun(t, dir, "git", "add", ".")
	mustRun(t, dir, "git", "commit", "-m", "feat: add pipe|support")

	commits, err := loadCommits(dir, 0)
	if err != nil {
		t.Fatalf("loadCommits: %v", err)
	}
	if len(commits) != 1 {
		t.Fatalf("expected 1 commit, got %d", len(commits))
	}
	c := commits[0]
	if c.Author != "Test|Author" {
		t.Errorf("author = %q, want %q", c.Author, "Test|Author")
	}
	if c.Subject != "feat: add pipe|support" {
		t.Errorf("subject = %q, want %q", c.Subject, "feat: add pipe|support")
	}
	// date should not be epoch (1970) — it should be recent
	if c.Date.Year() < 2020 {
		t.Errorf("date = %v, looks like epoch (parse failed)", c.Date)
	}
}

func TestValidateGitRepo(t *testing.T) {
	t.Run("non-repo path returns error", func(t *testing.T) {
		dir := t.TempDir()
		err := validateGitRepo(dir)
		if err == nil {
			t.Error("expected error for non-repo path, got nil")
		}
	})

	t.Run("valid git repo returns nil", func(t *testing.T) {
		dir := t.TempDir()
		mustRun(t, dir, "git", "init")
		err := validateGitRepo(dir)
		if err != nil {
			t.Errorf("expected nil for valid repo, got: %v", err)
		}
	})

	t.Run("nonexistent path returns error", func(t *testing.T) {
		err := validateGitRepo("/nonexistent/path/that/does/not/exist")
		if err == nil {
			t.Error("expected error for nonexistent path, got nil")
		}
	})
}

func TestDetectLanguage(t *testing.T) {
	dir := t.TempDir()

	// create more .go files than .py files
	writeFile(t, filepath.Join(dir, "main.go"), "package main")
	writeFile(t, filepath.Join(dir, "util.go"), "package main")
	writeFile(t, filepath.Join(dir, "types.go"), "package main")
	writeFile(t, filepath.Join(dir, "script.py"), "print('hi')")

	lang := detectLanguage(dir)
	if lang != "Go" {
		t.Errorf("detectLanguage = %q, want %q", lang, "Go")
	}
}

func TestDetectLanguageEmpty(t *testing.T) {
	dir := t.TempDir()
	lang := detectLanguage(dir)
	// empty dir should return "" without panicking
	if lang != "" {
		t.Errorf("detectLanguage on empty dir = %q, want %q", lang, "")
	}
}

// helpers

func mustRun(t *testing.T, dir string, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("command %s %v failed: %v\n%s", name, args, err, out)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("writeFile %s: %v", path, err)
	}
}

