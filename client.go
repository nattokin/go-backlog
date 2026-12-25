package backlog

import (
	"context"
	"net/http"
	"time"

	"github.com/nattokin/go-backlog/internal/client"
)

// ──────────────────────────────────────────────────────────────
//  Doer interface (HTTP abstraction)
// ──────────────────────────────────────────────────────────────

// Doer sends the HTTP requests of a [Client]. *http.Client implements it.
// Give one with [WithDoer] to configure timeouts, proxies, retries or other
// transport behavior, or to replace the HTTP layer in tests.
type Doer interface {
	Do(req *http.Request) (*http.Response, error)
}

// ──────────────────────────────────────────────────────────────
//  Client structure and initialization
// ──────────────────────────────────────────────────────────────

// Client represents a Backlog API client.
// Call the API through its service fields, such as Issue and Wiki.
//
// A Client is safe for concurrent use by multiple goroutines, as long as its
// [Doer] and the function given to [NewOAuthClient] are. The Client and its
// services hold no state that changes after the Client is created.
type Client struct {
	httpClient *client.Client

	// Document provides access to document-related API endpoints.
	Document *DocumentService
	// GitRepository provides access to Git repository endpoints.
	GitRepository *GitRepositoryService
	// Issue provides access to issue-related API endpoints.
	Issue *IssueService
	// Notification provides access to notification-related API endpoints.
	Notification *NotificationService
	// Option provides the options accepted by every method.
	Option *OptionService
	// Priority provides access to priority-related API endpoints.
	Priority *PriorityService
	// Project provides access to project-related API endpoints.
	Project *ProjectService
	// PullRequest provides access to pull request-related API endpoints.
	PullRequest *PullRequestService
	// RateLimit provides access to rate limit-related API endpoints.
	RateLimit *RateLimitService
	// RecentlyViewed provides access to recently viewed resource endpoints.
	RecentlyViewed *RecentlyViewedService
	// Resolution provides access to resolution-related API endpoints.
	Resolution *ResolutionService
	// Space provides access to space-related API endpoints.
	Space *SpaceService
	// Star provides access to star-related API endpoints.
	Star *StarService
	// Team provides access to team-related API endpoints.
	Team *TeamService
	// User provides access to user-related API endpoints.
	User *UserService
	// Watching provides access to watching-related API endpoints.
	Watching *WatchingService
	// Wiki provides access to wiki-related API endpoints.
	Wiki *WikiService
}

// ──────────────────────────────────────────────────────────────
//  Client constructor
// ──────────────────────────────────────────────────────────────

// NewClient creates and initializes a Backlog API Client that authenticates
// with an API key.
// It requires a baseURL (e.g. "https://example.backlog.com") and an API key.
// The API key is sent in the "Backlog-API-Key" request header.
// To authenticate with an OAuth 2.0 access token, use [NewOAuthClient].
//
// The base URL must use the http or https scheme and include a host. It may
// have a path, but must not have a query or a fragment.
// With an http base URL, the API key is sent in plain text.
//
// It returns a [*ConfigError] if the base URL or API key is invalid.
//
// Supported options:
//   - [WithDoer]
//   - [WithUserAgent]
//
// A nil option is ignored.
func NewClient(baseURL, apiKey string, opts ...*ClientOption) (*Client, error) {
	httpClient, err := client.New(baseURL, apiKey, innerClientOptions(opts)...)
	return newClient(httpClient, err)
}

