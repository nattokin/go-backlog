// The attachment_download command downloads all attachments from an issue or wiki page
// to a local directory.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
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

	target := flag.String("target", "issue", "target type: issue or wiki")
	flag.Parse()

	args := flag.Args()
	if len(args) < 2 {
		log.Fatalln("Usage: go run . [--target issue|wiki] <ID> <OUTPUT_DIR>")
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		log.Fatalf("ID must be an integer, got %q", args[0])
	}
	outDir := args[1]

	if err := os.MkdirAll(outDir, 0755); err != nil {
		log.Fatalf("failed to create output directory: %v", err)
	}

	c, err := backlog.NewClient(baseURL, apiKey)
	if err != nil {
		log.Fatalln(err)
	}

	ctx := context.Background()

	switch *target {
	case "issue":
		downloadIssueAttachments(ctx, c, id, outDir)
	case "wiki":
		downloadWikiAttachments(ctx, c, id, outDir)
	default:
		log.Fatalf("unknown target %q: must be issue or wiki", *target)
	}
}

func downloadIssueAttachments(ctx context.Context, c *backlog.Client, issueID int, outDir string) {
	issueIDStr := strconv.Itoa(issueID)
	attachments, err := c.Issue.Attachment.List(ctx, issueIDStr)
	if err != nil {
		log.Fatalf("failed to list attachments: %v", err)
	}
	fmt.Printf("%d attachment(s) found on issue %d\n", len(attachments), issueID)

	used := map[string]bool{}
	for _, a := range attachments {
		fmt.Printf("  downloading %s...\n", a.Name)
		fd, err := c.Issue.Attachment.Download(ctx, issueIDStr, a.ID)
		if err != nil {
			log.Printf("warning: failed to download %s: %v", a.Name, err)
			continue
		}
		if err := saveFile(fd, outDir, attachmentFilename(fd.Filename, a.ID, used)); err != nil {
			log.Printf("warning: failed to save %s: %v", a.Name, err)
		}
	}
}

func downloadWikiAttachments(ctx context.Context, c *backlog.Client, wikiID int, outDir string) {
	attachments, err := c.Wiki.Attachment.List(ctx, wikiID)
	if err != nil {
		log.Fatalf("failed to list attachments: %v", err)
	}
	fmt.Printf("%d attachment(s) found on wiki %d\n", len(attachments), wikiID)

	used := map[string]bool{}
	for _, a := range attachments {
		fmt.Printf("  downloading %s...\n", a.Name)
		fd, err := c.Wiki.Attachment.Download(ctx, wikiID, a.ID)
		if err != nil {
			log.Printf("warning: failed to download %s: %v", a.Name, err)
			continue
		}
		if err := saveFile(fd, outDir, attachmentFilename(fd.Filename, a.ID, used)); err != nil {
			log.Printf("warning: failed to save %s: %v", a.Name, err)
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
