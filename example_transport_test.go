package backlog_test

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

// TestMain replaces http.DefaultTransport, which the default client sends
// requests with, with exampleTransport, so that Example functions can create a
// client the same way users do (without WithDoer) and still verify their
// output. No request reaches example.backlog.com.
//
// Every test in this package's test binary shares http.DefaultTransport. Tests
// that send requests pass a mock with WithDoer and do not use it.
func TestMain(m *testing.M) {
	http.DefaultTransport = exampleTransport{}
	os.Exit(m.Run())
}

// exampleTransport is an http.RoundTripper that returns the response
// registered in exampleRoutes for the request method and path. A request to
// an unregistered route fails, and never falls back to the network.
type exampleTransport struct{}

func (exampleTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		defer req.Body.Close()
		// Read the body to the end, as a real transport does: an upload body
		// is streamed, and Upload fails when it is not fully sent.
		body, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		// A RoundTripper must not modify the request, so give a copy to respond.
		req = req.Clone(req.Context())
		req.Body = io.NopCloser(bytes.NewReader(body))
	}

	key := req.Method + " " + strings.TrimPrefix(req.URL.Path, "/api/v2")
	respond, ok := exampleRoutes[key]
	if !ok {
		return nil, fmt.Errorf("no example route for %s", key)
	}
	return respond(req)
}

