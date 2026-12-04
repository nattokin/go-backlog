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

func TestPullRequestService(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(t *testing.T, req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"List": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo/pullRequests", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.PullRequest.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.PullRequest.List(ctx, "TEST", "repo")
				require.NoError(t, err)
				assert.Equal(t, fixture.PullRequest.List, got)
			},
		},
		"List/with-options": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo/pullRequests", req.URL.Path)
				assert.Equal(t, url.Values{
					"statusId[]": {"1", "2"},
					"count":      {"10"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.PullRequest.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.PullRequest.List(ctx, "TEST", "repo",
					c.PullRequest.Option.WithStatusIDs([]backlog.PullRequestStatusType{backlog.PullRequestStatusTypeOpen, backlog.PullRequestStatusTypeClosed}),
					c.PullRequest.Option.WithCount(10),
				)
				require.NoError(t, err)
				assert.Equal(t, fixture.PullRequest.List, got)
			},
		},
		"List/error": {
			doFunc: mock.IgnoreT(mock.NewInternalServerErrorDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.PullRequest.List(ctx, "TEST", "repo")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		// All: verifies that count/offset are sent correctly and model conversion works.
		// Call-time validation error propagation is verified in All/error.
		// Pagination logic and HTTP-error cases are covered in internal/domain/pullrequest tests.
		"All": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo/pullRequests", req.URL.Path)
				assert.Equal(t, url.Values{
					"count":  {"100"},
					"offset": {"0"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.PullRequest.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				seq, err := c.PullRequest.All(ctx, "TEST", "repo", 100)
				require.NoError(t, err)
				var got []*backlog.PullRequest
				for pr, err := range seq {
					require.NoError(t, err)
					got = append(got, pr)
				}
				assert.Equal(t, fixture.PullRequest.List, got)
			},
		},
		"All/break": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo/pullRequests", req.URL.Path)
				assert.Equal(t, url.Values{
					"count":  {"100"},
					"offset": {"0"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.PullRequest.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				seq, err := c.PullRequest.All(ctx, "TEST", "repo", 100)
				require.NoError(t, err)
				var got []*backlog.PullRequest
				for pr, err := range seq {
					require.NoError(t, err)
					got = append(got, pr)
					break
				}
				assert.Equal(t, fixture.PullRequest.List[:1], got)
			},
		},
		"All/error": {
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.PullRequest.All(ctx, "TEST", "repo", 0)
				require.Error(t, err)
				var target *backlog.ValidationError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Count": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo/pullRequests/count", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(`{"count":5}`), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.PullRequest.Count(ctx, "TEST", "repo")
				require.NoError(t, err)
				assert.Equal(t, 5, got)
			},
		},
		"Count/with-options": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo/pullRequests/count", req.URL.Path)
				assert.Equal(t, url.Values{
					"statusId[]": {"1"},
				}, req.URL.Query())
				return mock.NewResponse(`{"count":3}`), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.PullRequest.Count(ctx, "TEST", "repo",
					c.PullRequest.Option.WithStatusIDs([]backlog.PullRequestStatusType{backlog.PullRequestStatusTypeOpen}),
				)
				require.NoError(t, err)
				assert.Equal(t, 3, got)
			},
		},
		"Count/error": {
			doFunc: mock.IgnoreT(mock.NewInternalServerErrorDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.PullRequest.Count(ctx, "TEST", "repo")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"One": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo/pullRequests/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.PullRequest.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.PullRequest.One(ctx, "TEST", "repo", 1)
				require.NoError(t, err)
				assert.Equal(t, &fixture.PullRequest.Single, got)
			},
		},
		"One/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.PullRequest.One(ctx, "TEST", "repo", 1)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Create": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo/pullRequests", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"summary":     {"new PR"},
					"description": {"details"},
					"base":        {"main"},
					"branch":      {"feature/foo"},
				}, req.PostForm)
				return mock.NewCreatedResponse(fixture.PullRequest.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.PullRequest.Create(ctx, "TEST", "repo", "new PR", "details", "main", "feature/foo")
				require.NoError(t, err)
				assert.Equal(t, &fixture.PullRequest.Single, got)
			},
		},
		"Create/with-options": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo/pullRequests", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"base":             {"main"},
					"branch":           {"feature/foo"},
					"description":      {""},
					"summary":          {"new PR"},
					"assigneeId":       {"5"},
					"notifiedUserId[]": {"10", "20"},
				}, req.PostForm)
				return mock.NewCreatedResponse(fixture.PullRequest.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.PullRequest.Create(ctx, "TEST", "repo", "new PR", "", "main", "feature/foo",
					c.PullRequest.Option.WithAssigneeID(5),
					c.PullRequest.Option.WithNotifiedUserIDs([]int{10, 20}),
				)
				require.NoError(t, err)
				assert.Equal(t, &fixture.PullRequest.Single, got)
			},
		},
		"Create/error": {
			doFunc: mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.PullRequest.Create(ctx, "TEST", "repo", "new PR", "", "main", "feature/foo")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Update": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo/pullRequests/1", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"summary": {"Updated summary"},
				}, req.PostForm)
				return mock.NewResponse(fixture.PullRequest.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.PullRequest.Update(ctx, "TEST", "repo", 1, c.PullRequest.Option.WithSummary("Updated summary"))
				require.NoError(t, err)
				assert.Equal(t, &fixture.PullRequest.Single, got)
			},
		},
		"Update/with-options": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo/pullRequests/1", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"summary": {"Updated summary"},
					"comment": {"a note"},
				}, req.PostForm)
				return mock.NewResponse(fixture.PullRequest.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.PullRequest.Update(ctx, "TEST", "repo", 1,
					c.PullRequest.Option.WithSummary("Updated summary"),
					c.PullRequest.Option.WithComment("a note"),
				)
				require.NoError(t, err)
				assert.Equal(t, &fixture.PullRequest.Single, got)
			},
		},
		"Update/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.PullRequest.Update(ctx, "TEST", "repo", 1, c.PullRequest.Option.WithSummary("Updated summary"))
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

