package main

import (
	"bytes"
	"go/scanner"
	"go/token"
	"path"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/mod/modfile"
)

// checkedTypes are the title types whose PRs must not change the library.
// cliff.toml leaves ci, chore and test out of the release notes, and docs
// lists no change in behavior.
var checkedTypes = map[string]bool{
	"docs":  true,
	"test":  true,
	"ci":    true,
	"chore": true,
}

var titlePattern = regexp.MustCompile(`^([a-z]+)(!?):`)

// parseTitle returns the type of a PR title and whether it has "!".
// ok is false when the title does not start with "<type>:" or "<type>!:".
func parseTitle(title string) (typ string, breaking, ok bool) {
	m := titlePattern.FindStringSubmatch(title)
	if m == nil {
		return "", false, false
	}
	return m[1], m[2] == "!", true
}

// change is one file changed by a PR. Old and New are the contents before and
// after the change, nil when the file does not exist on that side. They are
// loaded only for the files whose contents decide the result (.go files and
// go.mod).
type change struct {
	Path     string
	Old, New []byte
}

// needsContents reports whether the result for path depends on its contents.
func needsContents(p string) bool {
	return strings.HasSuffix(p, ".go") || p == "go.mod"
}

// check returns one message for each problem: "!" on a checked type, or a
// change outside what the type allows. It returns nil for types that are not
// checked.
func check(typ string, breaking bool, changes []change) []string {
	if !checkedTypes[typ] {
		return nil
	}

	var problems []string
	if breaking {
		problems = append(problems, typ+` must not have "!": a change that breaks users needs a type that appears in the release notes (feat, fix or refactor)`)
	}
	for _, c := range changes {
		if reason := disallowed(typ, c); reason != "" {
			problems = append(problems, c.Path+": "+reason)
		}
	}
	return problems
}

// disallowed returns why typ does not allow c, or "" if it does.
func disallowed(typ string, c change) string {
	p := c.Path
	if strings.HasSuffix(p, ".md") {
		return ""
	}

	switch typ {
	case "docs":
		base := path.Base(p)
		if (strings.HasPrefix(base, "example_") && strings.HasSuffix(base, "_test.go")) || base == "doc_test.go" || strings.HasPrefix(p, "examples/") {
			return ""
		}
		if strings.HasSuffix(p, ".go") {
			return goCommentsOnly(c)
		}
		return "docs allows only Markdown files, Go comments, examples and doc_test.go"

	case "test":
		if strings.HasSuffix(p, "_test.go") || strings.HasPrefix(p, "internal/testutil/") {
			return ""
		}
		if strings.HasSuffix(p, ".go") {
			return goCommentsOnly(c)
		}
		return "test allows only test files, internal/testutil and Go comments"

	case "ci":
		if strings.HasPrefix(p, ".github/") {
			return ""
		}
		return "ci allows only files under .github/"

	case "chore":
		switch {
		case strings.HasPrefix(p, ".github/"):
			return "files under .github/ belong to ci"
		case strings.HasSuffix(p, ".go"):
			return "chore does not allow Go files"
		case p == "go.mod":
			return goModRequiresOnly(c)
		}
		return ""
	}
	return ""
}

// goCommentsOnly returns "" when c changes only the comments of a Go file,
// and the reason otherwise.
func goCommentsOnly(c change) string {
	if c.Old == nil || c.New == nil {
		return "adds or deletes a Go file"
	}
	oldTokens, oldDirectives, err := scanGo(c.Old)
	if err != nil {
		return "cannot read the file before the change: " + err.Error()
	}
	newTokens, newDirectives, err := scanGo(c.New)
	if err != nil {
		return "cannot read the file after the change: " + err.Error()
	}
	if !slices.Equal(oldTokens, newTokens) {
		return "changes Go code, not only comments"
	}
	if !slices.Equal(oldDirectives, newDirectives) {
		return "changes a directive comment (such as //go:build)"
	}
	return ""
}

// scanGo returns the tokens of src without comments, and its directive
// comments, which change the build although they are comments.
//
// Comparing tokens, not the output of go/printer, keeps blank lines and other
// layout out of the comparison: removing a comment line inside a function
// would otherwise leave a blank line that the printer keeps.
func scanGo(src []byte) (tokens, directives []string, err error) {
	var errs scanner.ErrorList
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(src))

	var s scanner.Scanner
	s.Init(file, src, func(pos token.Position, msg string) { errs.Add(pos, msg) }, scanner.ScanComments)
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		switch tok {
		case token.COMMENT:
			if isDirective(lit) {
				directives = append(directives, lit)
			}
			continue
		case token.SEMICOLON:
			// An automatically inserted semicolon has the literal "\n".
			lit = ""
		}
		tokens = append(tokens, tok.String()+" "+lit)
	}
	if err := errs.Err(); err != nil {
		return nil, nil, err
	}
	return tokens, directives, nil
}

// isDirective reports whether the comment text is a directive that the Go
// toolchain reads.
func isDirective(comment string) bool {
	for _, prefix := range []string{"//go:", "// +build", "//line ", "/*line ", "//export "} {
		if strings.HasPrefix(comment, prefix) {
			return true
		}
	}
	return false
}

// goModRequiresOnly returns "" when c changes only the require directives of
// go.mod, and the reason otherwise.
func goModRequiresOnly(c change) string {
	if c.Old == nil || c.New == nil {
		return "adds or deletes go.mod"
	}
	before, err := withoutRequires(c.Old)
	if err != nil {
		return "cannot read go.mod before the change: " + err.Error()
	}
	after, err := withoutRequires(c.New)
	if err != nil {
		return "cannot read go.mod after the change: " + err.Error()
	}
	if !bytes.Equal(before, after) {
		return "chore allows only the require directives of go.mod; a change to go, toolchain, retract or others affects users (use feat to raise the minimum Go version)"
	}
	return ""
}

// withoutRequires returns go.mod formatted without its require directives.
func withoutRequires(data []byte) ([]byte, error) {
	f, err := modfile.Parse("go.mod", data, nil)
	if err != nil {
		return nil, err
	}
	for _, r := range append([]*modfile.Require(nil), f.Require...) {
		if err := f.DropRequire(r.Mod.Path); err != nil {
			return nil, err
		}
	}
	f.Cleanup()
	return f.Format()
}
