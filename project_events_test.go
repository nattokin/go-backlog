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

func TestProjectActivityService(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(t *testing.T, req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"List": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/activities", req.URL.Path)
				assert.Equal(t, url.Values{
					"count": {"10"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Activity.List(ctx, "TEST", c.Project.Activity.Option.WithCount(10))
				require.NoError(t, err)
				assert.Equal(t, fixture.Activity.List, got)
			},
		},
		"List/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Activity.List(ctx, "TEST")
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

func TestProjectWebhookService(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(t *testing.T, req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"List": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/webhooks", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Webhook.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Webhook.List(ctx, "TEST")
				require.NoError(t, err)
				assert.Equal(t, fixture.Webhook.List, got)
			},
		},
		"List/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Webhook.List(ctx, "TEST")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Create": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/webhooks", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":     {"notify"},
					"hookUrl":  {"https://example.com/webhook"},
					"allEvent": {"true"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Webhook.Create(
					ctx,
					"TEST",
					"notify",
					"https://example.com/webhook",
					c.Project.Webhook.Option.WithAllEvent(true),
				)
				require.NoError(t, err)
				assert.Equal(t, fixture.Webhook.AllEvent, got)
			},
		},
		"Create/activity-type-ids": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"hookUrl":           {"https://example.com/webhook"},
					"name":              {"notify"},
					"activityTypeIds[]": {"1", "2"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Webhook.ActivityTypesJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Webhook.Create(
					ctx,
					"TEST",
					"notify",
					"https://example.com/webhook",
					c.Project.Webhook.Option.WithActivityTypeIDs([]backlog.ActivityType{backlog.ActivityTypeIssueCreated, backlog.ActivityTypeIssueUpdated}),
				)
				require.NoError(t, err)
				assert.Equal(t, fixture.Webhook.ActivityTypes, got)
			},
		},
		"Create/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Webhook.Create(
					ctx,
					"TEST",
					"notify",
					"https://example.com/webhook",
					c.Project.Webhook.Option.WithAllEvent(true),
				)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"One": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/webhooks/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Webhook.One(ctx, "TEST", 1)
				require.NoError(t, err)
				assert.Equal(t, fixture.Webhook.AllEvent, got)
			},
		},
		"One/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Webhook.One(ctx, "TEST", 1)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Update": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/webhooks/1", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name": {"updated"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Webhook.Update(
					ctx,
					"TEST",
					1,
					c.Project.Webhook.Option.WithName("updated"),
				)
				require.NoError(t, err)
				assert.Equal(t, fixture.Webhook.AllEvent, got)
			},
		},
		"Update/activity-type-ids": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"activityTypeIds[]": {"1", "2"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Webhook.ActivityTypesJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Webhook.Update(
					ctx,
					"TEST",
					1,
					c.Project.Webhook.Option.WithActivityTypeIDs([]backlog.ActivityType{backlog.ActivityTypeIssueCreated, backlog.ActivityTypeIssueUpdated}),
				)
				require.NoError(t, err)
				assert.Equal(t, fixture.Webhook.ActivityTypes, got)
			},
		},
		"Update/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.Webhook.Update(
					ctx,
					"TEST",
					1,
					c.Project.Webhook.Option.WithName("updated"),
				)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Delete": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/webhooks/1", req.URL.Path)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.Webhook.AllEventJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Webhook.Delete(ctx, "TEST", 1)
				require.NoError(t, err)
				assert.Equal(t, fixture.Webhook.AllEvent, got)
			},
		},
		"Delete/error": {
			doFunc: mock.IgnoreT(mock.NewNotFoundDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.Webhook.Delete(ctx, "TEST", 1)
				require.Error(t, err)
				assert.Nil(t, got)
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

func TestProjectWebhookOptionService(t *testing.T) {
	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)

	s := c.Project.Webhook.Option

	cases := map[string]struct {
		option  backlog.RequestOption
		wantKey string
	}{
		"WithAllEvent": {
			option:  s.WithAllEvent(true),
			wantKey: option.ParamAllEvent.Value(),
		},
		"WithActivityTypeIDs": {
			option:  s.WithActivityTypeIDs([]backlog.ActivityType{backlog.ActivityTypeIssueCreated, backlog.ActivityTypeIssueUpdated}),
			wantKey: "activityTypeIds[]",
		},
		"WithHookURL": {
			option:  s.WithHookURL("https://example.com/webhook"),
			wantKey: option.ParamHookURL.Value(),
		},
		"WithName": {
			option:  s.WithName("notify"),
			wantKey: option.ParamName.Value(),
		},
		"WithDescription": {
			option:  s.WithDescription("desc"),
			wantKey: option.ParamDescription.Value(),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.wantKey, tc.option.Key())
		})
	}
}