// exampleRoutes maps "METHOD /path" to the response for Example functions.
// The path is relative to /api/v2, and the query string is not part of the key.
//
// IDs in the Example functions only select a route. In successful cases, pass
// the ID of the fixture that the route returns, so that the output matches
// the argument. Error cases use IDs that no fixture has.
var exampleRoutes = map[string]respondFunc{
	// Document
	"GET /documents":       jsonBody(fixture.Document.ListJSON),
	"GET /documents/count": jsonBody(`{"count": 11}`),
	"GET /documents/tree":  jsonBody(fixture.Document.TreeJSON),
	"POST /documents":      jsonBody(fixture.Document.CreateJSON),
	"GET /documents/0193b335c62173de9547bab5dd0b5324":                   jsonBody(fixture.Document.SingleJSON),
	"PATCH /documents/019b4e27b88b7cc4ae16d72c3de62299":                 jsonBody(fixture.Document.UpdateJSON),
	"PATCH /documents/019b4e27b88b7cc4ae16d72c3de62299/content":         jsonBody(fixture.Document.ContentUpdateJSON),
	"DELETE /documents/019b4e27b88b7cc4ae16d72c3de62299":                jsonBody(fixture.Document.DeleteJSON),
	"POST /documents/0193b335c62173de9547bab5dd0b5324/attachments":      jsonBody(fixture.Document.AttachmentJSON),
	"GET /documents/0193b335c62173de9547bab5dd0b5324/attachments/22067": binary("test.png"),
	"GET /documents/0193b335c62173de9547bab5dd0b5324/comments":          jsonBody(fixture.Document.CommentListJSON),
	"POST /documents/0193b335c62173de9547bab5dd0b5324/tags":             jsonBody(fixture.Document.TagListJSON),
	"DELETE /documents/0193b335c62173de9547bab5dd0b5324/tags":           noContent(),

	// Issue
	"GET /issues":          jsonBody(fixture.Issue.ListJSON),
	"POST /issues":         jsonBody(fixture.Issue.SingleJSON),
	"GET /issues/count":    jsonBody(`{"count":2}`),
	"GET /issues/PRJ-1":    jsonBody(fixture.Issue.SingleJSON),
	"PATCH /issues/PRJ-1":  jsonBody(fixture.Issue.SingleJSON),
	"DELETE /issues/PRJ-1": jsonBody(fixture.Issue.SingleJSON),

	"GET /issues/PRJ-1/comments":                  jsonBody(fixture.IssueComment.ListJSON),
	"POST /issues/PRJ-1/comments":                 jsonBody(fixture.IssueComment.SingleJSON),
	"GET /issues/PRJ-1/comments/count":            jsonBody(`{"count":2}`),
	"GET /issues/PRJ-1/comments/1":                jsonBody(fixture.IssueComment.SingleJSON),
	"PATCH /issues/PRJ-1/comments/1":              jsonBody(fixture.IssueComment.SingleJSON),
	"DELETE /issues/PRJ-1/comments/1":             jsonBody(fixture.IssueComment.SingleJSON),
	"GET /issues/PRJ-1/comments/1/notifications":  jsonBody(commentNotificationsJSON),
	"POST /issues/PRJ-1/comments/1/notifications": jsonBody(fixture.IssueComment.SingleJSON),

	"GET /issues/PRJ-1/participants": jsonBody(fixture.User.ListJSON),

	"GET /issues/TEST-1/attachments":      jsonBody(fixture.Attachment.ListJSON),
	"GET /issues/TEST-1/attachments/2":    binary("A.png"),
	"DELETE /issues/TEST-1/attachments/8": jsonBody(fixture.Attachment.SingleJSON),

	"GET /issues/TEST-1/relatedIssues":      jsonBody(fixture.RelatedIssue.ListJSON),
	"POST /issues/TEST-1/relatedIssues":     jsonBody(fixture.RelatedIssue.SingleJSON),
	"DELETE /issues/TEST-1/relatedIssues/1": jsonBody(fixture.RelatedIssue.SingleJSON),

	"GET /issues/TEST-1/sharedFiles":           jsonBody(fixture.SharedFile.ListJSON),
	"POST /issues/TEST-1/sharedFiles":          jsonBody(fixture.SharedFile.ListJSON),
	"DELETE /issues/TEST-1/sharedFiles/454403": jsonBody(fixture.SharedFile.SingleJSON),

	// Notification
	"GET /notifications":                 jsonBody(fixture.Notification.ListJSON),
	"GET /notifications/count":           jsonBody(fixture.Notification.CountJSON),
	"POST /notifications/markAsRead":     jsonBody(fixture.Notification.ResetUnreadCountJSON),
	"POST /notifications/299/markAsRead": noContent(),

	// Priority
	"GET /priorities": jsonBody(fixture.Priority.ListJSON),

	// Project
	"GET /projects":         jsonBody(fixture.Project.ListJSON),
	"POST /projects":        jsonBody(fixture.Project.SingleJSON),
	"GET /projects/TEST":    jsonBody(fixture.Project.SingleJSON),
	"PATCH /projects/TEST":  jsonBody(fixture.Project.SingleJSON),
	"DELETE /projects/TEST": jsonBody(fixture.Project.SingleJSON),

	"GET /projects/TEST/activities": jsonBody(fixture.Activity.ListJSON),

	"GET /projects/TEST/administrators":    jsonBody(fixture.User.ListJSON),
	"POST /projects/TEST/administrators":   jsonBody(fixture.User.SingleJSON),
	"DELETE /projects/TEST/administrators": jsonBody(fixture.User.SingleJSON),

	"GET /projects/TEST/categories":       jsonBody(fixture.Category.ListJSON),
	"POST /projects/TEST/categories":      jsonBody(fixture.Category.SingleJSON),
	"PATCH /projects/TEST/categories/12":  updateName(fixture.Category.SingleJSON, "Bug"),
	"DELETE /projects/TEST/categories/12": jsonBody(fixture.Category.SingleJSON),

	"GET /projects/TEST/customFields":               jsonBody(fixture.CustomField.ListJSON),
	"POST /projects/TEST/customFields":              jsonBody(fixture.CustomField.SingleJSON),
	"PATCH /projects/TEST/customFields/1":           updateName(fixture.CustomField.SingleJSON, "Sprint"),
	"DELETE /projects/TEST/customFields/1":          jsonBody(fixture.CustomField.SingleJSON),
	"POST /projects/TEST/customFields/1/items":      jsonBody(fixture.CustomField.SingleJSON),
	"PATCH /projects/TEST/customFields/5/items/20":  updateName(fixture.CustomField.CheckBoxJSON, "Windows"),
	"DELETE /projects/TEST/customFields/1/items/10": jsonBody(fixture.CustomField.SingleJSON),

	"GET /projects/TEST/diskUsage": jsonBody(fixture.Project.DiskUsageJSON),

	"GET /projects/TEST/files/1":                binary("shared.png"),
	"GET /projects/TEST/files/metadata/design/": jsonBody(fixture.SharedFile.ListJSON),

	"GET /projects/TEST/image": binary("test.png"),

	"GET /projects/TEST/issueTypes":      jsonBody(fixture.IssueType.ListJSON),
	"POST /projects/TEST/issueTypes":     jsonBody(fixture.IssueType.SingleJSON),
	"PATCH /projects/TEST/issueTypes/1":  updateName(fixture.IssueType.SingleJSON, "Bug"),
	"DELETE /projects/TEST/issueTypes/1": jsonBody(fixture.IssueType.SingleJSON),

	"GET /projects/TEST/statuses":                      jsonBody(fixture.Status.ListJSON),
	"POST /projects/TEST/statuses":                     jsonBody(fixture.Status.SingleJSON),
	"PATCH /projects/TEST/statuses/101":                jsonBody(fixture.Status.SingleJSON),
	"DELETE /projects/TEST/statuses/101":               jsonBody(fixture.Status.SingleJSON),
	"PATCH /projects/TEST/statuses/updateDisplayOrder": jsonBody(fixture.Status.ListJSON),

	"GET /projects/TEST/teams":    jsonBody(fixture.Team.ListJSON),
	"POST /projects/TEST/teams":   jsonBody(fixture.Team.SingleJSON),
	"DELETE /projects/TEST/teams": jsonBody(fixture.Team.SingleJSON),

	"GET /projects/TEST/users":    jsonBody(fixture.User.ListJSON),
	"POST /projects/TEST/users":   jsonBody(fixture.User.SingleJSON),
	"DELETE /projects/TEST/users": jsonBody(fixture.User.SingleJSON),

	"GET /projects/TEST/versions":      jsonBody(fixture.Version.ListJSON),
	"POST /projects/TEST/versions":     jsonBody(fixture.Version.SingleJSON),
	"PATCH /projects/TEST/versions/1":  updateName(fixture.Version.SingleJSON, "Version 1.0"),
	"DELETE /projects/TEST/versions/1": jsonBody(fixture.Version.SingleJSON),

	"GET /projects/TEST/webhooks":      jsonBody(fixture.Webhook.ListJSON),
	"POST /projects/TEST/webhooks":     jsonBody(fixture.Webhook.AllEventJSON),
	"GET /projects/TEST/webhooks/1":    jsonBody(fixture.Webhook.AllEventJSON),
	"PATCH /projects/TEST/webhooks/1":  updateName(fixture.Webhook.AllEventJSON, "Example Webhook"),
	"DELETE /projects/TEST/webhooks/1": jsonBody(fixture.Webhook.AllEventJSON),

	// PullRequest
	"GET /projects/TEST/git/repositories/myrepo/pullRequests":       jsonBody(fixture.PullRequest.ListJSON),
	"POST /projects/TEST/git/repositories/myrepo/pullRequests":      jsonBody(fixture.PullRequest.SingleJSON),
	"GET /projects/TEST/git/repositories/myrepo/pullRequests/count": jsonBody(`{"count":2}`),
	"GET /projects/TEST/git/repositories/myrepo/pullRequests/1":     jsonBody(fixture.PullRequest.SingleJSON),
	"PATCH /projects/TEST/git/repositories/myrepo/pullRequests/1":   jsonBody(fixture.PullRequest.SingleJSON),

	"GET /projects/TEST/git/repositories/myrepo/pullRequests/1/attachments":      jsonBody(fixture.Attachment.ListJSON),
	"GET /projects/TEST/git/repositories/myrepo/pullRequests/1/attachments/2":    binary("A.png"),
	"DELETE /projects/TEST/git/repositories/myrepo/pullRequests/1/attachments/8": jsonBody(fixture.Attachment.SingleJSON),

	"GET /projects/TEST/git/repositories/myrepo/pullRequests/1/comments":       jsonBody(fixture.PullRequestComment.ListJSON),
	"POST /projects/TEST/git/repositories/myrepo/pullRequests/1/comments":      jsonBody(fixture.PullRequestComment.SingleJSON),
	"GET /projects/TEST/git/repositories/myrepo/pullRequests/1/comments/count": jsonBody(`{"count":2}`),
	"PATCH /projects/TEST/git/repositories/myrepo/pullRequests/1/comments/1":   jsonBody(fixture.PullRequestComment.SingleJSON),

	// RateLimit
	"GET /rateLimit": jsonBody(fixture.RateLimit.RateLimitJSON),

	// RecentlyViewed
	"GET /users/myself/recentlyViewedIssues":   jsonBody(fixture.RecentlyViewed.IssueListJSON),
	"POST /users/myself/recentlyViewedIssues":  jsonBody(fixture.RecentlyViewed.IssueSingleJSON),
	"GET /users/myself/recentlyViewedProjects": jsonBody(fixture.RecentlyViewed.ProjectListJSON),
	"GET /users/myself/recentlyViewedWikis":    jsonBody(fixture.RecentlyViewed.WikiListJSON),
	"POST /users/myself/recentlyViewedWikis":   jsonBody(fixture.RecentlyViewed.WikiSingleJSON),

	// GitRepository
	"GET /projects/TEST/git/repositories":     jsonBody(fixture.GitRepository.ListJSON),
	"GET /projects/TEST/git/repositories/foo": jsonBody(fixture.GitRepository.SingleJSON),

	// Resolution
	"GET /resolutions": jsonBody(fixture.Resolution.ListJSON),

	// Space
	"GET /activities/3153":    jsonBody(fixture.Activity.SingleJSON),
	"GET /space":              jsonBody(fixture.Space.SpaceJSON),
	"GET /space/activities":   jsonBody(fixture.Activity.ListJSON),
	"POST /space/attachment":  jsonBody(fixture.Attachment.UploadJSON),
	"GET /space/diskUsage":    jsonBody(fixture.Space.DiskUsageJSON),
	"GET /space/image":        binary("space.png"),
	"GET /space/licence":      jsonBody(fixture.Space.LicenceJSON),
	"GET /space/notification": jsonBody(fixture.Space.NotificationJSON),
	"PUT /space/notification": jsonBody(fixture.Space.NotificationJSON),

	// Star
	"POST /stars":      noContent(),
	"DELETE /stars/42": noContent(),

	// Team
	"GET /teams":        jsonBody(fixture.Team.ListJSON),
	"GET /teams/1":      jsonBody(fixture.Team.SingleJSON),
	"GET /teams/1/icon": binary("team.png"),

	// User
	"GET /users":      jsonBody(fixture.User.ListJSON),
	"POST /users":     jsonBody(fixture.User.SingleJSON),
	"GET /users/1":    jsonBody(fixture.User.SingleJSON),
	"PATCH /users/1":  jsonBody(fixture.User.SingleJSON),
	"DELETE /users/1": jsonBody(fixture.User.SingleJSON),

	"GET /users/1/activities": jsonBody(fixture.Activity.ListJSON),

	"GET /users/1/icon": binary("icon.png"),
	"GET /users/2/icon": redirect("https://cdn.example.com/icons/2.png"),
	"GET /icons/2.png":  binary("2.png"),

	"GET /users/1/stars":       jsonBody(fixture.Star.ListJSON),
	"GET /users/1/stars/count": jsonBody(fixture.Star.CountJSON),

	"GET /users/myself": jsonBody(fixture.User.SingleJSON),

	// Watching
	"GET /users/1/watchings":       jsonBody(fixture.Watching.ListJSON),
	"GET /users/1/watchings/count": jsonBody(fixture.Watching.CountJSON),
	"POST /watchings":              jsonBody(fixture.Watching.SingleJSON),
	"GET /watchings/1":             jsonBody(fixture.Watching.SingleJSON),
	"PATCH /watchings/1":           jsonBody(fixture.Watching.SingleJSON),
	"DELETE /watchings/1":          jsonBody(fixture.Watching.SingleJSON),
	"POST /watchings/1/markAsRead": noContent(),

	// Wiki
	"GET /wikis":       jsonBody(fixture.Wiki.ListJSON),
	"GET /wikis/tags":  jsonBody(`[{"id": 1, "name": "test"}]`),
	"POST /wikis":      jsonBody(fixture.Wiki.MinimumJSON),
	"GET /wikis/count": withRateLimit(jsonBody(`{"count": 5}`)),
	"GET /wikis/34":    jsonBody(fixture.Wiki.MinimumJSON),
	"PATCH /wikis/34":  jsonBody(fixture.Wiki.MinimumJSON),
	"DELETE /wikis/34": jsonBody(fixture.Wiki.MinimumJSON),

	"GET /wikis/34/attachments":      jsonBody(fixture.Attachment.ListJSON),
	"POST /wikis/34/attachments":     jsonBody(fixture.Attachment.ListJSON),
	"GET /wikis/34/attachments/2":    binary("A.png"),
	"DELETE /wikis/34/attachments/8": jsonBody(fixture.Attachment.SingleJSON),

	"GET /wikis/34/history": jsonBody(fixture.WikiHistory.ListJSON),

	"GET /wikis/34/sharedFiles":           jsonBody(fixture.SharedFile.ListJSON),
	"POST /wikis/34/sharedFiles":          jsonBody(fixture.SharedFile.ListJSON),
	"DELETE /wikis/34/sharedFiles/454403": jsonBody(fixture.SharedFile.SingleJSON),

	"GET /wikis/34/stars": jsonBody(fixture.Star.ListJSON),

	// Error responses
	"GET /wikis/1": mock.NewNotFoundDoFunc(),
	"GET /wikis/2": rateLimitedDoFunc,
	"GET /wikis/3": expiredTokenDoFunc,
}

