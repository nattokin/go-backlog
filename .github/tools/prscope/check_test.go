package main

import (
	"strings"
	"testing"
)

func TestParseTitle(t *testing.T) {
	cases := map[string]struct {
		title        string
		wantType     string
		wantBreaking bool
		wantOK       bool
	}{
		"type":     {title: "docs: fix a typo", wantType: "docs", wantOK: true},
		"breaking": {title: "chore!: drop something", wantType: "chore", wantBreaking: true, wantOK: true},
		"no type":  {title: "Fix a typo"},
		"scope":    {title: "fix(ci): something"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			typ, breaking, ok := parseTitle(tc.title)
			if typ != tc.wantType || breaking != tc.wantBreaking || ok != tc.wantOK {
				t.Errorf("parseTitle(%q) = %q, %v, %v; want %q, %v, %v", tc.title, typ, breaking, ok, tc.wantType, tc.wantBreaking, tc.wantOK)
			}
		})
	}
}

const goFile = `package backlog

// Get returns a thing.
func Get() int {
	a := 1
	b := 2
	return a + b
}
`

func modified(p, before, after string) change {
	return change{Path: p, Old: []byte(before), New: []byte(after)}
}

func TestCheck(t *testing.T) {
	commentOnly := modified("issue.go", goFile, strings.Replace(goFile, "// Get returns a thing.", "// Get returns a thing.\n//\n// It accepts no options.", 1))
	codeChange := modified("issue.go", goFile, strings.Replace(goFile, "b := 2", "b := 3", 1))
	goMod := "module github.com/nattokin/go-backlog\n\ngo 1.26\n\nrequire github.com/stretchr/testify v1.11.1\n"

	cases := map[string]struct {
		typ      string
		breaking bool
		changes  []change
		want     []string // substrings of the problems, in order
	}{
		"feat is not checked": {
			typ:      "feat",
			breaking: true,
			changes:  []change{codeChange},
		},

		"docs: markdown, comments, examples, the examples directory and doc_test.go": {
			typ: "docs",
			changes: []change{
				{Path: "README.md"},
				{Path: ".github/PULL_REQUEST_TEMPLATE.md"},
				commentOnly,
				{Path: "example_issue_test.go"},
				{Path: "examples/issue_export/main.go", New: []byte(goFile)},
				{Path: "doc_test.go"},
			},
		},
		"docs: code": {
			typ:     "docs",
			changes: []change{codeChange},
			want:    []string{"issue.go: changes Go code"},
		},
		"docs: new Go file": {
			typ:     "docs",
			changes: []change{{Path: "info.go", New: []byte(goFile)}},
			want:    []string{"info.go: adds or deletes a Go file"},
		},
		"docs: other files": {
			typ:     "docs",
			changes: []change{{Path: "cliff.toml"}, {Path: ".github/workflows/test.yml"}},
			want:    []string{"cliff.toml: docs allows only", ".github/workflows/test.yml: docs allows only"},
		},
		"docs: breaking": {
			typ:      "docs",
			breaking: true,
			changes:  []change{{Path: "README.md"}},
			want:     []string{`docs must not have "!"`},
		},

		"test: tests, testutil and comments": {
			typ: "test",
			changes: []change{
				{Path: "issue_test.go"},
				{Path: "internal/testutil/mock/doer.go"},
				commentOnly,
				{Path: "CONTRIBUTING.md"},
			},
		},
		"test: code and other files": {
			typ:     "test",
			changes: []change{codeChange, {Path: "go.sum"}},
			want:    []string{"issue.go: changes Go code", "go.sum: test allows only"},
		},

		"ci: .github and markdown": {
			typ:     "ci",
			changes: []change{{Path: ".github/workflows/test.yml"}, {Path: ".github/tools/prscope/main.go"}, {Path: "CONTRIBUTING.md"}},
		},
		"ci: outside .github": {
			typ:     "ci",
			changes: []change{commentOnly, {Path: "go.mod"}},
			want:    []string{"issue.go: ci allows only", "go.mod: ci allows only"},
		},
		"ci: breaking": {
			typ:      "ci",
			breaking: true,
			want:     []string{`ci must not have "!"`},
		},

		"chore: configuration and requires": {
			typ: "chore",
			changes: []change{
				{Path: ".golangci.yml"},
				{Path: "go.sum"},
				modified("go.mod", goMod, strings.Replace(goMod, "v1.11.1", "v1.12.1", 1)),
			},
		},
		"chore: Go files and .github": {
			typ:     "chore",
			changes: []change{commentOnly, {Path: ".github/dependabot.yml"}},
			want:    []string{"issue.go: chore does not allow Go files", ".github/dependabot.yml: files under .github/ belong to ci"},
		},
		"chore: go directive": {
			typ:     "chore",
			changes: []change{modified("go.mod", goMod, strings.Replace(goMod, "go 1.26", "go 1.27", 1))},
			want:    []string{"go.mod: chore allows only the require directives"},
		},
		"chore: retract": {
			typ:     "chore",
			changes: []change{modified("go.mod", goMod, goMod+"\nretract v0.1.0\n")},
			want:    []string{"go.mod: chore allows only the require directives"},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := check(tc.typ, tc.breaking, tc.changes)
			if len(got) != len(tc.want) {
				t.Fatalf("check() = %q; want %d problems containing %q", got, len(tc.want), tc.want)
			}
			for i := range got {
				if !strings.Contains(got[i], tc.want[i]) {
					t.Errorf("problem %d = %q; want it to contain %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestGoCommentsOnly(t *testing.T) {
	cases := map[string]struct {
		before, after string
		want          string // substring of the reason; "" means allowed
	}{
		"doc comment": {
			before: goFile,
			after:  strings.Replace(goFile, "returns a thing", "returns the thing", 1),
		},
		"comment line inside a function": {
			before: goFile,
			after:  strings.Replace(goFile, "\tb := 2", "\t// b is two.\n\tb := 2", 1),
		},
		"block comment": {
			before: goFile,
			after:  strings.Replace(goFile, "return a + b", "return a /* first */ + b", 1),
		},
		"blank lines": {
			before: goFile,
			after:  strings.Replace(goFile, "\tb := 2", "\n\tb := 2", 1),
		},
		"code": {
			before: goFile,
			after:  strings.Replace(goFile, "return a + b", "return a - b", 1),
			want:   "changes Go code",
		},
		"string literal": {
			before: "package p\n\nconst s = \"a\"\n",
			after:  "package p\n\nconst s = \"b\"\n",
			want:   "changes Go code",
		},
		"build constraint": {
			before: "//go:build linux\n\npackage p\n",
			after:  "//go:build darwin\n\npackage p\n",
			want:   "changes a directive comment",
		},
		"new directive": {
			before: goFile,
			after:  strings.Replace(goFile, "// Get returns a thing.", "// Get returns a thing.\n//\n//go:noinline", 1),
			want:   "changes a directive comment",
		},
		"invalid before": {
			before: "package p\n\nconst s = \"a\n",
			after:  goFile,
			want:   "cannot read the file before the change",
		},
		"invalid after": {
			before: goFile,
			after:  "package p\n\nconst s = \"a\n",
			want:   "cannot read the file after the change",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := goCommentsOnly(modified("p.go", tc.before, tc.after))
			if tc.want == "" {
				if got != "" {
					t.Errorf("goCommentsOnly() = %q; want allowed", got)
				}
				return
			}
			if !strings.Contains(got, tc.want) {
				t.Errorf("goCommentsOnly() = %q; want it to contain %q", got, tc.want)
			}
		})
	}

	if got := goCommentsOnly(change{Path: "p.go", Old: []byte(goFile)}); !strings.Contains(got, "adds or deletes") {
		t.Errorf("goCommentsOnly() for a deleted file = %q", got)
	}
}

func TestGoModRequiresOnly(t *testing.T) {
	const goMod = `module github.com/nattokin/go-backlog

go 1.26

require github.com/stretchr/testify v1.11.1

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

retract v0.25.6 // Contains breaking changes.
`

	cases := map[string]struct {
		before, after string
		want          string
	}{
		"require version": {
			before: goMod,
			after:  strings.Replace(goMod, "v1.11.1", "v1.12.1", 1),
		},
		"indirect require removed": {
			before: goMod,
			after:  strings.Replace(goMod, "\tgopkg.in/yaml.v3 v3.0.1 // indirect\n", "", 1),
		},
		"indirect require added": {
			before: goMod,
			after:  strings.Replace(goMod, "\tgopkg.in/yaml.v3 v3.0.1 // indirect\n", "\tgopkg.in/yaml.v3 v3.0.1 // indirect\n\tgo.yaml.in/yaml/v3 v3.0.4 // indirect\n", 1),
		},
		"go directive": {
			before: goMod,
			after:  strings.Replace(goMod, "go 1.26", "go 1.27", 1),
			want:   "chore allows only the require directives",
		},
		"toolchain": {
			before: goMod,
			after:  strings.Replace(goMod, "go 1.26\n", "go 1.26\n\ntoolchain go1.27.0\n", 1),
			want:   "chore allows only the require directives",
		},
		"retract comment": {
			before: goMod,
			after:  strings.Replace(goMod, "Contains breaking changes.", "Use v0.26.0.", 1),
			want:   "chore allows only the require directives",
		},
		"replace": {
			before: goMod,
			after:  goMod + "\nreplace github.com/stretchr/testify => ../testify\n",
			want:   "chore allows only the require directives",
		},
		"invalid before": {
			before: "module",
			after:  goMod,
			want:   "cannot read go.mod before the change",
		},
		"invalid after": {
			before: goMod,
			after:  "module",
			want:   "cannot read go.mod after the change",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := goModRequiresOnly(modified("go.mod", tc.before, tc.after))
			if tc.want == "" {
				if got != "" {
					t.Errorf("goModRequiresOnly() = %q; want allowed", got)
				}
				return
			}
			if !strings.Contains(got, tc.want) {
				t.Errorf("goModRequiresOnly() = %q; want it to contain %q", got, tc.want)
			}
		})
	}

	if got := goModRequiresOnly(change{Path: "go.mod", New: []byte(goMod)}); !strings.Contains(got, "adds or deletes go.mod") {
		t.Errorf("goModRequiresOnly() for a new go.mod = %q", got)
	}
}
