package backlog_test

import (
	"context"
	"encoding/json"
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

func TestProjectService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Project.Option

	cases := map[string]struct {
		opts   []backlog.RequestOption
		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.Project
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-option": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Project.ListJSON), nil
			},
			want: fixture.Project.List,
		},
		"success-with-options": {
			opts: []backlog.RequestOption{o.WithAll(false), o.WithArchived(true)},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"all":      {"false"},
					"archived": {"true"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Project.ListJSON), nil
			},
			want: fixture.Project.List,
		},
		"success-empty": {
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.Project{},
		},

		"error-validation-opt-single": {
			opts:                  []backlog.RequestOption{&failingCheckOption{key: option.ParamArchived.Value()}},
			wantValidationTargets: []string{"archived"},
		},

		"error-nil-option-with-valid-values": {
			opts:        []backlog.RequestOption{o.WithAll(true), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			opts:        []backlog.RequestOption{o.WithTextFormattingRule(backlog.TextFormattingRuleBacklog), nil},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed": {
			opts:        []backlog.RequestOption{o.WithTextFormattingRule(backlog.TextFormattingRuleBacklog)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamAll.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Project.List(ctx, tc.opts...)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestProjectService_One(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string
		doFunc         func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Project
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-key": {
			projectIDOrKey: "TEST",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Project.SingleJSON), nil
			},
			want: fixture.Project.Single,
		},
		"success-id": {
			projectIDOrKey: "6",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/projects/6", req.URL.Path)
				return mock.NewResponse(fixture.Project.SingleJSON), nil
			},
			want: fixture.Project.Single,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			wantValidationTargets: []string{"projectIDOrKey"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Project.One(ctx, tc.projectIDOrKey)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestProjectService_Create(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Project.Option

	cases := map[string]struct {
		key    string
		name   string
		opts   []backlog.RequestOption
		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Project
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-minimum": {
			key:  "TEST",
			name: "test",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/projects", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"key":  {"TEST"},
					"name": {"test"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Project.SingleJSON), nil
			},
			want: fixture.Project.Single,
		},
		"success-with-options": {
			key:  "TEST",
			name: "test",
			opts: []backlog.RequestOption{
				o.WithChartEnabled(true),
				o.WithSubtaskingEnabled(true),
				o.WithGrandchildIssueEnabled(true),
				o.WithProjectLeaderCanEditProjectLeader(true),
				o.WithTextFormattingRule(backlog.TextFormattingRuleBacklog),
				o.WithUseDevAttributes(true),
				o.WithUseDocument(false),
				o.WithUseFileSharing(true),
				o.WithUseGit(false),
				o.WithUseOriginalImageSizeAtWiki(true),
				o.WithUseResolvedForChart(true),
				o.WithUseWikiTreeView(false),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"key":                               {"TEST"},
					"name":                              {"test"},
					"chartEnabled":                      {"true"},
					"subtaskingEnabled":                 {"true"},
					"grandchildIssueEnabled":            {"true"},
					"projectLeaderCanEditProjectLeader": {"true"},
					"textFormattingRule":                {"backlog"},
					"useDevAttributes":                  {"true"},
					"useDocument":                       {"false"},
					"useFileSharing":                    {"true"},
					"useGit":                            {"false"},
					"useOriginalImageSizeAtWiki":        {"true"},
					"useResolvedForChart":               {"true"},
					"useWikiTreeView":                   {"false"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Project.SingleJSON), nil
			},
			want: fixture.Project.Single,
		},

		"error-validation-key-empty": {
			key:                   "",
			name:                  "test",
			wantValidationTargets: []string{"key"},
		},
		"error-validation-name-empty": {
			key:                   "TEST",
			name:                  "",
			wantValidationTargets: []string{"name"},
		},
		"error-validation-opt-single": {
			key:                   "TEST",
			name:                  "test",
			opts:                  []backlog.RequestOption{o.WithTextFormattingRule("")},
			wantValidationTargets: []string{"format"},
		},
		"error-validation-all": {
			key:                   "",
			name:                  "",
			opts:                  []backlog.RequestOption{o.WithTextFormattingRule("")},
			wantValidationTargets: []string{"key", "name", "format"},
		},

		"error-nil-option-with-valid-values": {
			key:         "TEST",
			name:        "test",
			opts:        []backlog.RequestOption{o.WithChartEnabled(true), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			key:         "",
			name:        "",
			opts:        []backlog.RequestOption{nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-fixed-arg-key": {
			key:         "TEST",
			name:        "test",
			opts:        []backlog.RequestOption{o.WithKey("OTHER")},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-fixed-arg-name": {
			key:         "TEST",
			name:        "test",
			opts:        []backlog.RequestOption{o.WithName("other")},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			key:         "TEST",
			name:        "test",
			opts:        []backlog.RequestOption{o.WithAll(true)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-use-wiki": {
			key:         "TEST",
			name:        "test",
			opts:        []backlog.RequestOption{o.WithUseWiki(true)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			key:         "",
			name:        "",
			opts:        []backlog.RequestOption{o.WithAll(true)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			key:         "TEST",
			name:        "test",
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamChartEnabled.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			key:  "TEST",
			name: "test",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			key:         "TEST",
			name:        "test",
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			key:  "TEST",
			name: "test",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Project.Create(ctx, tc.key, tc.name, tc.opts...)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestProjectService_Update(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Project.Option

	cases := map[string]struct {
		projectIDOrKey string
		opt            backlog.RequestOption
		opts           []backlog.RequestOption
		doFunc         func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Project
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-key": {
			projectIDOrKey: "TEST",
			opt:            o.WithName("test"),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name": {"test"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Project.SingleJSON), nil
			},
			want: fixture.Project.Single,
		},
		"success-id": {
			projectIDOrKey: "1234",
			opt:            o.WithName("test"),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/projects/1234", req.URL.Path)
				return mock.NewResponse(fixture.Project.SingleJSON), nil
			},
			want: fixture.Project.Single,
		},
		"success-full-options": {
			projectIDOrKey: "TEST",
			opt:            o.WithKey("TEST1"),
			opts: []backlog.RequestOption{
				o.WithName("test1"),
				o.WithChartEnabled(true),
				o.WithSubtaskingEnabled(true),
				o.WithProjectLeaderCanEditProjectLeader(true),
				o.WithTextFormattingRule(backlog.TextFormattingRuleBacklog),
				o.WithArchived(true),
				o.WithGrandchildIssueEnabled(true),
				o.WithUseDevAttributes(true),
				o.WithUseDocument(false),
				o.WithUseFileSharing(true),
				o.WithUseGit(false),
				o.WithUseOriginalImageSizeAtWiki(true),
				o.WithUseResolvedForChart(true),
				o.WithUseWiki(false),
				o.WithUseWikiTreeView(true),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"key":                               {"TEST1"},
					"name":                              {"test1"},
					"chartEnabled":                      {"true"},
					"subtaskingEnabled":                 {"true"},
					"projectLeaderCanEditProjectLeader": {"true"},
					"textFormattingRule":                {"backlog"},
					"archived":                          {"true"},
					"grandchildIssueEnabled":            {"true"},
					"useDevAttributes":                  {"true"},
					"useDocument":                       {"false"},
					"useFileSharing":                    {"true"},
					"useGit":                            {"false"},
					"useOriginalImageSizeAtWiki":        {"true"},
					"useResolvedForChart":               {"true"},
					"useWiki":                           {"false"},
					"useWikiTreeView":                   {"true"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Project.SingleJSON), nil
			},
			want: fixture.Project.Single,
		},

		"error-validation-opt-no-parameter": {
			projectIDOrKey:        "TEST",
			opt:                   oc.Option.CaptureHeader(&backlog.ResponseHeader{}),
			wantValidationTargets: []string{"opt"},
		},
		"error-validation-opt-no-parameter-and-projectIDOrKey": {
			projectIDOrKey:        "",
			opt:                   oc.Option.CaptureHeader(&backlog.ResponseHeader{}),
			wantValidationTargets: []string{"projectIDOrKey", "opt"},
		},
		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			opt:                   o.WithName("test"),
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			opt:                   o.WithName("test"),
			wantValidationTargets: []string{"projectIDOrKey"},
		},

		"error-validation-fixed-option": {
			projectIDOrKey:        "TEST",
			opt:                   o.WithTextFormattingRule(""),
			wantValidationTargets: []string{"format"},
		},
		"error-validation-opt-single": {
			projectIDOrKey:        "TEST",
			opt:                   o.WithName("test"),
			opts:                  []backlog.RequestOption{o.WithTextFormattingRule("")},
			wantValidationTargets: []string{"format"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			opt:                   o.WithTextFormattingRule(""),
			opts:                  []backlog.RequestOption{o.WithKey("")},
			wantValidationTargets: []string{"projectIDOrKey", "format", "key"},
		},

		"error-nil-fixed-option": {
			projectIDOrKey: "TEST",
			opt:            nil,
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-valid-values": {
			projectIDOrKey: "TEST",
			opt:            o.WithName("test"),
			opts:           []backlog.RequestOption{o.WithArchived(true), nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey: "",
			opt:            o.WithTextFormattingRule(""),
			opts:           []backlog.RequestOption{nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			projectIDOrKey: "TEST",
			opt:            o.WithName("test"),
			opts:           []backlog.RequestOption{o.WithAll(true)},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			projectIDOrKey: "",
			opt:            o.WithTextFormattingRule(""),
			opts:           []backlog.RequestOption{o.WithAll(true)},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectIDOrKey: "TEST",
			opt:            &failingSetOption{key: option.ParamName.Value()},
			assertError:    mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			opt:            o.WithName("test"),
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			opt:            o.WithName("test"),
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			opt:            o.WithName("test"),
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Project.Update(ctx, tc.projectIDOrKey, tc.opt, tc.opts...)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestProjectService_Delete(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string
		doFunc         func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Project
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-key": {
			projectIDOrKey: "TEST",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				assert.Empty(t, body)
				return mock.NewResponse(fixture.Project.SingleJSON), nil
			},
			want: fixture.Project.Single,
		},
		"success-id": {
			projectIDOrKey: "1234",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/projects/1234", req.URL.Path)
				return mock.NewResponse(fixture.Project.SingleJSON), nil
			},
			want: fixture.Project.Single,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			wantValidationTargets: []string{"projectIDOrKey"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Project.Delete(ctx, tc.projectIDOrKey)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestProjectService_DiskUsage(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string
		doFunc         func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.ProjectDiskUsage
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/diskUsage", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Project.DiskUsageJSON), nil
			},
			want: fixture.Project.DiskUsage,
		},
		"success-over-32-bit": {
			projectIDOrKey: "TEST",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`{"projectId":1,"issue":4294967296,"document":3221225472}`), nil
			},
			want: &backlog.ProjectDiskUsage{ProjectID: 1, Issue: 4294967296, Document: 3221225472},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			wantValidationTargets: []string{"projectIDOrKey"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Project.DiskUsage(ctx, tc.projectIDOrKey)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestProjectService_Icon(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string
		doFunc         func(*testing.T, *http.Request) (*http.Response, error)

		wantFilename          string
		wantContentType       string
		wantBody              []byte
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-key": {
			projectIDOrKey: "TEST",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/TEST/image", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewBinaryResponse("icon.png", "image/png", []byte("PNG")), nil
			},
			wantFilename:    "icon.png",
			wantContentType: "image/png",
			wantBody:        []byte("PNG"),
		},
		"success-id": {
			projectIDOrKey: "123",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/projects/123/image", req.URL.Path)
				return mock.NewBinaryResponse("icon.png", "image/png", []byte("PNG")), nil
			},
			wantFilename:    "icon.png",
			wantContentType: "image/png",
			wantBody:        []byte("PNG"),
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			wantValidationTargets: []string{"projectIDOrKey"},
		},

		"error-client-network": {
			projectIDOrKey: "TEST",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey: "TEST",
			doFunc:         mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-no-content": {
			projectIDOrKey: "TEST",
			doFunc:         mock.IgnoreT(mock.NewNoContentDoFunc()),
			assertError:    mock.ErrorIs(backlog.ErrNoContent),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx := context.WithValue(t.Context(), ctxKey{}, name)
			doFunc := mock.NewUnexpectedDoFunc(t)
			if tc.doFunc != nil {
				doFunc = func(req *http.Request) (*http.Response, error) {
					assert.Equal(t, name, req.Context().Value(ctxKey{}))
					return tc.doFunc(t, req)
				}
			}
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, doFunc)))
			require.NoError(t, err)

			got, err := c.Project.Icon(ctx, tc.projectIDOrKey)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			defer got.Body.Close()
			assert.Equal(t, tc.wantFilename, got.Filename)
			assert.Equal(t, tc.wantContentType, got.ContentType)
			body, err := io.ReadAll(got.Body)
			require.NoError(t, err)
			assert.Equal(t, tc.wantBody, body)
		})
	}
}

func TestProjectOptionService(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	s := c.Project.Option

	cases := map[string]struct {
		option   backlog.RequestOption
		wantType string
		wantKey  string // the request key; empty means the same as wantType
	}{
		"WithAll": {
			option:   s.WithAll(true),
			wantType: option.ParamAll.Value(),
		},
		"WithArchived": {
			option:   s.WithArchived(true),
			wantType: option.ParamArchived.Value(),
		},
		"WithChartEnabled": {
			option:   s.WithChartEnabled(true),
			wantType: option.ParamChartEnabled.Value(),
		},
		"WithGrandchildIssueEnabled": {
			option:   s.WithGrandchildIssueEnabled(true),
			wantType: option.ParamGrandchildIssueEnabled.Value(),
		},
		"WithKey": {
			option:   s.WithKey("TEST"),
			wantType: option.ParamKey.Value(),
		},
		"WithName": {
			option:   s.WithName("test"),
			wantType: option.ParamName.Value(),
		},
		"WithProjectLeaderCanEditProjectLeader": {
			option:   s.WithProjectLeaderCanEditProjectLeader(true),
			wantType: option.ParamProjectLeaderCanEditProjectLeader.Value(),
		},
		"WithSubtaskingEnabled": {
			option:   s.WithSubtaskingEnabled(true),
			wantType: option.ParamSubtaskingEnabled.Value(),
		},
		"WithTextFormattingRule": {
			option:   s.WithTextFormattingRule(backlog.TextFormattingRuleBacklog),
			wantType: option.ParamTextFormattingRule.Value(),
		},
		"WithUseDevAttributes": {
			option:   s.WithUseDevAttributes(true),
			wantType: option.ParamUseDevAttributes.Value(),
		},
		"WithUseDocument": {
			option:   s.WithUseDocument(true),
			wantType: option.ParamUseDocument.Value(),
		},
		"WithUseFileSharing": {
			option:   s.WithUseFileSharing(true),
			wantType: option.ParamUseFileSharing.Value(),
		},
		"WithUseGit": {
			option:   s.WithUseGit(true),
			wantType: option.ParamUseGit.Value(),
		},
		"WithUseOriginalImageSizeAtWiki": {
			option:   s.WithUseOriginalImageSizeAtWiki(true),
			wantType: option.ParamUseOriginalImageSizeAtWiki.Value(),
		},
		"WithUseResolvedForChart": {
			option:   s.WithUseResolvedForChart(true),
			wantType: option.ParamUseResolvedForChart.Value(),
		},
		"WithUseWiki": {
			option:   s.WithUseWiki(true),
			wantType: option.ParamUseWiki.Value(),
		},
		"WithUseWikiTreeView": {
			option:   s.WithUseWikiTreeView(true),
			wantType: option.ParamUseWikiTreeView.Value(),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.wantType, tc.option.Type())
			wantKey := tc.wantKey
			if wantKey == "" {
				wantKey = tc.wantType
			}
			assert.Equal(t, wantKey, tc.option.Key())
		})
	}
}