// commentNotificationsJSON is the response body of the comment notification list.
const commentNotificationsJSON = `[{"id":25,"alreadyRead":false,"reason":2,"resourceAlreadyRead":false}]`

// rateLimitedDoFunc responds with HTTP 429 Too Many Requests and the
// X-RateLimit-* headers.
func rateLimitedDoFunc(_ *http.Request) (*http.Response, error) {
	resp := mock.NewErrorResponse(http.StatusTooManyRequests, `{"errors":[]}`)
	resp.Header = http.Header{}
	resp.Header.Set("X-RateLimit-Limit", "600")
	resp.Header.Set("X-RateLimit-Remaining", "0")
	resp.Header.Set("X-RateLimit-Reset", "1735689600")
	return resp, nil
}

// withRateLimit adds the X-RateLimit-* headers to the response of respond.
func withRateLimit(respond respondFunc) respondFunc {
	return func(req *http.Request) (*http.Response, error) {
		resp, err := respond(req)
		if err != nil {
			return nil, err
		}
		if resp.Header == nil {
			resp.Header = http.Header{}
		}
		resp.Header.Set("X-RateLimit-Limit", "600")
		resp.Header.Set("X-RateLimit-Remaining", "599")
		resp.Header.Set("X-RateLimit-Reset", "1735689600")
		return resp, nil
	}
}

