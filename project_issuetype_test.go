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

func TestProjectIssueTypeService(t *testing.T) {
	ctx := context.Background()

	cases := map[string]struct {
		doFunc func(req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"List": {
			doFunc: func(req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/issueTypes", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.IssueType.ListJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.IssueType.List(ctx, "TEST")
				require.NoError(t, err)
				assert.Len(t, got, 2)
				assert.Equal(t, 1, got[0].ID)
				assert.Equal(t, "Bug", got[0].Name)
				assert.Equal(t, "#e30000", got[0].Color)
				assert.Equal(t, fixture.IssueType.List, got)
			},
		},
		"List/error": {
			doFunc: mock.NewNotFoundDoFunc(),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.IssueType.List(ctx, "TEST")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Create": {
			doFunc: func(req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/issueTypes", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":  {"Bug"},
					"color": {"#e30000"},
				}, req.PostForm)
				return mock.NewResponse(fixture.IssueType.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.IssueType.Create(ctx, "TEST", "Bug", "#e30000")
				require.NoError(t, err)
				assert.Equal(t, 1, got.ID)
				assert.Equal(t, "Bug", got.Name)
				assert.Equal(t, "#e30000", got.Color)
			},
		},
		"Create/with-options": {
			doFunc: func(req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"color":               {"#e30000"},
					"name":                {"Bug"},
					"templateSummary":     {"default summary"},
					"templateDescription": {"default description"},
				}, req.PostForm)
				return mock.NewResponse(fixture.IssueType.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.IssueType.Create(ctx, "TEST", "Bug", "#e30000",
					c.Project.IssueType.Option.WithTemplateSummary("default summary"),
					c.Project.IssueType.Option.WithTemplateDescription("default description"),
				)
				require.NoError(t, err)
				assert.Equal(t, 1, got.ID)
				assert.Equal(t, "default summary", got.TemplateSummary)
				assert.Equal(t, "default description", got.TemplateDescription)
			},
		},
		"Create/error": {
			doFunc: mock.NewUnauthorizedDoFunc(),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.IssueType.Create(ctx, "TEST", "Bug", "#e30000")
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Update": {
			doFunc: func(req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/issueTypes/1", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name": {"Bug Updated"},
				}, req.PostForm)
				return mock.NewResponse(fixture.IssueType.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.IssueType.Update(ctx, "TEST", 1,
					c.Project.IssueType.Option.WithName("Bug Updated"),
				)
				require.NoError(t, err)
				assert.Equal(t, 1, got.ID)
			},
		},
		"Update/multiple-options": {
			doFunc: func(req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":                {"Bug Updated"},
					"color":               {"#990000"},
					"templateSummary":     {"new summary"},
					"templateDescription": {"new description"},
				}, req.PostForm)
				return mock.NewResponse(fixture.IssueType.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.IssueType.Update(ctx, "TEST", 1,
					c.Project.IssueType.Option.WithName("Bug Updated"),
					c.Project.IssueType.Option.WithColor("#990000"),
					c.Project.IssueType.Option.WithTemplateSummary("new summary"),
					c.Project.IssueType.Option.WithTemplateDescription("new description"),
				)
				require.NoError(t, err)
				assert.Equal(t, 1, got.ID)
			},
		},
		"Update/error": {
			doFunc: mock.NewNotFoundDoFunc(),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.IssueType.Update(ctx, "TEST", 1,
					c.Project.IssueType.Option.WithName("Bug Updated"),
				)
				require.Error(t, err)
				var target *backlog.APIResponseError
				assert.True(t, errors.As(err, &target))
			},
		},
		"Delete": {
			doFunc: func(req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/issueTypes/1", req.URL.Path)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Equal(t, url.Values{
					"substituteIssueTypeId": {"2"},
				}, form)
				return mock.NewResponse(fixture.IssueType.SingleJSON), nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				got, err := c.Project.IssueType.Delete(ctx, "TEST", 1, 2)
				require.NoError(t, err)
				assert.Equal(t, 1, got.ID)
			},
		},
		"Delete/error": {
			doFunc: mock.NewNotFoundDoFunc(),
			call: func(t *testing.T, c *backlog.Client) {
				_, err := c.Project.IssueType.Delete(ctx, "TEST", 1, 2)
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
