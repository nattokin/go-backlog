package backlog_test

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestRecentlyViewedService(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(t *testing.T, req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"Issues": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/users/myself/recentlyViewedIssues", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.RecentlyViewed.IssueListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.RecentlyViewed.Issues(ctx)
				require.NoError(t, err)
				assert.Equal(t, fixture.RecentlyViewed.IssueList, got)
			},
		},
		"Issues/with-options": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"count":  {"5"},
					"offset": {"10"},
					"order":  {"asc"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.RecentlyViewed.IssueListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				o := c.RecentlyViewed.Option
				got, err := c.RecentlyViewed.Issues(ctx,
					o.WithCount(5),
					o.WithOffset(10),
					o.WithOrder(backlog.OrderAsc),
				)
				require.NoError(t, err)
				assert.Equal(t, fixture.RecentlyViewed.IssueList, got)
			},
		},
		"Issues/error": {
			doFunc: mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.RecentlyViewed.Issues(ctx)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"AddIssue": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/users/myself/recentlyViewedIssues", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "application/x-www-form-urlencoded", req.Header.Get("Content-Type"))
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{"issueIdOrKey": {"1"}}, req.PostForm)
				return mock.NewResponse(fixture.RecentlyViewed.IssueSingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.RecentlyViewed.AddIssue(ctx, "1")
				require.NoError(t, err)
				assert.Equal(t, fixture.RecentlyViewed.IssueSingle, got)
			},
		},
		"AddIssue/key": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/users/myself/recentlyViewedIssues", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "application/x-www-form-urlencoded", req.Header.Get("Content-Type"))
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{"issueIdOrKey": {"TEST-42"}}, req.PostForm)
				return mock.NewResponse(`{"id":42,"issueKey":"TEST-42"}`), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.RecentlyViewed.AddIssue(ctx, "TEST-42")
				require.NoError(t, err)
				assert.Equal(t, 42, got.ID)
				assert.Equal(t, "TEST-42", got.IssueKey)
			},
		},
		"AddIssue/invalid": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				t.Error("invalid identifier reached the HTTP transport")
				return nil, errors.New("unexpected request")
			},
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.RecentlyViewed.AddIssue(ctx, "")
				require.Error(t, err)
				var target *backlog.ValidationError
				assert.ErrorAs(t, err, &target)
			},
		},
		"AddIssue/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.RecentlyViewed.AddIssue(ctx, "1")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Projects": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/users/myself/recentlyViewedProjects", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.RecentlyViewed.ProjectListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.RecentlyViewed.Projects(ctx)
				require.NoError(t, err)
				assert.Equal(t, fixture.RecentlyViewed.ProjectList, got)
			},
		},
		"Projects/error": {
			doFunc: mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.RecentlyViewed.Projects(ctx)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Wikis": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/users/myself/recentlyViewedWikis", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.RecentlyViewed.WikiListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.RecentlyViewed.Wikis(ctx)
				require.NoError(t, err)
				assert.Equal(t, fixture.RecentlyViewed.WikiList, got)
			},
		},
		"Wikis/error": {
			doFunc: mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.RecentlyViewed.Wikis(ctx)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"AddWiki": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/users/myself/recentlyViewedWikis", req.URL.Path)
				assert.Equal(t, "application/x-www-form-urlencoded", req.Header.Get("Content-Type"))
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{"wikiId": {"10"}}, req.PostForm)
				return mock.NewResponse(fixture.RecentlyViewed.WikiSingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.RecentlyViewed.AddWiki(ctx, 10)
				require.NoError(t, err)
				assert.Equal(t, fixture.RecentlyViewed.WikiSingle, got)
			},
		},
		"AddWiki/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.RecentlyViewed.AddWiki(ctx, 10)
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

func TestRecentlyViewedOptionService(t *testing.T) {
	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := c.RecentlyViewed.Option

	// --- Integer options ------------------------------------------------------------
	t.Run("integer-options", func(t *testing.T) {
		cases := map[string]struct {
			option    backlog.RequestOption
			key       string
			wantValue int
		}{
			"with-count": {
				option:    o.WithCount(20),
				key:       option.ParamCount.Value(),
				wantValue: 20,
			},
			"with-offset": {
				option:    o.WithOffset(10),
				key:       option.ParamOffset.Value(),
				wantValue: 10,
			},
		}

		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				form := url.Values{}
				err := tc.option.Set(form)
				require.NoError(t, err)
				assert.Equal(t, strconv.Itoa(tc.wantValue), form.Get(tc.key))
			})
		}
	})

	// --- String options -------------------------------------------------------------
	t.Run("string-options", func(t *testing.T) {
		cases := map[string]struct {
			option    backlog.RequestOption
			key       string
			wantValue string
		}{
			"with-order-asc": {
				option:    o.WithOrder(backlog.OrderAsc),
				key:       option.ParamOrder.Value(),
				wantValue: "asc",
			},
			"with-order-desc": {
				option:    o.WithOrder(backlog.OrderDesc),
				key:       option.ParamOrder.Value(),
				wantValue: "desc",
			},
		}

		for name, tc := range cases {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				form := url.Values{}
				err := tc.option.Set(form)
				require.NoError(t, err)
				assert.Equal(t, tc.wantValue, form.Get(tc.key))
			})
		}
	})
}
