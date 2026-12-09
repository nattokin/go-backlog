package backlog_test

import (
	"context"
	"fmt"

	backlog "github.com/nattokin/go-backlog"
)

func ExampleRateLimitService_Info() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	rl, err := c.RateLimit.Info(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Read: %d/%d\n", rl.Read.Remaining, rl.Read.Limit)
	fmt.Printf("Update: %d/%d\n", rl.Update.Remaining, rl.Update.Limit)
	fmt.Printf("Search: %d/%d\n", rl.Search.Remaining, rl.Search.Limit)
	fmt.Printf("Icon: %d/%d\n", rl.Icon.Remaining, rl.Icon.Limit)
	fmt.Println("Reset:", rl.Read.Reset.Format("2006-01-02 15:04:05 MST"))
	// Output:
	// Read: 599/600
	// Update: 149/150
	// Search: 148/150
	// Icon: 60/60
	// Reset: 2020-10-28 10:44:33 UTC
}
