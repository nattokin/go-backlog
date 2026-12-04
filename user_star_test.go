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

func TestUserStarService(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(t *testing.T, req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"List": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/users/1/stars", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Star.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.User.Star.List(ctx, 1)
				require.NoError(t, err)
				assert.Equal(t, fixture.Star.List, got)
			},
		},
		"List/with-options": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/users/1/stars", req.URL.Path)
				assert.Equal(t, url.Values{
					"count": {"5"},
					"minId": {"100"},
					"maxId": {"200"},
					"order": {"asc"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Star.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				o := c.User.Star.Option
				got, err := c.User.Star.List(ctx, 1,
					o.WithCount(5),
					o.WithMinID(100),
					o.WithMaxID(200),
					o.WithOrder(backlog.OrderAsc),
				)
				require.NoError(t, err)
				assert.Equal(t, fixture.Star.List, got)
			},
		},
		"List/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.User.Star.List(ctx, 1)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Count": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/users/1/stars/count", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Star.CountJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.User.Star.Count(ctx, 1)
				require.NoError(t, err)
				assert.Equal(t, 42, got)
			},
		},
		"Count/with-options": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/users/1/stars/count", req.URL.Path)
				assert.Equal(t, url.Values{
					"since": {"2024-01-01"},
					"until": {"2024-12-31"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Star.CountJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				o := c.User.Star.Option
				got, err := c.User.Star.Count(ctx, 1,
					o.WithSince("2024-01-01"),
					o.WithUntil("2024-12-31"),
				)
				require.NoError(t, err)
				assert.Equal(t, 42, got)
			},
		},
		"Count/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.User.Star.Count(ctx, 1)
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

func TestUserStarOptionService(t *testing.T) {
	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := c.User.Star.Option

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
			"with-min-id": {
				option:    o.WithMinID(10),
				key:       option.ParamMinID.Value(),
				wantValue: 10,
			},
			"with-max-id": {
				option:    o.WithMaxID(99),
				key:       option.ParamMaxID.Value(),
				wantValue: 99,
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
			"with-since": {
				option:    o.WithSince("2024-01-01"),
				key:       option.ParamSince.Value(),
				wantValue: "2024-01-01",
			},
			"with-until": {
				option:    o.WithUntil("2024-12-31"),
				key:       option.ParamUntil.Value(),
				wantValue: "2024-12-31",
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