// expiredTokenDoFunc responds with HTTP 401 Unauthorized and a Bearer error
// in the WWW-Authenticate header, as the API does for an expired OAuth 2.0
// access token.
func expiredTokenDoFunc(_ *http.Request) (*http.Response, error) {
	resp := mock.NewErrorResponse(http.StatusUnauthorized, "")
	resp.Header = http.Header{}
	resp.Header.Set("WWW-Authenticate", `Bearer error="invalid_token", error_description="The access token expired"`)
	return resp, nil
}

// userAgentPrinter is a Doer for ExampleWithUserAgent. It prints the first
// product token of the User-Agent header, which does not depend on the
// version of go-backlog, and responds with the space fixture.
type userAgentPrinter struct{}

func (userAgentPrinter) Do(req *http.Request) (*http.Response, error) {
	fmt.Println(strings.Fields(req.Header.Get("User-Agent"))[0])
	return jsonBody(fixture.Space.SpaceJSON)(req)
}

// respondFunc returns the response to a request sent by an Example function.
type respondFunc = func(*http.Request) (*http.Response, error)

// jsonBody responds with HTTP 200 and the given JSON body.
func jsonBody(body string) respondFunc {
	return mock.NewDoFunc(body)
}

// updateName responds with HTTP 200 and the given JSON body. When the request
// has a name parameter, the name oldName in the body is replaced with it, as the
// API does.
func updateName(body, oldName string) respondFunc {
	return func(req *http.Request) (*http.Response, error) {
		if err := req.ParseForm(); err != nil {
			return nil, err
		}
		updated := body
		if name := req.PostForm.Get("name"); name != "" {
			updated = strings.Replace(body, fmt.Sprintf(`"name": %q`, oldName), fmt.Sprintf(`"name": %q`, name), 1)
		}
		return jsonBody(updated)(req)
	}
}

// redirect returns a respondFunc that redirects to location, with the rate
// limit status of the request.
func redirect(location string) respondFunc {
	return func(*http.Request) (*http.Response, error) {
		header := http.Header{}
		header.Set("Location", location)
		header.Set("X-RateLimit-Limit", "60")
		header.Set("X-RateLimit-Remaining", "59")
		header.Set("X-RateLimit-Reset", "1735689600")
		return &http.Response{StatusCode: http.StatusSeeOther, Header: header, Body: http.NoBody}, nil
	}
}

// binary responds with HTTP 200 and a PNG file download with the given filename.
func binary(filename string) respondFunc {
	return mock.NewBinaryDoFunc(filename, "image/png", []byte("PNG"))
}

// noContent responds with HTTP 204 No Content.
func noContent() respondFunc {
	return mock.NewNoContentDoFunc()
}
