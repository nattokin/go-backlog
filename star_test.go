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
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestStarService_Add(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc  func(t *testing.T, req *http.Request) (*http.Response, error)
		call    func(t *testing.T, c *backlog.Client)
		wantErr bool
	}{
		"success-issueId": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/stars", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, "1", req.FormValue("issueId"))
				return &http.Response{
					StatusCode: http.StatusNoContent,
					Body:       http.NoBody,
				}, nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				err := c.Star.Add(ctx, c.Star.Option.WithIssueID(1))
				require.NoError(t, err)
			},
		},
		"success-commentId": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, "5", req.FormValue("commentId"))
				return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				err := c.Star.Add(ctx, c.Star.Option.WithCommentID(5))
				require.NoError(t, err)
			},
		},
		"success-wikiId": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, "10", req.FormValue("wikiId"))
				return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				err := c.Star.Add(ctx, c.Star.Option.WithWikiID(10))
				require.NoError(t, err)
			},
		},
		"success-pullRequestId": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, "3", req.FormValue("pullRequestId"))
				return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				err := c.Star.Add(ctx, c.Star.Option.WithPullRequestID(3))
				require.NoError(t, err)
			},
		},
		"success-pullRequestCommentId": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, "7", req.FormValue("pullRequestCommentId"))
				return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				err := c.Star.Add(ctx, c.Star.Option.WithPullRequestCommentID(7))
				require.NoError(t, err)
			},
		},
		"error-api": {
			doFunc: mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				err := c.Star.Add(ctx, c.Star.Option.WithIssueID(1))
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var doer *mock.Doer
			if tc.doFunc != nil {
				doer = &mock.Doer{DoFunc: func(req *http.Request) (*http.Response, error) {
					return tc.doFunc(t, req)
				}}
			} else {
				doer = &mock.Doer{DoFunc: mock.NewUnexpectedDoFunc(t)}
			}

			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(doer))
			require.NoError(t, err)
			tc.call(t, c)
		})
	}
}

func TestStarService_Remove(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		starID  int
		doFunc  func(t *testing.T, req *http.Request) (*http.Response, error)
		wantErr bool
	}{
		"success": {
			starID: 42,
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
		},
		"error-invalid-id": {
			starID:  0,
			wantErr: true,
		},
		"error-api": {
			starID:  1,
			doFunc:  mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var doer *mock.Doer
			if tc.doFunc != nil {
				doer = &mock.Doer{DoFunc: func(req *http.Request) (*http.Response, error) {
					return tc.doFunc(t, req)
				}}
			} else {
				doer = &mock.Doer{DoFunc: mock.NewUnexpectedDoFunc(t)}
			}

			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(doer))
			require.NoError(t, err)

			err = c.Star.Remove(ctx, tc.starID)

			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}
