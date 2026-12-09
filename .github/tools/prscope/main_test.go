package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// newRepo creates a git repository in a temporary directory, changes the
// current directory to it, and commits the files of base on main. It returns
// the base commit.
func newRepo(t *testing.T, base map[string]string) string {
	t.Helper()
	t.Chdir(t.TempDir())
	runGit(t, "init", "-q", "-b", "main")
	runGit(t, "config", "user.name", "test")
	runGit(t, "config", "user.email", "test@example.com")
	runGit(t, "config", "commit.gpgsign", "false")
	return commit(t, base, "base")
}

// commit writes files (an empty content deletes the file) and commits them.
func commit(t *testing.T, files map[string]string, msg string) string {
	t.Helper()
	for p, content := range files {
		if content == "" {
			runGit(t, "rm", "-q", p)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		runGit(t, "add", p)
	}
	runGit(t, "commit", "-q", "-m", msg)
	return strings.TrimSpace(runGit(t, "rev-parse", "HEAD"))
}

func runGit(t *testing.T, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", args...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, out)
	}
	return string(out)
}

func TestRun(t *testing.T) {
	base := newRepo(t, map[string]string{
		"issue.go":  goFile,
		"README.md": "# go-backlog\n",
		"old.go":    "package backlog\n",
	})
	// A commit on main after the PR branched off must not count as a change
	// of the PR.
	runGit(t, "checkout", "-q", "-b", "pr")
	runGit(t, "checkout", "-q", "main")
	mainHead := commit(t, map[string]string{"main.go": "package backlog\n"}, "main")
	runGit(t, "checkout", "-q", "pr")

	docsHead := commit(t, map[string]string{
		"issue.go":  strings.Replace(goFile, "returns a thing", "returns the thing", 1),
		"README.md": "# go-backlog\n\nA client.\n",
	}, "docs")

	cases := map[string]struct {
		title    string
		head     string
		wantCode int
		wantOut  []string
	}{
		"allowed": {
			title:   "docs: describe Get",
			head:    docsHead,
			wantOut: []string{"All 2 changed files are allowed for docs."},
		},
		"not checked": {
			title:   "feat: add Get",
			head:    docsHead,
			wantOut: []string{"feat is not checked."},
		},
		"no type": {
			title:   "Describe Get",
			head:    docsHead,
			wantOut: []string{"The title has no type"},
		},
		"not allowed": {
			title:    "ci!: describe Get",
			head:     docsHead,
			wantCode: 1,
			wantOut: []string{
				`::error title=Change not allowed for ci::ci must not have "!"`,
				"::error title=Change not allowed for ci::issue.go: ci allows only files under .github/",
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var out strings.Builder
			code, err := run(&out, tc.title, mainHead, tc.head)
			if err != nil {
				t.Fatal(err)
			}
			if code != tc.wantCode {
				t.Errorf("code = %d; want %d", code, tc.wantCode)
			}
			for _, want := range tc.wantOut {
				if !strings.Contains(out.String(), want) {
					t.Errorf("output %q does not contain %q", out.String(), want)
				}
			}
		})
	}

	t.Run("added and deleted files", func(t *testing.T) {
		head := commit(t, map[string]string{"new.go": "package backlog\n", "old.go": ""}, "files")
		changes, err := loadChanges(base, head)
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]change{}
		for _, c := range changes {
			got[c.Path] = c
		}
		if c := got["new.go"]; c.Old != nil || c.New == nil {
			t.Errorf("new.go: Old = %q, New = %q; want only New", c.Old, c.New)
		}
		if c := got["old.go"]; c.Old == nil || c.New != nil {
			t.Errorf("old.go: Old = %q, New = %q; want only Old", c.Old, c.New)
		}
		if c := got["README.md"]; c.Old != nil || c.New != nil {
			t.Errorf("README.md: contents loaded; want none")
		}
	})

	t.Run("errors", func(t *testing.T) {
		if _, err := run(&strings.Builder{}, "docs: x", "", docsHead); err == nil {
			t.Error("run() with no base: want an error")
		}
		if _, err := run(&strings.Builder{}, "docs: x", "unknown", docsHead); err == nil {
			t.Error("run() with an unknown base: want an error")
		}
	})
}
