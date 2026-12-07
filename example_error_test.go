package backlog_test

import (
	"context"
	"errors"
	"fmt"
	"time"

	backlog "github.com/nattokin/go-backlog"
)

// Example_errorHandling demonstrates telling the returned errors apart with
// errors.As. Check *OAuthError before *APIResponseError, because an
// *OAuthError wraps an *APIResponseError.
func Example_errorHandling() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	describe := func(err error) {
		var (
			oauthErr      *backlog.OAuthError
			apiErr        *backlog.APIResponseError
			validationErr *backlog.ValidationError
			unsupported   *backlog.UnsupportedOptionError
			duplicate     *backlog.DuplicateOptionError
		)
		switch {
		case errors.As(err, &oauthErr):
			fmt.Println("OAuth error:", oauthErr.Code())
		case errors.As(err, &apiErr):
			fmt.Println("API error: status", apiErr.StatusCode())
			for _, e := range apiErr.Errors() {
				fmt.Println("message:", e.Message)
			}
		case errors.As(err, &validationErr):
			fmt.Printf("validation error: %s: %s\n", validationErr.Target(), validationErr.Message())
		case errors.As(err, &unsupported):
			fmt.Println("unsupported option:", unsupported.Type())
		case errors.As(err, &duplicate):
			fmt.Println("duplicate option:", duplicate.Key())
		case err != nil:
			fmt.Println("error:", err)
		}
	}

	ctx := context.Background()

	// The server responds with 404 Not Found.
	_, err = c.Wiki.One(ctx, 1)
	describe(err)

	// The argument is invalid, so no request is sent.
	_, err = c.Wiki.One(ctx, 0)
	describe(err)

	// The option is not supported by this method, so no request is sent.
	_, err = c.Wiki.List(ctx, "MYPROJECT", c.Issue.Option.WithCount(10))
	describe(err)

	// The same option is passed twice, so no request is sent.
	_, err = c.Wiki.List(ctx, "MYPROJECT", c.Wiki.Option.WithKeyword("a"), c.Wiki.Option.WithKeyword("b"))
	describe(err)
	// Output:
	// API error: status 404
	// message: No such resource.
	// validation error: wikiID: invalid wikiID: must not be less than 1
	// unsupported option: count
	// duplicate option: keyword
}

// ExampleAPIResponseError_RateLimitStatus demonstrates reading the rate limit
// status after a 429 Too Many Requests response.
func ExampleAPIResponseError_RateLimitStatus() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	// The server responds with 429 Too Many Requests.
	_, err = c.Wiki.One(context.Background(), 2)

	var apiErr *backlog.APIResponseError
	if errors.As(err, &apiErr) {
		if rl := apiErr.RateLimitStatus(); rl != nil {
			fmt.Println("status:", apiErr.StatusCode())
			fmt.Println("limit:", rl.Limit)
			fmt.Println("remaining:", rl.Remaining)
			fmt.Println("reset:", rl.Reset.Format(time.RFC3339))
			// Wait until rl.Reset before sending the next request.
		}
	}
	// Output:
	// status: 429
	// limit: 600
	// remaining: 0
	// reset: 2025-01-01T00:00:00Z
}

// ExampleAPIResponseError demonstrates reading the status code and the error
// entries of an error response from the API.
func ExampleAPIResponseError() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	// The server responds with 404 Not Found.
	_, err = c.Wiki.One(context.Background(), 1)

	var apiErr *backlog.APIResponseError
	if errors.As(err, &apiErr) {
		fmt.Println(apiErr)
		fmt.Println("status:", apiErr.StatusCode())
		for _, e := range apiErr.Errors() {
			fmt.Printf("code: %d, message: %s\n", e.Code, e.Message)
		}
	}
	// Output:
	// backlog: 404 Not Found: No such resource. (code 6)
	// status: 404
	// code: 6, message: No such resource.
}

