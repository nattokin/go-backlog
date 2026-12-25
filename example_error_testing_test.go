package backlog_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	backlog "github.com/nattokin/go-backlog"
)

// doerFunc is a backlog.Doer that calls itself instead of sending the request.
type doerFunc func(req *http.Request) (*http.Response, error)

func (f doerFunc) Do(req *http.Request) (*http.Response, error) { return f(req) }

// newErrorClient returns a Client whose requests all fail with status.
func newErrorClient(status int) (*backlog.Client, error) {
	doer := doerFunc(func(*http.Request) (*http.Response, error) {
		body := `{"errors":[{"message":"Message from the API.","code":6,"moreInfo":""}]}`
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	})
	return backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(doer))
}

// issueExists is the code to test. It treats 404 Not Found as a normal result
// and returns every other error.
func issueExists(ctx context.Context, c *backlog.Client, issueKey string) (bool, error) {
	_, err := c.Issue.One(ctx, issueKey)

	var apiErr *backlog.APIResponseError
	if errors.As(err, &apiErr) && apiErr.StatusCode() == http.StatusNotFound {
		return false, nil
	}
	return err == nil, err
}

// ExampleAPIResponseError_testing demonstrates testing your own error handling.
// A Doer set with WithDoer returns the error response, so that the Client
// creates the same *APIResponseError as for a response from the API.
func ExampleAPIResponseError_testing() {
	for _, status := range []int{http.StatusNotFound, http.StatusForbidden} {
		c, err := newErrorClient(status)
		if err != nil {
			fmt.Println("error:", err)
			return
		}

		exists, err := issueExists(context.Background(), c, "PRJ-1")
		fmt.Printf("exists: %t, error: %v\n", exists, err)
	}
	// Output:
	// exists: false, error: <nil>
	// exists: false, error: backlog: 403 Forbidden: Message from the API. (code 6)
}
