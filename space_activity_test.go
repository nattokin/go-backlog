package backlog_test

import (
	"context"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestSpaceActivityService(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(t *testing.T, req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"List": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/space/activities", req.URL.Path)
				assert.Equal(t, url.Values{
					"count": {"20"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Space.Activity.List(ctx, c.Space.Activity.Option.WithCount(20))
				require.NoError(t, err)
				assert.Equal(t, fixture.Activity.List, got)
			},
		},
		"List/error": {
			doFunc: mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Space.Activity.List(ctx)
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
		"One": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/activities/3153", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Activity.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Space.Activity.One(ctx, 3153)
				require.NoError(t, err)
				assert.Equal(t, fixture.Activity.Single, got)
			},
		},
		"One/error-invalid-id": {
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Space.Activity.One(ctx, 0)
				require.Error(t, err)
			},
		},
		"One/error-api": {
			doFunc: mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Space.Activity.One(ctx, 1)
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					return tc.doFunc(t, req)
				}
			}

			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)
			tc.call(t, c)
		})
	}
}
