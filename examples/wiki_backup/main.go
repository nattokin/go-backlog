// The wiki_backup command backs up all wiki pages in a project to local Markdown files,
// including attachments and version history.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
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

	flag.Parse()
	args := flag.Args()
	if len(args) < 2 {
		log.Fatalln("Usage: go run . <PROJECT_KEY> <OUTPUT_DIR>")
	}
	projectKey := args[0]
	outDir := args[1]

	if err := os.MkdirAll(outDir, 0755); err != nil {
		log.Fatalf("failed to create output directory: %v", err)
	}

	c, err := backlog.NewClient(baseURL, apiKey)
	if err != nil {
		log.Fatalln(err)
	}

	ctx := context.Background()

	wikis, err := c.Wiki.List(ctx, projectKey)
	if err != nil {
		log.Fatalf("failed to fetch wiki list: %v", err)
	}
	fmt.Printf("%d wiki page(s) found in %s\n", len(wikis), projectKey)

	used := map[string]bool{}
	for _, w := range wikis {
		// Fetch full content.
		page, err := c.Wiki.One(ctx, w.ID)
		if err != nil {
			log.Printf("warning: failed to fetch wiki %d (%s): %v", w.ID, w.Name, err)
			continue
		}

		// Save page content as Markdown.
		mdPath := filepath.Join(outDir, uniqueFilename(page.Name, w.ID, used)+".md")
		if err := os.WriteFile(mdPath, []byte(page.Content), 0644); err != nil {
			log.Printf("warning: failed to write %s: %v", mdPath, err)
		}

		// Fetch and save version history.
		histories, err := listHistory(ctx, c, w.ID)
		if err != nil {
			log.Printf("warning: failed to fetch history for wiki %d: %v", w.ID, err)
		}
		if len(histories) > 0 {
			historyDir := filepath.Join(outDir, "history", fmt.Sprintf("%d", w.ID))
			if err := os.MkdirAll(historyDir, 0755); err != nil {
				log.Printf("warning: failed to create history dir: %v", err)
			}
			for _, h := range histories {
				path := filepath.Join(historyDir, fmt.Sprintf("%d.md", h.Version))
				if err := os.WriteFile(path, []byte(h.Content), 0644); err != nil {
					log.Printf("warning: failed to write %s: %v", path, err)
				}
			}
		}

		// Download attachments.
		attachments, err := c.Wiki.Attachment.List(ctx, w.ID)
		if err != nil {
			log.Printf("warning: failed to fetch attachments for wiki %d: %v", w.ID, err)
		}
		attachDir := filepath.Join(outDir, "attachments", fmt.Sprintf("%d", w.ID))
		if len(attachments) > 0 {
			if err := os.MkdirAll(attachDir, 0755); err != nil {
				log.Printf("warning: failed to create attachment dir: %v", err)
			}
			usedAttachments := map[string]bool{}
			for _, a := range attachments {
				fd, err := c.Wiki.Attachment.Download(ctx, w.ID, a.ID)
				if err != nil {
					log.Printf("warning: failed to download attachment %s: %v", a.Name, err)
					continue
				}
				if err := saveFile(fd, attachDir, attachmentFilename(fd.Filename, a.ID, usedAttachments)); err != nil {
					log.Printf("warning: failed to save attachment %s: %v", a.Name, err)
				}
			}
		}

		fmt.Printf("  [%d] %s — %d version(s), %d attachment(s)\n",
			w.ID, page.Name, len(histories), len(attachments))
	}
}

// listHistory returns all versions of a wiki page, from the oldest. The API
// returns up to 100 versions at a time, so it gets the versions after the last
// one until none are left. On an error, it returns the versions that it got.
func listHistory(ctx context.Context, c *backlog.Client, wikiID int) ([]*backlog.WikiHistory, error) {
	const count = 100
	var all []*backlog.WikiHistory
	for {
		opts := []backlog.RequestOption{
			c.Wiki.History.Option.WithCount(count),
			c.Wiki.History.Option.WithOrder(backlog.OrderAsc),
		}
		if len(all) > 0 {
			opts = append(opts, c.Wiki.History.Option.WithVersionAfter(all[len(all)-1].Version))
		}
		page, err := c.Wiki.History.List(ctx, wikiID, opts...)
		if err != nil {
			return all, err
		}
		all = append(all, page...)
		if len(page) < count {
			return all, nil
		}
	}
}

// saveFile writes FileData to a file in outDir and closes the body.
// Writing through os.Root keeps the file inside outDir whatever name the
// uploader chose.
func saveFile(fd *backlog.FileData, outDir, name string) error {
	defer fd.Body.Close()

	root, err := os.OpenRoot(outDir)
	if err != nil {
		return fmt.Errorf("open output directory: %w", err)
	}
	defer root.Close()

	f, err := root.Create(name)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer f.Close()

	if _, err := io.Copy(f, fd.Body); err != nil {
		return fmt.Errorf("write file: %w", err)
	}
	return nil
}

// attachmentFilename returns the filename to save an attachment as. When another
// attachment already uses the name, the attachment ID is added in front to tell
// them apart. Filenames are compared without case, as some file systems do.
func attachmentFilename(name string, id int, used map[string]bool) string {
	if name == "" {
		name = fmt.Sprintf("attachment-%d", id)
	}
	for used[strings.ToLower(name)] {
		name = fmt.Sprintf("%d_%s", id, name)
	}
	used[strings.ToLower(name)] = true
	return name
}

// uniqueFilename returns a filename for a wiki page from its name. When another
// page already uses the filename, the wiki ID is added to tell the pages apart.
// Filenames are compared without case, as some file systems do.
func uniqueFilename(name string, wikiID int, used map[string]bool) string {
	filename := safeFilename(name)
	if used[strings.ToLower(filename)] {
		filename = fmt.Sprintf("%s_%d", filename, wikiID)
	}
	used[strings.ToLower(filename)] = true
	return filename
}

// safeFilename replaces characters that are unsafe for filenames.
func safeFilename(name string) string {
	replacer := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
	)
	return replacer.Replace(name)
}
