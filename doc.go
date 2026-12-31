// Package backlog is a Go client library for the [Backlog API] by Nulab.
//
// # Creating a client
//
// [NewClient] creates a [Client] that authenticates with an API key:
//
//	c, err := backlog.NewClient("https://example.backlog.com", apiKey)
//	if err != nil {
//		return err
//	}
//
// To authenticate with an OAuth 2.0 access token, use [NewOAuthClient] instead.
// It takes a function that returns the access token, and calls it for each
// request, so that the token can be refreshed while the client is in use. The
// client does not obtain or refresh access tokens itself.
//
// Requests are sent with an *http.Client that uses
// [net/http.DefaultTransport] unless another HTTP client is given with
// [WithDoer]. It does not follow redirects, so that the credential is never
// sent to another host; a 3xx response is returned as an [*APIError].
// Only the methods that download a file, such as [UserService.Icon], follow
// redirects, without sending the credential to another host.
// It has no timeout, so set a deadline on the context passed to each method,
// or give an *http.Client with a Timeout, which applies to each request of a
// redirected download:
//
//	c, err := backlog.NewClient("https://example.backlog.com", apiKey,
//		backlog.WithDoer(&http.Client{Timeout: 30 * time.Second}),
//	)
//
// An *http.Client given without CheckRedirect handles redirects in the same way
// as the default one. An *http.Client with CheckRedirect set, or another
// [Doer], may follow redirects itself and send the API key to another host; see
// [WithDoer].
//
// A [Client] is safe for concurrent use by multiple goroutines, as long as the
// HTTP client given with [WithDoer] is.
//
// Every request has a User-Agent header that identifies go-backlog and its
// version, such as "go-backlog/v1.2.3 (+https://github.com/nattokin/go-backlog)".
// To add the product token of your application before it, use
// [WithUserAgent]. To send another value, set the header in the [Doer] given
// with [WithDoer].
//
// # Calling the API
//
// A [Client] has a service for each group of API endpoints, such as c.Issue,
// c.Project and c.PullRequest, and some services have sub-services, such as
// c.Issue.Comment. Every method takes a [context.Context]:
//
//	issues, err := c.Issue.List(ctx)
//
// # Options
//
// Optional parameters are passed as [RequestOption] values. A service that
// accepts options has an Option field whose methods build them:
//
//	issues, err := c.Issue.List(ctx,
//		c.Issue.Option.WithKeyword("design"),
//	)
//
// The doc comment of each method lists the With options it accepts, and
// points to [OptionService] for the options that every method accepts.
// Passing any other With option returns an [*UnsupportedOptionError], and
// passing two options that write the same parameter returns a
// [*DuplicateOptionError], without sending a request.
//
// The With options build the request sent to the API. The options of
// [Client.Option] are accepted by every method. [OptionService.CaptureHeader]
// does not change the request, and stores the headers of the response, such
// as the rate limit status:
//
//	var h backlog.ResponseHeader
//	issues, err := c.Issue.List(ctx, c.Option.CaptureHeader(&h))
//	rl := h.RateLimitStatus()
//
// [OptionService.CaptureRawJSON] stores the JSON body of the response, to read
// what the types of the library do not have:
//
//	var raw json.RawMessage
//	issues, err := c.Issue.List(ctx, c.Option.CaptureRawJSON(&raw))
//
// To get the rate limits of every request type at once, use
// [RateLimitService.Info].
//
// # Pagination
//
// The All methods, such as [IssueService.All], [IssueCommentService.All] and
// [SpaceActivityService.All], return an iterator that fetches the results page
// by page:
//
//	issues, err := c.Issue.All(ctx, 100, c.Issue.Option.WithProjectIDs([]int{projectID}))
//	if err != nil {
//		return err
//	}
//	for issue, err := range issues {
//		if err != nil {
//			return err
//		}
//		fmt.Println(issue.IssueKey, issue.Summary)
//	}
//
// The iterators over comments, activities, notifications and received stars
// fetch pages by ID, and the one over the history of a wiki page by version, so
// items created or deleted while iterating do not shift later pages.
//
// The other iterators fetch pages with an offset and do not see a consistent
// snapshot of the data. If items are created, deleted or updated while
// iterating, an item can be skipped or returned more than once. When
// consistency matters, de-duplicate the results by ID. For issues, documents
// and watchings, also sort by a field that does not change, such as
// [IssueSortCreated].
//
// # Errors
//
// Errors are returned as the following types. Use [errors.As] to tell them
// apart:
//
//   - [*APIError]: the API returned an error response.
//     [APIError.RateLimitStatus] reports the rate limit status. For a
//     successful response, use [OptionService.CaptureHeader].
//   - [*OAuthError]: the API rejected an OAuth 2.0 access token. It wraps an
//     [*APIError], so check for it first.
//   - [*ValidationError]: an argument or option is invalid. No request is sent.
//     The returned error joins one *ValidationError per failure, even when
//     only one fails. [errors.As] finds only the first; the Unwrap() []error
//     method of the returned error gives all of them. The message names the
//     argument as written in Go, and starts with the option's name for an
//     option, such as "WithCount: invalid count: must be between 1 and 100".
//   - [*UnsupportedOptionError]: the method does not support the option. No
//     request is sent.
//   - [*DuplicateOptionError]: two options write the same parameter, such as
//     the same option passed twice. No request is sent.
//   - [*InvalidOptionError]: the option itself is invalid, such as nil.
//   - [*ConfigError]: the client is misconfigured, such as with an
//     empty API key or a malformed base URL.
//
// Methods that download a file, such as [WikiAttachmentService.Download] and
// [ProjectService.Icon], return [ErrNoContent] when the API responds with 204
// No Content. Use [errors.Is] to check for it.
//
// When the body of a successful response cannot be read or decoded, the
// returned error has no type of its own. Its message gives the method, the path,
// the status and the content type, which helps to notice a response that does
// not come from Backlog, such as an HTML page of a proxy. It wraps the original
// error, such as a *json.SyntaxError or [context.Canceled], for [errors.As]
// and [errors.Is].
//
// When the function given to [NewOAuthClient] returns an error or an invalid
// token, no request is sent, and the returned error has no type of its own. It
// wraps the error of the function.
//
// The messages of these errors start with "backlog: ", such as
// "backlog: 404 Not Found: No project. (code 6)". Errors that come from
// elsewhere, such as network and context errors returned by the [Doer] and
// errors returned by the Set method of your own [RequestOption], are returned
// unchanged.
//
// # Dates and times
//
// Date and time fields are [time.Time] values. Fields that hold a date without
// a time, such as the StartDate and DueDate fields of [Issue], hold midnight
// UTC of the date. Format them without converting the time zone to get the
// date.
//
// A field that has no value, such as the DueDate of an issue without a due
// date, holds the zero time. Use [time.Time.IsZero] to check for it.
//
// # Compatibility
//
// From v1.0.0, go-backlog follows [Semantic Versioning]. Breaking changes are
// made only in a new major version, which has a new module path. This promise
// does not cover everything. In particular:
//
//   - New fields can be added to structs. Write struct literals with field
//     names, and do not compare the structs with == or use them as map keys.
//   - The result of encoding the types with [encoding/json] can change. To store
//     or pass on the data as JSON, convert it to your own types.
//   - The text of error messages can change. Use [errors.As] and [errors.Is] to
//     tell errors apart.
//
// The README has the full policy:
// https://github.com/nattokin/go-backlog#compatibility
//
// # More examples
//
// The examples directory of the repository contains complete programs:
// https://github.com/nattokin/go-backlog/tree/main/examples
//
// [Backlog API]: https://developer.nulab.com/docs/backlog/
// [Semantic Versioning]: https://semver.org/
package backlog
