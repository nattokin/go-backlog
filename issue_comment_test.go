package backlog_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestIssueCommentService(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(t *testing.T, req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"List": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1/comments", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Comment.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Issue.Comment.List(ctx, "PRJ-1")
				require.NoError(t, err)
				assert.Equal(t, fixture.Comment.List, got)
			},
		},
		"List/with-options": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1/comments", req.URL.Path)
				assert.Equal(t, url.Values{
					"count": {"20"},
					"order": {"asc"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Comment.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Issue.Comment.List(ctx, "PRJ-1",
					c.Issue.Comment.Option.WithCount(20),
					c.Issue.Comment.Option.WithOrder(backlog.OrderAsc),
				)
				require.NoError(t, err)
				assert.Equal(t, fixture.Comment.List, got)
			},
		},
		"List/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Issue.Comment.List(ctx, "PRJ-1")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Add": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1/comments", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"content": {"This is a comment."},
				}, req.PostForm)
				return mock.NewCreatedResponse(fixture.Comment.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Issue.Comment.Add(ctx, "PRJ-1", "This is a comment.")
				require.NoError(t, err)
				assert.Equal(t, fixture.Comment.Single, got)
			},
		},
		"Add/with-options": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1/comments", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"content":          {"Notifying users."},
					"notifiedUserId[]": {"5", "6"},
				}, req.PostForm)
				return mock.NewCreatedResponse(fixture.Comment.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Issue.Comment.Add(ctx, "PRJ-1", "Notifying users.",
					c.Issue.Comment.Option.WithNotifiedUserIDs([]int{5, 6}),
				)
				require.NoError(t, err)
				assert.Equal(t, fixture.Comment.Single, got)
			},
		},
		"Add/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Issue.Comment.Add(ctx, "PRJ-1", "This is a comment.")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Count": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1/comments/count", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(`{"count":7}`), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Issue.Comment.Count(ctx, "PRJ-1")
				require.NoError(t, err)
				assert.Equal(t, 7, got)
			},
		},
		"Count/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Issue.Comment.Count(ctx, "PRJ-1")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"One": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1/comments/42", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Comment.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Issue.Comment.One(ctx, "PRJ-1", 42)
				require.NoError(t, err)
				assert.Equal(t, fixture.Comment.Single, got)
			},
		},
		"One/issue-fields": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.Comment.IssueSingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Issue.Comment.One(ctx, "PRJ-1", 6586)
				require.NoError(t, err)
				assert.Equal(t, fixture.Comment.IssueSingle, got)
			},
		},
		"One/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Issue.Comment.One(ctx, "PRJ-1", 42)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Delete": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1/comments/42", req.URL.Path)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.Comment.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Issue.Comment.Delete(ctx, "PRJ-1", 42)
				require.NoError(t, err)
				assert.Equal(t, fixture.Comment.Single, got)
			},
		},
		"Delete/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Issue.Comment.Delete(ctx, "PRJ-1", 42)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Update": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1/comments/42", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"content": {"Updated content."},
				}, req.PostForm)
				return mock.NewResponse(fixture.Comment.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Issue.Comment.Update(ctx, "PRJ-1", 42, "Updated content.")
				require.NoError(t, err)
				assert.Equal(t, fixture.Comment.Single, got)
			},
		},
		"Update/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Issue.Comment.Update(ctx, "PRJ-1", 42, "Updated content.")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Notifications": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1/comments/42/notifications", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(`[{"id":1},{"id":2}]`), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Issue.Comment.Notifications(ctx, "PRJ-1", 42)
				require.NoError(t, err)
				assert.Len(t, got, 2)
				assert.Equal(t, 1, got[0].ID)
				assert.Equal(t, 2, got[1].ID)
			},
		},
		"Notifications/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Issue.Comment.Notifications(ctx, "PRJ-1", 42)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Notify": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1/comments/42/notifications", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"notifiedUserId[]": {"5", "6"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Comment.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Issue.Comment.Notify(ctx, "PRJ-1", 42, []int{5, 6})
				require.NoError(t, err)
				assert.Equal(t, fixture.Comment.Single, got)
			},
		},
		"Notify/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Issue.Comment.Notify(ctx, "PRJ-1", 42, []int{5, 6})
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(&mock.Doer{DoFunc: func(req *http.Request) (*http.Response, error) {
				return tc.doFunc(t, req)
			}}))
			require.NoError(t, err)
			tc.call(t, c)
		})
	}
}

func TestIssueCommentOptionService(t *testing.T) {
	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	s := c.Issue.Comment.Option

	cases := map[string]struct {
		option  backlog.RequestOption
		wantKey string
	}{
		"WithCount":           {option: s.WithCount(20), wantKey: option.ParamCount.Value()},
		"WithMaxID":           {option: s.WithMaxID(100), wantKey: option.ParamMaxID.Value()},
		"WithMinID":           {option: s.WithMinID(10), wantKey: option.ParamMinID.Value()},
		"WithOrder":           {option: s.WithOrder(backlog.OrderAsc), wantKey: option.ParamOrder.Value()},
		"WithNotifiedUserIDs": {option: s.WithNotifiedUserIDs([]int{1}), wantKey: option.ParamNotifiedUserIDs.Value()},
		"WithAttachmentIDs":   {option: s.WithAttachmentIDs([]int{1}), wantKey: option.ParamAttachmentIDs.Value()},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.wantKey, tc.option.Key())
		})
	}
}
