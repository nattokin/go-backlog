package backlog_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	backlog "github.com/nattokin/go-backlog"
)

// Example demonstrates basic usage: creating a client and listing issues.
func Example() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issues, err := c.Issue.List(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Key: %s, Summary: %s\n", issues[0].IssueKey, issues[0].Summary)
	// Output:
	// Key: PRJ-1, Summary: First issue
}

// Example_withOptions demonstrates using option methods to filter results.
func Example_withOptions() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	issues, err := c.Issue.List(
		context.Background(),
		c.Issue.Option.WithProjectIDs([]int{1}),
		c.Issue.Option.WithKeyword("First"),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("Key: %s, Summary: %s\n", issues[0].IssueKey, issues[0].Summary)
	// Output:
	// Key: PRJ-1, Summary: First issue
}

// ExampleNewClient demonstrates basic client initialization.
func ExampleNewClient() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(c != nil)
	// Output:
	// true
}

// ExampleNewClient_withDoer demonstrates injecting a custom HTTP client.
// This is useful for configuring timeouts, transport settings, or providing
// a mock implementation during testing.
func ExampleNewClient_withDoer() {
	httpClient := &http.Client{
		Timeout: 30 * time.Second,
	}

	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
		backlog.WithDoer(httpClient),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(c != nil)
	// Output:
	// true
}

// ExampleNewOAuthClient demonstrates client initialization with an OAuth 2.0
// access token. Obtaining and refreshing the token is up to the caller; create
// a new Client when the token expires.
func ExampleNewOAuthClient() {
	c, err := backlog.NewOAuthClient(
		"https://example.backlog.com",
		"accessToken",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(c != nil)
	// Output:
	// true
}

// ExampleActivityType_ID demonstrates telling the kind of a webhook payload
// apart. The payload is decoded by the caller, so its "type" is a plain int;
// ID returns the int that the API uses for an activity type.
func ExampleActivityType_ID() {
	payload := []byte(`{"id": 3153, "type": 2}`)

	var event struct {
		ID   int `json:"id"`
		Type int `json:"type"`
	}
	if err := json.Unmarshal(payload, &event); err != nil {
		fmt.Println("error:", err)
		return
	}

	switch event.Type {
	case backlog.ActivityTypeIssueCreated.ID():
		fmt.Println("issue created")
	case backlog.ActivityTypeIssueUpdated.ID():
		fmt.Println("issue updated")
	default:
		fmt.Println("other:", event.Type)
	}
	// Output:
	// issue updated
}

// ExampleWithUserAgent demonstrates identifying the application in the
// User-Agent header. go-backlog appends its own product token after it.
func ExampleWithUserAgent() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
		backlog.WithUserAgent("myapp/1.2.0"),
		// userAgentPrinter prints the first product token of the User-Agent
		// header of each request.
		backlog.WithDoer(userAgentPrinter{}),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	if _, err := c.Space.Info(context.Background()); err != nil {
		fmt.Println("error:", err)
	}
	// Output:
	// myapp/1.2.0
}
