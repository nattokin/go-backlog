package backlog_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestResponseHeader_RateLimitStatus(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		header http.Header
		want   *backlog.RateLimitStatus
	}{
		"documented": {
			header: http.Header{
				"X-Ratelimit-Limit":     {"150"},
				"X-Ratelimit-Remaining": {"142"},
				"X-Ratelimit-Reset":     {"1605484860"},
			},
			want: &backlog.RateLimitStatus{
				Limit:     150,
				Remaining: 142,
				Reset:     backlog.Timestamp{Time: time.Unix(1605484860, 0).UTC()},
			},
		},
		"missing": {
			header: http.Header{"X-Ratelimit-Limit": {"150"}},
		},
		"zero-value": {},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			h := backlog.ResponseHeader{Header: tc.header}

			assert.Equal(t, tc.want, h.RateLimitStatus())
		})
	}
}

// newHeaderClient returns a Client whose responses have the status code and
// body given, with the header X-Test: ok.
func newHeaderClient(t *testing.T, statusCode int, body string) *backlog.Client {
	t.Helper()

	c, err := backlog.NewClient(
		"https://example.backlog.com", "apiKey",
		backlog.WithDoer(mock.NewDoer(t, func(*http.Request) (*http.Response, error) {
			resp := mock.NewErrorResponse(statusCode, body)
			resp.Header = http.Header{}
			resp.Header.Set("X-Test", "ok")
			return resp, nil
		})),
	)
	require.NoError(t, err)

	return c
}

func TestCaptureHeader(t *testing.T) {
	t.Parallel()

	c := newHeaderClient(t, http.StatusOK, `[]`)

	var h backlog.ResponseHeader
	_, err := c.Wiki.List(t.Context(), "PRJ", c.Wiki.Option.WithKeyword("design"), backlog.CaptureHeader(&h))

	require.NoError(t, err)
	assert.Equal(t, "ok", h.Get("X-Test"))
}

func TestCaptureHeader_errorResponse(t *testing.T) {
	t.Parallel()

	c := newHeaderClient(t, http.StatusTooManyRequests, `{"errors":[]}`)

	var h backlog.ResponseHeader
	_, err := c.Wiki.List(t.Context(), "PRJ", backlog.CaptureHeader(&h))

	mock.ErrorAs[*backlog.APIResponseError]()(t, err)
	assert.Equal(t, "ok", h.Get("X-Test"))
}

func TestCaptureHeader_twice(t *testing.T) {
	t.Parallel()

	c := newHeaderClient(t, http.StatusOK, `[]`)

	var h1, h2 backlog.ResponseHeader
	_, err := c.Wiki.List(t.Context(), "PRJ", backlog.CaptureHeader(&h1), backlog.CaptureHeader(&h2))

	require.NoError(t, err)
	assert.Equal(t, "ok", h1.Get("X-Test"))
	assert.Equal(t, "ok", h2.Get("X-Test"))
}

func TestCaptureHeader_nil(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient(
		"https://example.backlog.com", "apiKey",
		backlog.WithDoer(mock.NewDoer(t, mock.NewUnexpectedDoFunc(t))),
	)
	require.NoError(t, err)

	_, err = c.Wiki.List(t.Context(), "PRJ", backlog.CaptureHeader(nil))

	var ve *backlog.ValidationError
	require.ErrorAs(t, err, &ve)
	assert.Equal(t, "h", ve.Target())
	assert.Equal(t, "CaptureHeader: invalid h: must not be nil", ve.Message())
}