// ExampleOAuthError demonstrates reading the details of a rejected OAuth 2.0
// access token. Create a new Client with a new access token when the token
// has expired.
func ExampleOAuthError() {
	c, err := backlog.NewOAuthClient(
		"https://example.backlog.com",
		"accessToken",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	// The server rejects the access token with 401 Unauthorized.
	_, err = c.Wiki.One(context.Background(), 3)

	var oauthErr *backlog.OAuthError
	if errors.As(err, &oauthErr) {
		fmt.Println(oauthErr)
		fmt.Println("status:", oauthErr.StatusCode())
		fmt.Println("code:", oauthErr.Code())
		fmt.Println("description:", oauthErr.Description())
	}
	// Output:
	// backlog: 401 Unauthorized: oauth error invalid_token: The access token expired
	// status: 401
	// code: invalid_token
	// description: The access token expired
}

// ExampleValidationError demonstrates getting every argument and option that
// failed validation. No request is sent.
func ExampleValidationError() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	// The project ID and the due date are invalid.
	_, err = c.Issue.Create(
		context.Background(),
		0,
		"First issue",
		2,
		backlog.PriorityNormal,
		c.Issue.Option.WithDueDate("2024/02/15"),
	)

	// errors.As finds only the first *ValidationError. The returned error
	// joins one *ValidationError per failure, so unwrap it to get all of them.
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		for _, e := range joined.Unwrap() {
			var validationErr *backlog.ValidationError
			if errors.As(e, &validationErr) {
				fmt.Printf("%s: %s\n", validationErr.Target(), validationErr.Message())
			}
		}
	}
	// Output:
	// projectID: invalid projectID: must not be less than 1
	// date: WithDueDate: invalid date: must be formatted as yyyy-MM-dd, got "2024/02/15"
}

// ExampleUnsupportedOptionError demonstrates the error returned when an
// option is passed to a method that does not support it. No request is sent.
func ExampleUnsupportedOptionError() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	// WithCount of the issue options is not supported by Wiki.List.
	_, err = c.Wiki.List(context.Background(), "TEST", c.Issue.Option.WithCount(10))

	var unsupported *backlog.UnsupportedOptionError
	if errors.As(err, &unsupported) {
		fmt.Println(unsupported)
		fmt.Println("type:", unsupported.Type())
		fmt.Println("supported:", unsupported.SupportedTypes())
	}
	// Output:
	// backlog: WithCount: option "count" is not supported (supported: keyword)
	// type: count
	// supported: [keyword]
}

// ExampleDuplicateOptionError demonstrates the error returned when two options
// write the same request key. No request is sent.
func ExampleDuplicateOptionError() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	_, err = c.Wiki.List(
		context.Background(),
		"TEST",
		c.Wiki.Option.WithKeyword("design"),
		c.Wiki.Option.WithKeyword("review"),
	)

	var duplicate *backlog.DuplicateOptionError
	if errors.As(err, &duplicate) {
		fmt.Println(duplicate)
		fmt.Println("key:", duplicate.Key())
	}
	// Output:
	// backlog: WithKeyword: option key "keyword" is specified more than once
	// key: keyword
}

// ExampleInvalidOptionError demonstrates the error returned when a nil option
// is passed. No request is sent.
func ExampleInvalidOptionError() {
	c, err := backlog.NewClient(
		"https://example.backlog.com",
		"apiKey",
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	// An option variable that was never set is nil.
	var keyword backlog.RequestOption
	_, err = c.Wiki.List(context.Background(), "TEST", keyword)

	var invalid *backlog.InvalidOptionError
	if errors.As(err, &invalid) {
		fmt.Println(invalid)
	}
	// Output:
	// backlog: nil option is not allowed
}

// ExampleConfigError demonstrates the error returned when the client
// configuration is invalid.
func ExampleConfigError() {
	_, err := backlog.NewClient(
		"https://example.backlog.com",
		"", // The API key is missing.
	)

	var configErr *backlog.ConfigError
	if errors.As(err, &configErr) {
		fmt.Println(configErr)
	}
	// Output:
	// backlog: missing API key
}
