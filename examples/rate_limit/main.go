// The rate_limit command exports the comments of all issues in a project as
// JSON Lines on stdout, waiting whenever the rate limit of the Backlog API is
// reached.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/nattokin/go-backlog"
)

// maxRetries is the number of times a request is retried after the API
// responds with 429 Too Many Requests.
const maxRetries = 3

// pageSize is the number of issues and comments fetched per request.
const pageSize = 100

// record is one line of the output.
type record struct {
	IssueKey  string    `json:"issueKey"`
	CommentID int       `json:"commentId"`
	Author    string    `json:"author"`
	Created   time.Time `json:"created"`
	Content   string    `json:"content"`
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

	if len(os.Args) < 2 {
		log.Fatalln("Usage: go run . <PROJECT_KEY>")
	}
	projectKey := os.Args[1]

	c, err := backlog.NewClient(baseURL, apiKey)
	if err != nil {
		log.Fatalln(err)
	}

	// Stop waiting and sending requests when the program is interrupted.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	project, err := call(ctx, c, func(capture backlog.RequestOption) (*backlog.Project, error) {
		return c.Project.One(ctx, projectKey, capture)
	})
	if err != nil {
		log.Fatalf("failed to get project %q: %v", projectKey, err)
	}

	enc := json.NewEncoder(os.Stdout)

	// Page through the issues with offsets instead of Issue.All, so that each
	// page can be retried on its own when the rate limit is reached.
	for offset := 0; ; offset += pageSize {
		issues, err := call(ctx, c, func(capture backlog.RequestOption) ([]*backlog.Issue, error) {
			return c.Issue.List(ctx,
				c.Issue.Option.WithProjectIDs([]int{project.ID}),
				c.Issue.Option.WithSort(backlog.IssueSortCreated),
				c.Issue.Option.WithOrder(backlog.OrderAsc),
				c.Issue.Option.WithCount(pageSize),
				c.Issue.Option.WithOffset(offset),
				capture,
			)
		})
		if err != nil {
			log.Fatalf("failed to fetch issues: %v", err)
		}

		for _, issue := range issues {
			if err := exportComments(ctx, c, enc, issue.IssueKey); err != nil {
				log.Fatalf("failed to fetch comments of %s: %v", issue.IssueKey, err)
			}
		}

		if len(issues) < pageSize {
			return
		}
	}
}

// exportComments writes all comments of an issue that have content, oldest
// first.
func exportComments(ctx context.Context, c *backlog.Client, enc *json.Encoder, issueKey string) error {
	lastID := 0
	for {
		comments, err := call(ctx, c, func(capture backlog.RequestOption) ([]*backlog.IssueComment, error) {
			opts := []backlog.RequestOption{
				c.Issue.Comment.Option.WithOrder(backlog.OrderAsc),
				c.Issue.Comment.Option.WithCount(pageSize),
				capture,
			}
			if lastID > 0 {
				opts = append(opts, c.Issue.Comment.Option.WithIDAfter(lastID))
			}
			return c.Issue.Comment.List(ctx, issueKey, opts...)
		})
		if err != nil {
			return err
		}

		for _, comment := range comments {
			// Skip the comment the page started from, in case it is included.
			if comment.ID <= lastID {
				continue
			}
			lastID = comment.ID

			// Comments that only change fields of the issue have no content.
			if comment.Content == "" {
				continue
			}

			author := ""
			if comment.CreatedUser != nil {
				author = comment.CreatedUser.Name
			}
			if err := enc.Encode(record{
				IssueKey:  issueKey,
				CommentID: comment.ID,
				Author:    author,
				Created:   comment.Created.Time,
				Content:   comment.Content,
			}); err != nil {
				return err
			}
		}

		if len(comments) < pageSize {
			return nil
		}
	}
}

// call sends a request with fn and handles the rate limit:
//
//   - When the API responds with 429 Too Many Requests, it waits until the
//     limit is reset and sends the request again, up to maxRetries times.
//   - When a response says that no requests remain, it waits until the limit
//     is reset before returning, so that the next request is not rejected.
//
// fn must pass capture to the method it calls, so that call can read the rate
// limit headers of the response.
func call[T any](ctx context.Context, c *backlog.Client, fn func(capture backlog.RequestOption) (T, error)) (T, error) {
	for retry := 0; ; retry++ {
		var h backlog.ResponseHeader
		v, err := fn(c.Option.CaptureHeader(&h))

		var apiErr *backlog.APIResponseError
		if errors.As(err, &apiErr) && apiErr.StatusCode() == http.StatusTooManyRequests && retry < maxRetries {
			if err := waitForReset(ctx, apiErr.RateLimitStatus()); err != nil {
				return v, err
			}
			continue
		}
		if err != nil {
			return v, err
		}

		if rl := h.RateLimitStatus(); rl != nil && rl.Remaining == 0 {
			if err := waitForReset(ctx, rl); err != nil {
				return v, err
			}
		}
		return v, nil
	}
}

// waitForReset waits until the rate limit is reset, or for a minute when the
// response did not report the rate limit.
func waitForReset(ctx context.Context, rl *backlog.RateLimitStatus) error {
	d := time.Minute
	if rl != nil {
		d = time.Until(rl.Reset.Time)
	}
	if d <= 0 {
		return nil
	}

	log.Printf("rate limit reached; waiting %s", d.Round(time.Second))

	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("stopped while waiting for the rate limit: %w", ctx.Err())
	}
}
