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
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestProjectVersionService(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"List": {
			doFunc: func(req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/versions", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Version.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Version.List(ctx, "TEST")
				require.NoError(t, err)
				assert.Len(t, got, 2)
				assert.Equal(t, fixture.Version.Single.ID, got[0].ID)
			},
		},
		"List/error": {
			doFunc: mock.NewNotFoundDoFunc(),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Version.List(ctx, "TEST")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Create": {
			doFunc: func(req *http.Request) (*http.Response, error) {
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
				assert.Equal(t, fixture.Version.Single.ID, got.ID)
				assert.Equal(t, fixture.Version.Single.StartDate, got.StartDate)
				assert.Equal(t, fixture.Version.Single.ReleaseDueDate, got.ReleaseDueDate)
			},
		},
		"Create/error": {
			doFunc: mock.NewUnauthorizedDoFunc(),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Version.Create(ctx, "TEST", "v1.0.0")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Update": {
			doFunc: func(req *http.Request) (*http.Response, error) {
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
				assert.Equal(t, fixture.Version.Single.ID, got.ID)
			},
		},
		"Update/error": {
			doFunc: mock.NewNotFoundDoFunc(),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Version.Update(
					ctx,
					"TEST",
					1,
					c.Project.Version.Option.WithName("v1.0.1"),
				)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Delete": {
			doFunc: func(req *http.Request) (*http.Response, error) {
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
				require.NotNil(t, got)
				assert.Equal(t, fixture.Version.Single.ID, got.ID)
			},
		},
		"Delete/error": {
			doFunc: mock.NewNotFoundDoFunc(),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Version.Delete(ctx, "TEST", 1)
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
				backlog.WithDoer(&mock.Doer{DoFunc: tc.doFunc}),
			)
			require.NoError(t, err)
			tc.call(t, c)
		})
	}
}

func TestProjectStatusService(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"List": {
			doFunc: func(req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/statuses", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Status.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Status.List(ctx, "TEST")
				require.NoError(t, err)
				assert.Len(t, got, 2)
				assert.Equal(t, fixture.Status.Single.ID, got[0].ID)
				assert.Equal(t, fixture.Status.Single.Name, got[0].Name)
				assert.Equal(t, fixture.Status.Single.Color, got[0].Color)
			},
		},
		"List/error": {
			doFunc: mock.NewNotFoundDoFunc(),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Status.List(ctx, "TEST")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Create": {
			doFunc: func(req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/statuses", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":  {"Open"},
					"color": {"#ed8077"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Status.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Status.Create(ctx, "TEST", "Open", "#ed8077")
				require.NoError(t, err)
				assert.Equal(t, fixture.Status.Single.ID, got.ID)
				assert.Equal(t, fixture.Status.Single.Name, got.Name)
				assert.Equal(t, fixture.Status.Single.Color, got.Color)
			},
		},
		"Create/error": {
			doFunc: mock.NewUnauthorizedDoFunc(),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Status.Create(ctx, "TEST", "Open", "#ed8077")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Update": {
			doFunc: func(req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/statuses/1", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":  {"Closed"},
					"color": {"#f5ab35"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Status.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Status.Update(
					ctx,
					"TEST",
					1,
					c.Project.Status.Option.WithName("Closed"),
					c.Project.Status.Option.WithColor("#f5ab35"),
				)
				require.NoError(t, err)
				assert.Equal(t, fixture.Status.Single.ID, got.ID)
			},
		},
		"Update/error": {
			doFunc: mock.NewNotFoundDoFunc(),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Status.Update(
					ctx,
					"TEST",
					1,
					c.Project.Status.Option.WithName("Closed"),
				)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Delete": {
			doFunc: func(req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/statuses/1", req.URL.Path)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Equal(t, url.Values{
					"substituteStatusId": {"2"},
				}, form)
				return mock.NewResponse(fixture.Status.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Status.Delete(ctx, "TEST", 1, 2)
				require.NoError(t, err)
				assert.Equal(t, fixture.Status.Single.ID, got.ID)
			},
		},
		"Delete/error": {
			doFunc: mock.NewNotFoundDoFunc(),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Status.Delete(ctx, "TEST", 1, 2)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"UpdateOrder": {
			doFunc: func(req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/statuses/updateDisplayOrder", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"statusId[]": {"2", "1"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Status.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Status.UpdateOrder(ctx, "TEST", []int{2, 1})
				require.NoError(t, err)
				assert.Len(t, got, 2)
			},
		},
		"UpdateOrder/error": {
			doFunc: mock.NewNotFoundDoFunc(),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Status.UpdateOrder(ctx, "TEST", []int{2, 1})
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(&mock.Doer{DoFunc: tc.doFunc}))
			require.NoError(t, err)
			tc.call(t, c)
		})
	}
}

func TestProjectStatusOptionService(t *testing.T) {
	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)

	s := c.Project.Status.Option

	cases := map[string]struct {
		option  backlog.RequestOption
		wantKey string
	}{
		"WithColor": {
			option:  s.WithColor("#ed8077"),
			wantKey: option.ParamColor.Value(),
		},
		"WithName": {
			option:  s.WithName("Open"),
			wantKey: option.ParamName.Value(),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.wantKey, tc.option.Key())
		})
	}
}

func TestProjectVersionOptionService(t *testing.T) {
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
