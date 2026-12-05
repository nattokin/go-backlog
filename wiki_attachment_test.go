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

func TestWikiAttachmentService(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(t *testing.T, req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"Attach": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/wikis/34/attachments", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"attachmentId[]": {"2", "5"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Attachment.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Wiki.Attachment.Attach(ctx, 34, []int{2, 5})
				require.NoError(t, err)
				assert.Equal(t, fixture.Attachment.List, got)
			},
		},
		"Attach/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Wiki.Attachment.Attach(ctx, 34, []int{2, 5})
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
		"List": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/wikis/34/attachments", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Attachment.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Wiki.Attachment.List(ctx, 34)
				require.NoError(t, err)
				assert.Equal(t, fixture.Attachment.List, got)
			},
		},
		"List/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Wiki.Attachment.List(ctx, 34)
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
		"Delete": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/wikis/34/attachments/8", req.URL.Path)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.Attachment.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Wiki.Attachment.Delete(ctx, 34, 8)
				require.NoError(t, err)
				assert.Equal(t, fixture.Attachment.Single, got)
			},
		},
		"Delete/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Wiki.Attachment.Delete(ctx, 34, 8)
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
		"Download": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/wikis/1/attachments/20", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewBinaryResponse("doc.pdf", "application/pdf", []byte("PDF")), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Wiki.Attachment.Download(ctx, 1, 20)
				require.NoError(t, err)
				require.NotNil(t, got)
				assert.Equal(t, "doc.pdf", got.Filename)
				assert.Equal(t, "application/pdf", got.ContentType)
				body, err := io.ReadAll(got.Body)
				require.NoError(t, err)
				assert.Equal(t, []byte("PDF"), body)
				got.Body.Close()
			},
		},
		"Download/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Wiki.Attachment.Download(ctx, 1, 20)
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
