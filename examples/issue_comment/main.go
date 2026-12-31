// The issue_comment command adds a comment to an issue and optionally changes
// its status in the same request.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/nattokin/go-backlog"
)

func main() {
	statusID := flag.Int("status-id", 0, "target status ID (0 keeps the current status)")
	flag.Parse()
	if flag.NArg() != 2 || strings.TrimSpace(flag.Arg(1)) == "" {
		log.Fatalln("Usage: go run . [-status-id N] <ISSUE_ID_OR_KEY> <COMMENT>")
	}
	if *statusID < 0 {
		log.Fatalln("status-id must be non-negative")
	}
	issueIDOrKey, comment := flag.Arg(0), flag.Arg(1)

	c, err := backlog.NewClient(os.Getenv("BACKLOG_BASE_URL"), os.Getenv("BACKLOG_API_KEY"))
	if err != nil {
		log.Fatalln(err)
	}
	ctx := context.Background()

	// Look up the issue so we can avoid a redundant status change.
	issue, err := c.Issue.One(ctx, issueIDOrKey)
	if err != nil {
		log.Fatalf("failed to get issue: %v", err)
	}
	if *statusID == 0 || (issue.Status != nil && issue.Status.ID == *statusID) {
		added, err := c.Issue.Comment.Add(ctx, issueIDOrKey, comment)
		if err != nil {
			log.Fatalf("failed to add comment: %v", err)
		}
		fmt.Printf("Added comment %d to %s.\n", added.ID, issue.IssueKey)
		return
	}

	// WithComment sends the comment along with the status change. There is
	// no need for a second call to Issue.Comment.Add.
	updated, err := c.Issue.Update(ctx, issueIDOrKey,
		c.Issue.Option.WithStatusID(*statusID),
		c.Issue.Option.WithComment(comment),
	)
	if err != nil {
		log.Fatalf("failed to update issue: %v", err)
	}
	fmt.Printf("Added a comment to %s and set its status to %d.\n", updated.IssueKey, *statusID)
}
