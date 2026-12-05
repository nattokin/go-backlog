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

func TestWikiService(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(t *testing.T, req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"List": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/wikis", req.URL.Path)
				assert.Equal(t, url.Values{
					"projectIdOrKey": {"TEST"},
					"keyword":        {"backlog"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Wiki.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Wiki.List(ctx, "TEST", c.Wiki.Option.WithKeyword("backlog"))
				require.NoError(t, err)
				assert.Equal(t, fixture.Wiki.List, got)
			},
		},
		"List/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Wiki.List(ctx, "TEST")
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
		"Count": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/wikis/count", req.URL.Path)
				assert.Equal(t, url.Values{
					"projectIdOrKey": {"TEST"},
				}, req.URL.Query())
				return mock.NewResponse(`{"count": 34}`), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Wiki.Count(ctx, "TEST")
				require.NoError(t, err)
				assert.Equal(t, 34, got)
			},
		},
		"Count/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Wiki.Count(ctx, "TEST")
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
		"Tags": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/wikis/tags", req.URL.Path)
				assert.Equal(t, url.Values{
					"projectIdOrKey": {"TEST"},
				}, req.URL.Query())
				return mock.NewResponse(`[{"id": 1, "name": "tag1"}]`), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Wiki.Tags(ctx, "TEST")
				require.NoError(t, err)
				assert.Len(t, got, 1)
				assert.Equal(t, 1, got[0].ID)
				assert.Equal(t, "tag1", got[0].Name)
			},
		},
		"Tags/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Wiki.Tags(ctx, "TEST")
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
		"One": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/wikis/34", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Wiki.MaximumJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Wiki.One(ctx, 34)
				require.NoError(t, err)
				assert.Equal(t, &fixture.Wiki.Maximum, got)
			},
		},
		"One/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Wiki.One(ctx, 34)
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
		"Create": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/wikis", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"projectId":  {"56"},
					"name":       {"Test Wiki"},
					"content":    {"content"},
					"mailNotify": {"true"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Wiki.MinimumJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Wiki.Create(ctx, 56, "Test Wiki", "content", c.Wiki.Option.WithMailNotify(true))
				require.NoError(t, err)
				assert.Equal(t, &fixture.Wiki.Minimum, got)
			},
		},
		"Create/error": {
			doFunc: mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Wiki.Create(ctx, 56, "Test Wiki", "content")
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
		"Update": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/wikis/34", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name": {"New Name"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Wiki.MaximumJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Wiki.Update(ctx, 34, c.Wiki.Option.WithName("New Name"))
				require.NoError(t, err)
				assert.Equal(t, &fixture.Wiki.Maximum, got)
			},
		},
		"Update/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Wiki.Update(ctx, 34, c.Wiki.Option.WithName("New Name"))
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
		"Delete": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/wikis/34", req.URL.Path)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Equal(t, url.Values{
					"mailNotify": {"true"},
				}, form)
				return mock.NewResponse(fixture.Wiki.MaximumJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Wiki.Delete(ctx, 34, c.Wiki.Option.WithMailNotify(true))
				require.NoError(t, err)
				assert.Equal(t, &fixture.Wiki.Maximum, got)
			},
		},
		"Delete/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Wiki.Delete(ctx, 34)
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

func TestWikiOptionService(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	s := c.Wiki.Option

	cases := map[string]struct {
		option  backlog.RequestOption
		wantKey string
	}{
		"WithKeyword": {
			option:  s.WithKeyword("backlog"),
			wantKey: option.ParamKeyword.Value(),
		},
		"WithContent": {
			option:  s.WithContent("Wiki page content"),
			wantKey: option.ParamContent.Value(),
		},
		"WithName": {
			option:  s.WithName("How to Use Backlog"),
			wantKey: option.ParamName.Value(),
		},
		"WithMailNotify": {
			option:  s.WithMailNotify(true),
			wantKey: option.ParamMailNotify.Value(),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.wantKey, tc.option.Key())
		})
	}
}
