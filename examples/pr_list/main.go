// The pr_list command lists pull requests in a repository with comment counts.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/nattokin/go-backlog"
)

// prStatuses maps status name to Backlog pull request status constants.
var prStatuses = map[string]backlog.PullRequestStatusType{
	"open":   backlog.PullRequestStatusTypeOpen,
	"closed": backlog.PullRequestStatusTypeClosed,
	"merged": backlog.PullRequestStatusTypeMerged,
	"draft":  backlog.PullRequestStatusTypeDraft,
}

func main() {
	baseURL := os.Getenv("BACKLOG_BASE_URL")
	if baseURL == "" {
		log.Fatalln("You need Backlog base url.")
	}
	apiKey := os.Getenv("BACKLOG_API_KEY")
	if apiKey == "" {
		log.Fatalln("You need Backlog API key.")
	}

	statusFlag := flag.String("status", "", "filter by status: open, closed, merged, draft")
	flag.Parse()

	args := flag.Args()
	if len(args) < 2 {
		log.Fatalln("Usage: go run . [--status open|closed|merged|draft] <PROJECT_KEY> <REPO_NAME>")
	}
	projectKey := args[0]
	repoName := args[1]

	c, err := backlog.NewClient(baseURL, apiKey)
	if err != nil {
		log.Fatalln(err)
	}

	ctx := context.Background()

	opts := []backlog.RequestOption{}
	if *statusFlag != "" {
		status, ok := prStatuses[*statusFlag]
		if !ok {
			log.Fatalf("unknown status %q: must be open, closed, merged, or draft", *statusFlag)
		}
		opts = append(opts, c.PullRequest.Option.WithStatusIDs([]backlog.PullRequestStatusType{status}))
	}

	total, err := c.PullRequest.Count(ctx, projectKey, repoName, opts...)
	if err != nil {
		log.Fatalf("failed to count pull requests: %v", err)
	}
	fmt.Printf("%d pull request(s) found in %s/%s\n", total, projectKey, repoName)

	// PullRequest.All fetches the pull requests page by page, 100 at a time, so
	// that the list is not limited to the first page.
	prs, err := c.PullRequest.All(ctx, projectKey, repoName, 100, opts...)
	if err != nil {
		log.Fatalf("failed to fetch pull requests: %v", err)
	}

	for pr, err := range prs {
		if err != nil {
			log.Fatalf("failed to fetch pull requests: %v", err)
		}

		statusName := ""
		if pr.Status != nil {
			statusName = pr.Status.Name
		}
		assigneeName := ""
		if pr.Assignee != nil {
			assigneeName = pr.Assignee.Name
		}

		// Comment.List returns only one page of comments, so count them with
		// Comment.Count.
		commentCount, err := c.PullRequest.Comment.Count(ctx, projectKey, repoName, pr.Number)
		if err != nil {
			log.Printf("warning: failed to count comments for PR #%d: %v", pr.Number, err)
		}

		fmt.Printf("#%d [%s] %s\n", pr.Number, statusName, pr.Summary)
		fmt.Printf("  branch   : %s -> %s\n", pr.Branch, pr.Base)
		fmt.Printf("  assignee : %s\n", assigneeName)
		fmt.Printf("  comments : %d\n", commentCount)
		fmt.Printf("  created  : %s\n", pr.Created.String())
	}
}