// NewOAuthClient creates and initializes a Backlog API Client that authenticates
// with an OAuth 2.0 access token.
// It requires a baseURL (e.g. "https://example.backlog.com") and accessToken, a
// function that returns the access token to use.
// The access token is sent as "Authorization: Bearer <access token>".
//
// Access tokens expire after one hour. The Client does not obtain, refresh or
// track the expiry of access tokens; accessToken does, so that the same Client
// can be used after a token expires. For a token that is not refreshed, use
// [StaticAccessToken].
//
// accessToken is called once for each API request, just before it is sent, with
// the context passed to the method. An iterator, such as the one returned by
// [IssueService.All], sends one request for each page. Keep the token and return
// it until it is about to expire, rather than obtain a new one each time. To use
// the Client from multiple goroutines, accessToken must be safe for concurrent
// use.
//
// When accessToken returns an error, the request is not sent, and the method
// returns an error that wraps it. The request is not sent either when the
// access token is empty or contains control characters, such as a trailing
// newline.
// When the API rejects the access token, the returned error is an [*OAuthError].
// The request is not retried.
//
// The base URL must use the http or https scheme and include a host. It may
// have a path, but must not have a query or a fragment.
// With an http base URL, the access token is sent in plain text.
//
// It returns a [*ConfigError] if the base URL is invalid or accessToken is nil.
//
// Supported options:
//   - [WithDoer]
//   - [WithUserAgent]
//
// A nil option is ignored.
func NewOAuthClient(baseURL string, accessToken func(ctx context.Context) (string, error), opts ...*ClientOption) (*Client, error) {
	httpClient, err := client.NewOAuth(baseURL, accessToken, innerClientOptions(opts)...)
	return newClient(httpClient, err)
}

// StaticAccessToken returns a function for [NewOAuthClient] that always returns
// token. Use it when the Client is not used after the token expires, such as in a
// short program.
func StaticAccessToken(token string) func(ctx context.Context) (string, error) {
	return func(context.Context) (string, error) {
		return token, nil
	}
}

func innerClientOptions(opts []*ClientOption) []*client.Option {
	innerOpts := make([]*client.Option, 0, len(opts))
	for _, o := range opts {
		if o != nil {
			innerOpts = append(innerOpts, o.inner)
		}
	}
	return innerOpts
}

func newClient(httpClient *client.Client, err error) (*Client, error) {
	if err != nil {
		return nil, convertError(err)
	}

	c := &Client{
		httpClient: httpClient,
	}

	initServices(c)

	return c, nil
}

// ──────────────────────────────────────────────────────────────
//  Service initialization
// ──────────────────────────────────────────────────────────────

func initServices(c *Client) {
	c.Document = newDocumentService(c.httpClient.Method)

	c.GitRepository = newGitRepositoryService(c.httpClient.Method)

	c.Issue = newIssueService(c.httpClient.Method)

	c.Notification = newNotificationService(c.httpClient.Method)

	c.Option = newOptionService()

	c.Priority = newPriorityService(c.httpClient.Method)

	c.Project = newProjectService(c.httpClient.Method)

	c.PullRequest = newPullRequestService(c.httpClient.Method)

	c.RateLimit = newRateLimitService(c.httpClient.Method)

	c.RecentlyViewed = newRecentlyViewedService(c.httpClient.Method)

	c.Resolution = newResolutionService(c.httpClient.Method)

	c.Space = newSpaceService(c.httpClient.Method)

	c.Star = newStarService(c.httpClient.Method)

	c.Team = newTeamService(c.httpClient.Method)

	c.User = newUserService(c.httpClient.Method)

	c.Watching = newWatchingService(c.httpClient.Method)

	c.Wiki = newWikiService(c.httpClient.Method)
}

// ──────────────────────────────────────────────────────────────
//  Client options
// ──────────────────────────────────────────────────────────────

// ClientOption defines a functional option for configuring a Client.
// It is used to change the default behavior of the Client.
type ClientOption struct {
	inner *client.Option
}