// TestCaptureHeader_everyMethod checks that every method passes the option
// down to the HTTP call. The headers are stored before the body is decoded,
// so the body of the response does not matter.
func TestCaptureHeader_everyMethod(t *testing.T) {
	t.Parallel()

	methods := map[string]func(c *backlog.Client, opts ...backlog.RequestOption){
		"Issue.All": func(c *backlog.Client, opts ...backlog.RequestOption) {
			seq, err := c.Issue.All(t.Context(), 1, opts...)
			if err != nil {
				return
			}
			for range seq {
				break
			}
		},
		"Issue.Attachment.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Attachment.Delete(t.Context(), "PRJ-1", 1, opts...)
		},
		"Issue.Attachment.Download": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Attachment.Download(t.Context(), "PRJ-1", 1, opts...)
		},
		"Issue.Attachment.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Attachment.List(t.Context(), "PRJ-1", opts...)
		},
		"Issue.Comment.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Comment.Add(t.Context(), "PRJ-1", "text", opts...)
		},
		"Issue.Comment.Count": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Comment.Count(t.Context(), "PRJ-1", opts...)
		},
		"Issue.Comment.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Comment.Delete(t.Context(), "PRJ-1", 1, opts...)
		},
		"Issue.Comment.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Comment.List(t.Context(), "PRJ-1", opts...)
		},
		"Issue.Comment.Notifications": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Comment.Notifications(t.Context(), "PRJ-1", 1, opts...)
		},
		"Issue.Comment.Notify": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Comment.Notify(t.Context(), "PRJ-1", 1, []int{1}, opts...)
		},
		"Issue.Comment.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Comment.One(t.Context(), "PRJ-1", 1, opts...)
		},
		"Issue.Comment.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Comment.Update(t.Context(), "PRJ-1", 1, "text", opts...)
		},
		"Issue.Count": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Count(t.Context(), opts...)
		},
		"Issue.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Create(t.Context(), 1, "text", 1, 1, opts...)
		},
		"Issue.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Delete(t.Context(), "PRJ-1", opts...)
		},
		"Issue.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.List(t.Context(), opts...)
		},
		"Issue.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.One(t.Context(), "PRJ-1", opts...)
		},
		"Issue.Participants": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Participants(t.Context(), "PRJ-1", opts...)
		},
		"Issue.SharedFile.Link": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.SharedFile.Link(t.Context(), "PRJ-1", []int{1}, opts...)
		},
		"Issue.SharedFile.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.SharedFile.List(t.Context(), "PRJ-1", opts...)
		},
		"Issue.SharedFile.Unlink": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.SharedFile.Unlink(t.Context(), "PRJ-1", 1, opts...)
		},
		"Issue.Star.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.Issue.Star.Add(t.Context(), 1, opts...)
		},
		"Issue.Star.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.Issue.Star.Remove(t.Context(), 1, opts...)
		},
		"Issue.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Issue.Update(t.Context(), "PRJ-1", c.Issue.Option.WithSummary("summary"), opts...)
		},
		"Notification.Count": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Notification.Count(t.Context(), opts...)
		},
		"Notification.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Notification.List(t.Context(), opts...)
		},
		"Notification.MarkAsRead": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.Notification.MarkAsRead(t.Context(), 1, opts...)
		},
		"Notification.ResetUnreadCount": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Notification.ResetUnreadCount(t.Context(), opts...)
		},
		"Priority.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Priority.List(t.Context(), opts...)
		},
		"Project.Activity.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Activity.List(t.Context(), "PRJ", opts...)
		},
		"Project.Category.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Category.Create(t.Context(), "PRJ", "text", opts...)
		},
		"Project.Category.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Category.Delete(t.Context(), "PRJ", 1, opts...)
		},
		"Project.Category.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Category.List(t.Context(), "PRJ", opts...)
		},
		"Project.Category.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Category.Update(t.Context(), "PRJ", 1, "text", opts...)
		},
		"Project.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Create(t.Context(), "PRJ", "text", opts...)
		},
		"Project.CustomField.AddListItem": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.CustomField.AddListItem(t.Context(), "PRJ", 1, "text", opts...)
		},
		"Project.CustomField.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.CustomField.Create(t.Context(), "PRJ", backlog.CustomFieldTypeText, "text", opts...)
		},
		"Project.CustomField.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.CustomField.Delete(t.Context(), "PRJ", 1, opts...)
		},
		"Project.CustomField.DeleteListItem": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.CustomField.DeleteListItem(t.Context(), "PRJ", 1, 1, opts...)
		},
		"Project.CustomField.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.CustomField.List(t.Context(), "PRJ", opts...)
		},
		"Project.CustomField.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.CustomField.Update(t.Context(), "PRJ", 1, c.Project.CustomField.Option.WithName("name"), opts...)
		},
		"Project.CustomField.UpdateListItem": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.CustomField.UpdateListItem(t.Context(), "PRJ", 1, 1, "text", opts...)
		},
		"Project.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Delete(t.Context(), "PRJ", opts...)
		},
		"Project.DiskUsage": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.DiskUsage(t.Context(), "PRJ", opts...)
		},
		"Project.Icon": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Icon(t.Context(), "PRJ", opts...)
		},
		"Project.IssueType.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.IssueType.Create(t.Context(), "PRJ", "text", "#e30000", opts...)
		},
		"Project.IssueType.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.IssueType.Delete(t.Context(), "PRJ", 1, 1, opts...)
		},
		"Project.IssueType.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.IssueType.List(t.Context(), "PRJ", opts...)
		},
		"Project.IssueType.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.IssueType.Update(t.Context(), "PRJ", 1, c.Project.IssueType.Option.WithName("name"), opts...)
		},
		"Project.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.List(t.Context(), opts...)
		},
		"Project.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.One(t.Context(), "PRJ", opts...)
		},
		"Project.SharedFile.Download": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.SharedFile.Download(t.Context(), "PRJ", 1, opts...)
		},
		"Project.SharedFile.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.SharedFile.List(t.Context(), "PRJ", "text", opts...)
		},
		"Project.Status.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Status.Create(t.Context(), "PRJ", "text", "#e30000", opts...)
		},
		"Project.Status.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Status.Delete(t.Context(), "PRJ", 1, 1, opts...)
		},
		"Project.Status.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Status.List(t.Context(), "PRJ", opts...)
		},
		"Project.Status.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Status.Update(t.Context(), "PRJ", 1, c.Project.Status.Option.WithName("name"), opts...)
		},
		"Project.Status.UpdateOrder": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Status.UpdateOrder(t.Context(), "PRJ", []int{1}, opts...)
		},
		"Project.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Update(t.Context(), "PRJ", c.Project.Option.WithName("name"), opts...)
		},
		"Project.User.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.User.Add(t.Context(), "PRJ", 1, opts...)
		},
		"Project.User.AddAdmin": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.User.AddAdmin(t.Context(), "PRJ", 1, opts...)
		},
		"Project.User.Admins": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.User.Admins(t.Context(), "PRJ", opts...)
		},
		"Project.User.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.User.List(t.Context(), "PRJ", opts...)
		},
		"Project.User.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.User.Remove(t.Context(), "PRJ", 1, opts...)
		},
		"Project.User.RemoveAdmin": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.User.RemoveAdmin(t.Context(), "PRJ", 1, opts...)
		},
		"Project.Version.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Version.Create(t.Context(), "PRJ", "text", opts...)
		},
		"Project.Version.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Version.Delete(t.Context(), "PRJ", 1, opts...)
		},
		"Project.Version.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Version.List(t.Context(), "PRJ", opts...)
		},
		"Project.Version.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Version.Update(t.Context(), "PRJ", 1, c.Project.Version.Option.WithName("name"), opts...)
		},
		"Project.Webhook.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Webhook.Create(t.Context(), "PRJ", "text", "text", opts...)
		},
		"Project.Webhook.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Webhook.Delete(t.Context(), "PRJ", 1, opts...)
		},
		"Project.Webhook.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Webhook.List(t.Context(), "PRJ", opts...)
		},
		"Project.Webhook.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Webhook.One(t.Context(), "PRJ", 1, opts...)
		},
		"Project.Webhook.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Project.Webhook.Update(t.Context(), "PRJ", 1, c.Project.Webhook.Option.WithName("name"), opts...)
		},
		"PullRequest.All": func(c *backlog.Client, opts ...backlog.RequestOption) {
			seq, err := c.PullRequest.All(t.Context(), "PRJ", "repo", 1, opts...)
			if err != nil {
				return
			}
			for range seq {
				break
			}
		},
		"PullRequest.Attachment.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Attachment.Delete(t.Context(), "PRJ", "repo", 1, 1, opts...)
		},
		"PullRequest.Attachment.Download": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Attachment.Download(t.Context(), "PRJ", "repo", 1, 1, opts...)
		},
		"PullRequest.Attachment.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Attachment.List(t.Context(), "PRJ", "repo", 1, opts...)
		},
		"PullRequest.Comment.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Comment.Add(t.Context(), "PRJ", "repo", 1, "text", opts...)
		},
		"PullRequest.Comment.Count": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Comment.Count(t.Context(), "PRJ", "repo", 1, opts...)
		},
		"PullRequest.Comment.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Comment.List(t.Context(), "PRJ", "repo", 1, opts...)
		},
		"PullRequest.Comment.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Comment.Update(t.Context(), "PRJ", "repo", 1, 1, "text", opts...)
		},
		"PullRequest.Count": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Count(t.Context(), "PRJ", "repo", opts...)
		},
		"PullRequest.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Create(t.Context(), "PRJ", "repo", "text", "text", "text", "text", opts...)
		},
		"PullRequest.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.List(t.Context(), "PRJ", "repo", opts...)
		},
		"PullRequest.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.One(t.Context(), "PRJ", "repo", 1, opts...)
		},
		"PullRequest.Star.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.PullRequest.Star.Add(t.Context(), 1, opts...)
		},
		"PullRequest.Star.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.PullRequest.Star.Remove(t.Context(), 1, opts...)
		},
		"PullRequest.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.PullRequest.Update(t.Context(), "PRJ", "repo", 1, c.PullRequest.Option.WithSummary("summary"), opts...)
		},
		"RecentlyViewed.AddIssue": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.RecentlyViewed.AddIssue(t.Context(), "PRJ-1", opts...)
		},
		"RecentlyViewed.AddWiki": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.RecentlyViewed.AddWiki(t.Context(), 1, opts...)
		},
		"RecentlyViewed.Issues": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.RecentlyViewed.Issues(t.Context(), opts...)
		},
		"RecentlyViewed.Projects": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.RecentlyViewed.Projects(t.Context(), opts...)
		},
		"RecentlyViewed.Wikis": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.RecentlyViewed.Wikis(t.Context(), opts...)
		},
		"Repository.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Repository.List(t.Context(), "PRJ", opts...)
		},
		"Repository.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Repository.One(t.Context(), "PRJ", "repo", opts...)
		},
		"Resolution.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Resolution.List(t.Context(), opts...)
		},
		"Space.Activity.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Space.Activity.List(t.Context(), opts...)
		},
		"Space.Activity.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Space.Activity.One(t.Context(), 1, opts...)
		},
		"Space.Attachment.Upload": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Space.Attachment.Upload(t.Context(), "file.txt", strings.NewReader("data"), opts...)
		},
		"Space.DiskUsage": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Space.DiskUsage(t.Context(), opts...)
		},
		"Space.Icon": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Space.Icon(t.Context(), opts...)
		},
		"Space.Info": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Space.Info(t.Context(), opts...)
		},
		"Space.Notification": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Space.Notification(t.Context(), opts...)
		},
		"Space.UpdateNotification": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Space.UpdateNotification(t.Context(), "text", opts...)
		},
		"Star.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.Star.Add(t.Context(), c.Star.Option.WithIssueID(1), opts...)
		},
		"Star.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.Star.Remove(t.Context(), 1, opts...)
		},
		"User.Activity.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.User.Activity.List(t.Context(), 1, opts...)
		},
		"User.Icon": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.User.Icon(t.Context(), 1, opts...)
		},
		"User.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.User.List(t.Context(), opts...)
		},
		"User.Me": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.User.Me(t.Context(), opts...)
		},
		"User.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.User.One(t.Context(), 1, opts...)
		},
		"User.Star.Count": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.User.Star.Count(t.Context(), 1, opts...)
		},
		"User.Star.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.User.Star.List(t.Context(), 1, opts...)
		},
		"Watching.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Watching.Add(t.Context(), "PRJ-1", opts...)
		},
		"Watching.Count": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Watching.Count(t.Context(), 1, opts...)
		},
		"Watching.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Watching.Delete(t.Context(), 1, opts...)
		},
		"Watching.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Watching.List(t.Context(), 1, opts...)
		},
		"Watching.MarkAsRead": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.Watching.MarkAsRead(t.Context(), 1, opts...)
		},
		"Watching.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Watching.One(t.Context(), 1, opts...)
		},
		"Watching.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Watching.Update(t.Context(), 1, "text", opts...)
		},
		"Wiki.Attachment.Attach": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Attachment.Attach(t.Context(), 1, []int{1}, opts...)
		},
		"Wiki.Attachment.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Attachment.Delete(t.Context(), 1, 1, opts...)
		},
		"Wiki.Attachment.Download": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Attachment.Download(t.Context(), 1, 1, opts...)
		},
		"Wiki.Attachment.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Attachment.List(t.Context(), 1, opts...)
		},
		"Wiki.Count": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Count(t.Context(), "PRJ", opts...)
		},
		"Wiki.Create": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Create(t.Context(), 1, "text", "text", opts...)
		},
		"Wiki.Delete": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Delete(t.Context(), 1, opts...)
		},
		"Wiki.History.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.History.List(t.Context(), 1, opts...)
		},
		"Wiki.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.List(t.Context(), "PRJ", opts...)
		},
		"Wiki.One": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.One(t.Context(), 1, opts...)
		},
		"Wiki.SharedFile.Link": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.SharedFile.Link(t.Context(), 1, []int{1}, opts...)
		},
		"Wiki.SharedFile.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.SharedFile.List(t.Context(), 1, opts...)
		},
		"Wiki.SharedFile.Unlink": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.SharedFile.Unlink(t.Context(), 1, 1, opts...)
		},
		"Wiki.Star.Add": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.Wiki.Star.Add(t.Context(), 1, opts...)
		},
		"Wiki.Star.List": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Star.List(t.Context(), 1, opts...)
		},
		"Wiki.Star.Remove": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_ = c.Wiki.Star.Remove(t.Context(), 1, opts...)
		},
		"Wiki.Tags": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Tags(t.Context(), "PRJ", opts...)
		},
		"Wiki.Update": func(c *backlog.Client, opts ...backlog.RequestOption) {
			_, _ = c.Wiki.Update(t.Context(), 1, c.Wiki.Option.WithName("name"), opts...)
		},
	}

	for name, call := range methods {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c := newHeaderClient(t, http.StatusOK, `{}`)

			var h backlog.ResponseHeader
			call(c, backlog.CaptureHeader(&h))

			assert.Equal(t, "ok", h.Get("X-Test"))
		})
	}
}
