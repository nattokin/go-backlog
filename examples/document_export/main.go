// The document_export command saves the documents of a project as Markdown
// files, in directories that follow the document tree.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/nattokin/go-backlog"
)

func main() {
	baseURL := os.Getenv("BACKLOG_BASE_URL")
	if baseURL == "" {
		log.Fatalln("You need Backlog base url.")
	}
	apiKey := os.Getenv("BACKLOG_API_KEY")
	if apiKey == "" {
		log.Fatalln("You need Backlog API key.")
	}

	if len(os.Args) < 3 {
		log.Fatalln("Usage: go run . <PROJECT_KEY> <OUTPUT_DIR>")
	}
	projectKey := os.Args[1]
	outDir := os.Args[2]

	c, err := backlog.NewClient(baseURL, apiKey)
	if err != nil {
		log.Fatalln(err)
	}

	ctx := context.Background()

	// Document.Tree returns the titles and the hierarchy of the documents, but
	// not their content.
	tree, err := c.Document.Tree(ctx, projectKey)
	if err != nil {
		log.Fatalf("failed to fetch the document tree of %s: %v", projectKey, err)
	}

	// Export only the documents in use. The documents in the trash are under
	// tree.TrashTree.
	if tree.ActiveTree == nil {
		fmt.Println("0 document(s) exported")
		return
	}
	n, err := export(ctx, c, tree.ActiveTree.Children, outDir)
	if err != nil {
		log.Fatalln(err)
	}
	fmt.Printf("%d document(s) exported to %s\n", n, outDir)
}

// export saves the documents of nodes and their children under dir, and
// returns the number of documents saved.
//
// A document is saved as <title>.md, and its children are saved in a
// directory named <title> next to it.
func export(ctx context.Context, c *backlog.Client, nodes []*backlog.DocumentTreeNode, dir string) (int, error) {
	if len(nodes) == 0 {
		return 0, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, fmt.Errorf("failed to create directory: %w", err)
	}

	n := 0
	used := map[string]bool{}
	for _, node := range nodes {
		// Document.One returns the content, which the tree does not have.
		doc, err := c.Document.One(ctx, node.ID)
		if err != nil {
			return n, fmt.Errorf("failed to fetch document %s (%s): %w", node.ID, node.Name, err)
		}

		name := fileName(doc.Title, doc.ID, used)
		path := filepath.Join(dir, name+".md")
		if err := os.WriteFile(path, []byte(doc.Plain), 0o644); err != nil {
			return n, fmt.Errorf("failed to write %s: %w", path, err)
		}
		fmt.Println(path)
		n++

		m, err := export(ctx, c, node.Children, filepath.Join(dir, name))
		n += m
		if err != nil {
			return n, err
		}
	}
	return n, nil
}

// fileName returns a file name for a document from its title. Characters that
// cannot be used in file names are replaced with "_". When the title is empty,
// or the name is already used in the same directory, the document ID is used
// to tell the documents apart.
func fileName(title, id string, used map[string]bool) string {
	name := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, r) || r < ' ' {
			return '_'
		}
		return r
	}, strings.TrimSpace(title))

	switch {
	case name == "" || name == "." || name == "..":
		name = id
	case used[strings.ToLower(name)]:
		name = name + "_" + id
	}
	used[strings.ToLower(name)] = true
	return name
}
