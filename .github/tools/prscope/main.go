// Command prscope checks that a PR whose title type leaves the library
// unchanged (docs, test, ci and chore) changes only what that type allows.
//
// It compares the merge base of -base and -head with -head in the git
// repository in the current directory, and exits with status 1 when it finds
// a problem.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

func main() {
	title := flag.String("title", "", "title of the PR")
	base := flag.String("base", "", "commit of the base branch")
	head := flag.String("head", "", "commit of the PR")
	flag.Parse()

	code, err := run(os.Stdout, *title, *base, *head)
	if err != nil {
		fmt.Fprintln(os.Stderr, "prscope:", err)
		os.Exit(2)
	}
	os.Exit(code)
}

// run checks the PR and writes the result to w. It returns the exit status.
func run(w io.Writer, title, base, head string) (int, error) {
	typ, breaking, ok := parseTitle(title)
	if !ok {
		fmt.Fprintln(w, "The title has no type; the Check PR workflow reports it.")
		return 0, nil
	}
	if !checkedTypes[typ] {
		fmt.Fprintf(w, "%s is not checked.\n", typ)
		return 0, nil
	}

	changes, err := loadChanges(base, head)
	if err != nil {
		return 0, err
	}

	problems := check(typ, breaking, changes)
	if len(problems) == 0 {
		fmt.Fprintf(w, "All %d changed files are allowed for %s.\n", len(changes), typ)
		return 0, nil
	}
	for _, p := range problems {
		// Workflow command: shown as an annotation on the PR.
		fmt.Fprintf(w, "::error title=Change not allowed for %s::%s\n", typ, p)
	}
	fmt.Fprintf(w, "Change the type of the title, or move these changes to another PR.\n")
	return 1, nil
}

// loadChanges returns the files changed between the merge base of base and
// head, and head.
func loadChanges(base, head string) ([]change, error) {
	if base == "" || head == "" {
		return nil, errors.New("-base and -head are required")
	}
	out, err := git("merge-base", base, head)
	if err != nil {
		return nil, err
	}
	mergeBase := strings.TrimSpace(string(out))

	out, err = git("diff", "--name-only", "--no-renames", "-z", mergeBase, head)
	if err != nil {
		return nil, err
	}

	var changes []change
	for _, p := range strings.Split(string(out), "\x00") {
		if p == "" {
			continue
		}
		c := change{Path: p}
		if needsContents(p) {
			if c.Old, err = fileAt(mergeBase, p); err != nil {
				return nil, err
			}
			if c.New, err = fileAt(head, p); err != nil {
				return nil, err
			}
		}
		changes = append(changes, c)
	}
	return changes, nil
}

// fileAt returns the contents of path at commit rev, or nil if the file does
// not exist there.
func fileAt(rev, path string) ([]byte, error) {
	out, err := git("ls-tree", "-z", "--name-only", rev, "--", path)
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, nil
	}
	return git("cat-file", "blob", rev+":"+path)
}

func git(args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}
