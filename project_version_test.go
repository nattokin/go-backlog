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
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestProjectVersionService(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(t *testing.T, req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"List": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/versions", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Version.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Version.List(ctx, "TEST")
				require.NoError(t, err)
				assert.Equal(t, fixture.Version.List, got)
			},
		},
		"List/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Version.List(ctx, "TEST")
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
		"Create": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/versions", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":        {"v1.0.0"},
					"description": {"first release"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Version.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Version.Create(
					ctx,
					"TEST",
					"v1.0.0",
					c.Project.Version.Option.WithDescription("first release"),
				)
				require.NoError(t, err)
				assert.Equal(t, fixture.Version.Single, got)
			},
		},
		"Create/error": {
			doFunc: mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Version.Create(ctx, "TEST", "v1.0.0")
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
		"Update": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/versions/1", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name": {"v1.0.1"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Version.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Version.Update(
					ctx,
					"TEST",
					1,
					c.Project.Version.Option.WithName("v1.0.1"),
				)
				require.NoError(t, err)
				assert.Equal(t, fixture.Version.Single, got)
			},
		},
		"Update/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Version.Update(
					ctx,
					"TEST",
					1,
					c.Project.Version.Option.WithName("v1.0.1"),
				)
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
		"Delete": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/versions/1", req.URL.Path)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.Version.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Version.Delete(ctx, "TEST", 1)
				require.NoError(t, err)
				assert.Equal(t, fixture.Version.Single, got)
			},
		},
		"Delete/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Version.Delete(ctx, "TEST", 1)
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, err := backlog.NewClient(
				"https://example.backlog.com",
				"apiKey",
				backlog.WithDoer(mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
					return tc.doFunc(t, req)
				})),
			)
			require.NoError(t, err)
			tc.call(t, c)
		})
	}
}

func TestProjectVersionOptionService(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)

	s := c.Project.Version.Option

	cases := map[string]struct {
		option  backlog.RequestOption
		wantKey string
	}{
		"WithArchived": {
			option:  s.WithArchived(true),
			wantKey: option.ParamArchived.Value(),
		},
		"WithDescription": {
			option:  s.WithDescription("desc"),
			wantKey: option.ParamDescription.Value(),
		},
		"WithName": {
			option:  s.WithName("v1.0.0"),
			wantKey: option.ParamName.Value(),
		},
		"WithReleaseDueDate": {
			option:  s.WithReleaseDueDate("2024-03-15"),
			wantKey: option.ParamReleaseDueDate.Value(),
		},
		"WithStartDate": {
			option:  s.WithStartDate("2024-03-15"),
			wantKey: option.ParamStartDate.Value(),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.wantKey, tc.option.Key())
		})
	}
}