// WithDoer returns a ClientOption that sets the HTTP client (Doer) for the Client.
// This is useful for providing a custom *http.Client or a mock implementation during testing.
//
// If this option is not provided, or doer is nil, an *http.Client that uses
// [net/http.DefaultTransport] and does not follow redirects is used. A 3xx
// response is returned as an [*APIResponseError], except that the methods that
// download a file, such as [UserService.Icon], follow redirects without sending
// the credential to another host. It has no timeout, so a request can block
// indefinitely if the server does not respond. Set a deadline on the context
// passed to each method, or pass an *http.Client with Timeout set:
//
//	c, err := backlog.NewClient(baseURL, apiKey,
//		backlog.WithDoer(&http.Client{Timeout: 30 * time.Second}),
//	)
//
// Timeout applies to each request, so a download that is redirected can take
// longer in total.
//
// When doer is an *http.Client whose CheckRedirect is nil, the Client uses a
// copy of it that handles redirects as described above. The given *http.Client
// is not modified, and later changes to its fields do not affect the Client.
//
// An *http.Client with CheckRedirect set, and any other [Doer], is used as is.
// When an *http.Client follows a redirect to another host, it drops the
// Authorization header but sends the Backlog-API-Key header of a [NewClient]
// client to that host. It also resends a POST, PATCH or DELETE request as a GET
// without its body on a 301, 302 or 303 response. Unless you need this, do not
// let doer follow redirects.
//
// To use the Client from multiple goroutines, doer must be safe for
// concurrent use, as *http.Client is.
func WithDoer(doer Doer) *ClientOption {
	return &ClientOption{inner: client.WithDoer(doer)}
}

// WithUserAgent returns a ClientOption that sets the product token of the
// application, such as "myapp/1.2.0". go-backlog appends its own product
// token after it:
//
//	myapp/1.2.0 go-backlog/v1.2.3 (+https://github.com/nattokin/go-backlog)
//
// To replace the User-Agent header entirely, set the header in the [Doer]
// given with [WithDoer].
//
// [NewClient] and [NewOAuthClient] return a [*ConfigError] if
// userAgent is empty or contains control characters.
func WithUserAgent(userAgent string) *ClientOption {
	return &ClientOption{inner: client.WithUserAgent(userAgent)}
}

// ──────────────────────────────────────────────────────────────
//  Response headers
// ──────────────────────────────────────────────────────────────

// ResponseHeader holds the headers of the response to a call, captured with
// [OptionService.CaptureHeader]. It embeds [net/http.Header], so its methods, such as Get,
// can be called directly, and the Header field gives the standard type.
//
// The zero value holds no headers.
type ResponseHeader struct {
	// Header holds the headers of the response from Backlog. When the response
	// is a redirect that the call followed, they are those of the redirect.
	http.Header
	// Redirects holds the headers of each response received by following a
	// redirect, in order, or is nil when none was followed. Only the methods
	// that download a file, such as [UserService.Icon], follow redirects. When
	// the call succeeds, the last element belongs to the response with the file.
	Redirects []http.Header
}

// RateLimitStatus returns the rate limit status reported in the
// X-RateLimit-* headers of Header, or nil when the headers are missing or cannot
// be parsed.
func (h ResponseHeader) RateLimitStatus() *RateLimitStatus {
	return rateLimitStatusFromClient(client.ParseRateLimitStatus(h.Header))
}

// RateLimitStatus represents the rate limit status of one request type
// (read, update, search or icon). The request type is not reported in the
// response headers; it is implied by the request.
type RateLimitStatus struct {
	// Limit is the maximum number of requests accepted per minute.
	Limit int
	// Remaining is the number of requests accepted until Reset.
	Remaining int
	// Reset is the time at which the request count is reset.
	Reset Timestamp
}

// rateLimitStatusFromClient converts the rate limit status parsed by the
// client, returning nil for nil.
func rateLimitStatusFromClient(rl *client.RateLimitStatus) *RateLimitStatus {
	if rl == nil {
		return nil
	}

	return &RateLimitStatus{
		Limit:     rl.Limit,
		Remaining: rl.Remaining,
		Reset:     Timestamp{time.Unix(rl.Reset, 0).UTC()},
	}
}
