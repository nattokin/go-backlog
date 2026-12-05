package backlog_test

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestPullRequestAttachmentService(t *testing.T) {
	t.Parallel()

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
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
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
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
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
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
				return tc.doFunc(t, req)
			})))
			require.NoError(t, err)
			tc.call(t, c)
		})
	}
}
