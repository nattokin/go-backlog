package backlog_test

import (
	"context"
	"fmt"
	"time"

	backlog "github.com/nattokin/go-backlog"
)

// ExampleCaptureHeader demonstrates reading the rate limit status from the
// headers of a successful response.
func ExampleCaptureHeader() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	var h backlog.ResponseHeader
	count, err := c.Wiki.Count(context.Background(), "PRJ", backlog.CaptureHeader(&h))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("count:", count)
	fmt.Println("remaining:", h.Get("X-RateLimit-Remaining"))

	if rl := h.RateLimitStatus(); rl != nil {
		fmt.Println("limit:", rl.Limit)
		fmt.Println("reset:", rl.Reset.Format(time.RFC3339))
	}
	// Output:
	// count: 5
	// remaining: 599
	// limit: 600
	// reset: 2025-01-01T00:00:00Z
}
