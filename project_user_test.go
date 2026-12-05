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

func TestProjectUserService(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(t *testing.T, req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"List": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/users", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.User.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.User.List(ctx, "TEST")
				require.NoError(t, err)
				assert.Equal(t, fixture.User.List, got)
			},
		},
		"List/with-option": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/users", req.URL.Path)
				assert.Equal(t, url.Values{
					"excludeGroupMembers": {"true"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.User.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.User.List(ctx, "TEST", c.Project.User.Option.WithExcludeGroupMembers(true))
				require.NoError(t, err)
				assert.Equal(t, fixture.User.List, got)
			},
		},
		"List/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.User.List(ctx, "TEST")
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
		"Add": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/users", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"userId": {"1"},
				}, req.PostForm)
				return mock.NewResponse(fixture.User.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.User.Add(ctx, "TEST", 1)
				require.NoError(t, err)
				assert.Equal(t, fixture.User.Single, got)
			},
		},
		"Add/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.User.Add(ctx, "TEST", 1)
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
		"Remove": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/users", req.URL.Path)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Equal(t, url.Values{
					"userId": {"1"},
				}, form)
				return mock.NewResponse(fixture.User.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.User.Remove(ctx, "TEST", 1)
				require.NoError(t, err)
				assert.Equal(t, fixture.User.Single, got)
			},
		},
		"Remove/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.User.Remove(ctx, "TEST", 1)
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
		"AddAdmin": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/administrators", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"userId": {"1"},
				}, req.PostForm)
				return mock.NewResponse(fixture.User.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.User.AddAdmin(ctx, "TEST", 1)
				require.NoError(t, err)
				assert.Equal(t, fixture.User.Single, got)
			},
		},
		"AddAdmin/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.User.AddAdmin(ctx, "TEST", 1)
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
		"Admins": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/administrators", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.User.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.User.Admins(ctx, "TEST")
				require.NoError(t, err)
				assert.Equal(t, fixture.User.List, got)
			},
		},
		"Admins/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.User.Admins(ctx, "TEST")
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
		"RemoveAdmin": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/administrators", req.URL.Path)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Equal(t, url.Values{
					"userId": {"1"},
				}, form)
				return mock.NewResponse(fixture.User.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.User.RemoveAdmin(ctx, "TEST", 1)
				require.NoError(t, err)
				assert.Equal(t, fixture.User.Single, got)
			},
		},
		"RemoveAdmin/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.User.RemoveAdmin(ctx, "TEST", 1)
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
