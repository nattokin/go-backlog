package backlog_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestRepositoryService(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(t *testing.T, req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"List": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Repository.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Repository.List(ctx, "TEST")
				require.NoError(t, err)
				assert.Equal(t, fixture.Repository.List, got)
			},
		},
		"List/error": {
			doFunc: mock.IgnoreT(mock.NewInternalServerErrorDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Repository.List(ctx, "TEST")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"One": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/git/repositories/foo", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Repository.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Repository.One(ctx, "TEST", "foo")
				require.NoError(t, err)
				assert.Equal(t, &fixture.Repository.Single, got)
			},
		},
		"One/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Repository.One(ctx, "TEST", "foo")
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
