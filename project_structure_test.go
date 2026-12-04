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
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestProjectCategoryService(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(t *testing.T, req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"List": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/categories", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Category.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Category.List(ctx, "TEST")
				require.NoError(t, err)
				assert.Equal(t, fixture.Category.List, got)
			},
		},
		"List/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Category.List(ctx, "TEST")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Create": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/categories", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name": {"Bug"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Category.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Category.Create(ctx, "TEST", "Bug")
				require.NoError(t, err)
				assert.Equal(t, fixture.Category.Single, got)
			},
		},
		"Create/error": {
			doFunc: mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Category.Create(ctx, "TEST", "Bug")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Update": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/categories/12", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name": {"Bug Fixed"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Category.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Category.Update(ctx, "TEST", 12, "Bug Fixed")
				require.NoError(t, err)
				assert.Equal(t, fixture.Category.Single, got)
			},
		},
		"Update/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Category.Update(ctx, "TEST", 12, "Bug Fixed")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Delete": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/categories/12", req.URL.Path)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.Category.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Category.Delete(ctx, "TEST", 12)
				require.NoError(t, err)
				assert.Equal(t, fixture.Category.Single, got)
			},
		},
		"Delete/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Category.Delete(ctx, "TEST", 12)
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

func TestProjectSharedFileService(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(t *testing.T, req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"List": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/files/metadata/design/", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.SharedFile.List(ctx, "TEST", "/design/")
				require.NoError(t, err)
				assert.Equal(t, fixture.SharedFile.List, got)
			},
		},
		"List/root": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/files/metadata/", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.SharedFile.List(ctx, "TEST", "/")
				require.NoError(t, err)
				assert.Equal(t, fixture.SharedFile.List, got)
			},
		},
		"List/non-ascii-dirPath": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/files/metadata/%E8%B3%87%E6%96%99/a%20b/", req.URL.EscapedPath())
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.SharedFile.List(ctx, "TEST", "/資料/a b/")
				require.NoError(t, err)
				assert.Equal(t, fixture.SharedFile.List, got)
			},
		},
		"List/with-options": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/files/metadata/design/", req.URL.Path)
				assert.Equal(t, url.Values{
					"order":  {"asc"},
					"offset": {"10"},
					"count":  {"1000"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.SharedFile.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.SharedFile.List(ctx, "TEST", "/design/",
					c.Project.SharedFile.Option.WithOrder(backlog.OrderAsc),
					c.Project.SharedFile.Option.WithOffset(10),
					c.Project.SharedFile.Option.WithCount(1000),
				)
				require.NoError(t, err)
				assert.Equal(t, fixture.SharedFile.List, got)
			},
		},
		"List/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.SharedFile.List(ctx, "TEST", "/design/")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Download": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/files/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewBinaryResponse("image.png", "image/png", []byte("PNG")), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.SharedFile.Download(ctx, "TEST", 1)
				require.NoError(t, err)
				require.NotNil(t, got)
				assert.Equal(t, "image.png", got.Filename)
				assert.Equal(t, "image/png", got.ContentType)
				body, err := io.ReadAll(got.Body)
				require.NoError(t, err)
				assert.Equal(t, []byte("PNG"), body)
				got.Body.Close()
			},
		},
		"Download/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.User.Icon(ctx, 1)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, err := backlog.NewClient(
				"https://example.backlog.com",
				"apiKey",
				backlog.WithDoer(&mock.Doer{DoFunc: func(req *http.Request) (*http.Response, error) {
					return tc.doFunc(t, req)
				}}),
			)
			require.NoError(t, err)
			tc.call(t, c)
		})
	}
}

func TestProjectUserService(t *testing.T) {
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
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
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
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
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
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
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
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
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
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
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
