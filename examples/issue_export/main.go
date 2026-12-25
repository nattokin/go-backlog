// The issue_export command exports issues in a project to TSV format on stdout.
package main

import (
	"context"
	"encoding/csv"
	"flag"
	"fmt"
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

	statusFlag := flag.String("status", "", "comma-separated status IDs to filter (e.g. 1,2,3)")
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		log.Fatalln("Usage: go run . [--status <id,...>] <PROJECT_KEY>")
	}
	projectKey := args[0]

	var statusIDs []int
	if *statusFlag != "" {
		ids, err := parseIntList(*statusFlag)
		if err != nil {
			log.Fatalf("invalid --status: %v", err)
		}
		statusIDs = ids
	}

	c, err := backlog.NewClient(baseURL, apiKey)
	if err != nil {
		log.Fatalln(err)
	}

	ctx := context.Background()

	// Resolve project key to project ID required by Issue.List.
	project, err := c.Project.One(ctx, projectKey)
	if err != nil {
		log.Fatalf("failed to get project %q: %v", projectKey, err)
	}

	opts := []backlog.RequestOption{
		c.Issue.Option.WithProjectIDs([]int{project.ID}),
	}

	if len(statusIDs) > 0 {
		opts = append(opts, c.Issue.Option.WithStatusIDs(statusIDs))
	}

	// Issue.All fetches the issues page by page, 100 at a time, so that the
	// export is not limited to the first page.
	issues, err := c.Issue.All(ctx, 100, opts...)
	if err != nil {
		log.Fatalf("failed to fetch issues: %v", err)
	}

	w := csv.NewWriter(os.Stdout)
	w.Comma = '\t'

	_ = w.Write([]string{"ID", "Key", "Summary", "Status", "Assignee", "Priority", "Comments", "Attachments", "Created", "Updated"})

	for issue, err := range issues {
		if err != nil {
			w.Flush()
			log.Fatalf("failed to fetch issues: %v", err)
		}

		// Comment.List returns only one page of comments, so count them with
		// Comment.Count.
		commentCount, err := c.Issue.Comment.Count(ctx, issue.IssueKey)
		if err != nil {
			log.Printf("warning: failed to count comments for %s: %v", issue.IssueKey, err)
		}

		attachments, err := c.Issue.Attachment.List(ctx, issue.IssueKey)
		if err != nil {
			log.Printf("warning: failed to fetch attachments for %s: %v", issue.IssueKey, err)
		}

		statusName := ""
		if issue.Status != nil {
			statusName = issue.Status.Name
		}
		assigneeName := ""
		if issue.Assignee != nil {
			assigneeName = issue.Assignee.Name
		}
		priorityName := ""
		if issue.Priority != nil {
			priorityName = issue.Priority.Name
		}

		_ = w.Write([]string{
			strconv.Itoa(issue.ID),
			issue.IssueKey,
			issue.Summary,
			statusName,
			assigneeName,
			priorityName,
			strconv.Itoa(commentCount),
			strconv.Itoa(len(attachments)),
			issue.Created.String(),
			issue.Updated.String(),
		})
	}

	w.Flush()
}

// parseIntList parses a comma-separated string of integers. It returns an error
// when a value is not an integer.
func parseIntList(s string) ([]int, error) {
	parts := strings.Split(s, ",")
	result := make([]int, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return nil, fmt.Errorf("%q is not an integer", p)
		}
		result = append(result, n)
	}
	return result, nil
}