func TestPullRequestAttachmentService(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(t *testing.T, req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"List": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo/pullRequests/1/attachments", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Attachment.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.PullRequest.Attachment.List(ctx, "TEST", "repo", 1)
				require.NoError(t, err)
				assert.Equal(t, fixture.Attachment.List, got)
			},
		},
		"List/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.PullRequest.Attachment.List(ctx, "TEST", "repo", 1)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Delete": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo/pullRequests/1/attachments/8", req.URL.Path)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.Attachment.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.PullRequest.Attachment.Delete(ctx, "TEST", "repo", 1, 8)
				require.NoError(t, err)
				assert.Equal(t, fixture.Attachment.Single, got)
			},
		},
		"Delete/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.PullRequest.Attachment.Delete(ctx, "TEST", "repo", 1, 8)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Download": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/repo1/pullRequests/5/attachments/30", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewBinaryResponse("patch.diff", "text/plain", []byte("DIFF")), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.PullRequest.Attachment.Download(ctx, "TEST", "repo1", 5, 30)
				require.NoError(t, err)
				require.NotNil(t, got)
				assert.Equal(t, "patch.diff", got.Filename)
				assert.Equal(t, "text/plain", got.ContentType)
				body, err := io.ReadAll(got.Body)
				require.NoError(t, err)
				assert.Equal(t, []byte("DIFF"), body)
				got.Body.Close()
			},
		},
		"Download/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.PullRequest.Attachment.Download(ctx, "TEST", "repo1", 5, 30)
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

func TestPullRequestStarService(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(t *testing.T, req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"Add": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/stars", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, "2", req.FormValue("pullRequestId"))
				return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				err := c.PullRequest.Star.Add(ctx, 2)
				require.NoError(t, err)
			},
		},
		"Add/error": {
			doFunc: mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				err := c.PullRequest.Star.Add(ctx, 2)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Remove": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/stars/42", req.URL.Path)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Empty(t, form)
				return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				err := c.PullRequest.Star.Remove(ctx, 42)
				require.NoError(t, err)
			},
		},
		"Remove/error": {
			doFunc: mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				err := c.PullRequest.Star.Remove(ctx, 42)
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

func TestPullRequestOptionService(t *testing.T) {
	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	s := c.PullRequest.Option

	cases := map[string]struct {
		option  backlog.RequestOption
		wantKey string
	}{
		"WithAssigneeID":      {option: s.WithAssigneeID(1), wantKey: option.ParamAssigneeID.Value()},
		"WithAssigneeIDs":     {option: s.WithAssigneeIDs([]int{1}), wantKey: option.ParamAssigneeIDs.Value()},
		"WithAttachmentIDs":   {option: s.WithAttachmentIDs([]int{1}), wantKey: option.ParamAttachmentIDs.Value()},
		"WithComment":         {option: s.WithComment("note"), wantKey: option.ParamComment.Value()},
		"WithCount":           {option: s.WithCount(20), wantKey: option.ParamCount.Value()},
		"WithCreatedUserIDs":  {option: s.WithCreatedUserIDs([]int{1}), wantKey: option.ParamCreatedUserIDs.Value()},
		"WithDescription":     {option: s.WithDescription("desc"), wantKey: option.ParamDescription.Value()},
		"WithIssueID":         {option: s.WithIssueID(1), wantKey: option.ParamIssueID.Value()},
		"WithIssueIDs":        {option: s.WithIssueIDs([]int{1}), wantKey: option.ParamIssueIDs.Value()},
		"WithNotifiedUserIDs": {option: s.WithNotifiedUserIDs([]int{1}), wantKey: option.ParamNotifiedUserIDs.Value()},
		"WithOffset":          {option: s.WithOffset(0), wantKey: option.ParamOffset.Value()},
		"WithStatusIDs":       {option: s.WithStatusIDs([]backlog.PullRequestStatusType{backlog.PullRequestStatusTypeOpen}), wantKey: option.ParamStatusIDs.Value()},
		"WithSummary":         {option: s.WithSummary("summary"), wantKey: option.ParamSummary.Value()},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.wantKey, tc.option.Key())
		})
	}
}

func TestPullRequestStatus_Is(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		status *backlog.PullRequestStatus
		t      backlog.PullRequestStatusType
		want   bool
	}{
		"match": {
			status: &backlog.PullRequestStatus{ID: 3, Name: "Merged"},
			t:      backlog.PullRequestStatusTypeMerged,
			want:   true,
		},
		"mismatch": {
			status: &backlog.PullRequestStatus{ID: 1, Name: "Open"},
			t:      backlog.PullRequestStatusTypeMerged,
			want:   false,
		},
		"nil": {
			status: nil,
			t:      backlog.PullRequestStatusTypeOpen,
			want:   false,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, tc.status.Is(tc.t))
		})
	}
}
