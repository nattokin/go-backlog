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

func TestWikiService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Wiki.Option

	cases := map[string]struct {
		projectIDOrKey string
		opts           []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.Wiki
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-option": {
			projectIDOrKey: "103",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/wikis", req.URL.Path)
				assert.Equal(t, url.Values{
					"projectIdOrKey": {"103"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Wiki.ListJSON), nil
			},
			want: fixture.Wiki.List,
		},
		"success-withKeyword": {
			projectIDOrKey: "TEST",
			opts:           []backlog.RequestOption{o.WithKeyword("backlog")},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"projectIdOrKey": {"TEST"},
					"keyword":        {"backlog"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Wiki.ListJSON), nil
			},
			want: fixture.Wiki.List,
		},
		"success-empty": {
			projectIDOrKey: "TEST",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.Wiki{},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-opt-single": {
			projectIDOrKey:        "TEST",
			opts:                  []backlog.RequestOption{&failingCheckOption{key: option.ParamKeyword.Value()}},
			wantValidationTargets: []string{"keyword"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			opts:                  []backlog.RequestOption{&failingCheckOption{key: option.ParamKeyword.Value()}},
			wantValidationTargets: []string{"projectIDOrKey", "keyword"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey: "TEST",
			opts:           []backlog.RequestOption{o.WithKeyword("test"), nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey: "",
			opts:           []backlog.RequestOption{nil},
			assertError:    mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			projectIDOrKey: "TEST",
			opts:           []backlog.RequestOption{o.WithMailNotify(true)},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			projectIDOrKey: "",
			opts:           []backlog.RequestOption{o.WithMailNotify(true)},
			assertError:    mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectIDOrKey: "TEST",
			opts:           []backlog.RequestOption{&failingSetOption{key: option.ParamKeyword.Value()}},
			assertError:    mock.ErrorIs(mock.ErrSetFailed),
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

			got, err := c.Wiki.List(ctx, tc.projectIDOrKey, tc.opts...)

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

func TestWikiService_Count(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  int
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-id": {
			projectIDOrKey: "103",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/wikis/count", req.URL.Path)
				assert.Equal(t, url.Values{
					"projectIdOrKey": {"103"},
				}, req.URL.Query())
				return mock.NewResponse(`{"count": 34}`), nil
			},
			want: 34,
		},
		"success-key": {
			projectIDOrKey: "TEST",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"projectIdOrKey": {"TEST"},
				}, req.URL.Query())
				return mock.NewResponse(`{"count": 34}`), nil
			},
			want: 34,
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

			got, err := c.Wiki.Count(ctx, tc.projectIDOrKey)

			if len(tc.wantValidationTargets) > 0 {
				assert.Zero(t, got)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Zero(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestWikiService_Tags(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.WikiTag
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-id": {
			projectIDOrKey: "103",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/wikis/tags", req.URL.Path)
				assert.Equal(t, url.Values{
					"projectIdOrKey": {"103"},
				}, req.URL.Query())
				return mock.NewResponse(`[{"id": 1, "name": "tag1"}]`), nil
			},
			want: []*backlog.WikiTag{{ID: 1, Name: "tag1"}},
		},
		"success-key": {
			projectIDOrKey: "TEST",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"projectIdOrKey": {"TEST"},
				}, req.URL.Query())
				return mock.NewResponse(`[{"id": 1, "name": "tag1"}]`), nil
			},
			want: []*backlog.WikiTag{{ID: 1, Name: "tag1"}},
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

			got, err := c.Wiki.Tags(ctx, tc.projectIDOrKey)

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

func TestWikiService_One(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		wikiID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Wiki
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			wikiID: 34,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/wikis/34", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Wiki.MaximumJSON), nil
			},
			want: &fixture.Wiki.Maximum,
		},

		"error-validation-wikiID-zero": {
			wikiID:                0,
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-wikiID-negative": {
			wikiID:                -1,
			wantValidationTargets: []string{"wikiID"},
		},

		"error-client-network": {
			wikiID: 34,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			wikiID:      34,
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			wikiID: 34,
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

			got, err := c.Wiki.One(ctx, tc.wikiID)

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

func TestWikiService_Create(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Wiki.Option

	cases := map[string]struct {
		projectID int
		name      string
		content   string
		opts      []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Wiki
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-minimum": {
			projectID: 1,
			name:      "Minimum Wiki Page",
			content:   "This is a minimal wiki page.",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/wikis", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"projectId": {"1"},
					"name":      {"Minimum Wiki Page"},
					"content":   {"This is a minimal wiki page."},
				}, req.PostForm)
				return mock.NewResponse(fixture.Wiki.MinimumJSON), nil
			},
			want: &fixture.Wiki.Minimum,
		},
		"success-withMailNotify": {
			projectID: 56,
			name:      "Test Wiki",
			content:   "content",
			opts:      []backlog.RequestOption{o.WithMailNotify(true)},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"projectId":  {"56"},
					"name":       {"Test Wiki"},
					"content":    {"content"},
					"mailNotify": {"true"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Wiki.MinimumJSON), nil
			},
			want: &fixture.Wiki.Minimum,
		},

		"error-validation-name-empty": {
			projectID:             56,
			name:                  "",
			content:               "content",
			wantValidationTargets: []string{"name"},
		},
		"error-validation-content-empty": {
			projectID:             56,
			name:                  "Test Wiki",
			content:               "",
			wantValidationTargets: []string{"content"},
		},
		"error-validation-name-and-content-empty": {
			projectID:             56,
			name:                  "",
			content:               "",
			wantValidationTargets: []string{"name", "content"},
		},
		"error-validation-projectID-zero": {
			projectID:             0,
			name:                  "Test Wiki",
			content:               "content",
			wantValidationTargets: []string{"projectID"},
		},
		"error-validation-all": {
			projectID:             0,
			name:                  "",
			content:               "",
			wantValidationTargets: []string{"projectID", "name", "content"},
		},

		"error-nil-option-with-valid-values": {
			projectID:   56,
			name:        "Test Wiki",
			content:     "content",
			opts:        []backlog.RequestOption{o.WithMailNotify(true), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectID:   0,
			name:        "",
			content:     "",
			opts:        []backlog.RequestOption{nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-fixed-arg-name": {
			projectID:   56,
			name:        "Test Wiki",
			content:     "content",
			opts:        []backlog.RequestOption{o.WithName("other")},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-fixed-arg-content": {
			projectID:   56,
			name:        "Test Wiki",
			content:     "content",
			opts:        []backlog.RequestOption{o.WithContent("other")},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			projectID:   56,
			name:        "Test Wiki",
			content:     "content",
			opts:        []backlog.RequestOption{o.WithKeyword("test")},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			projectID:   0,
			name:        "",
			content:     "",
			opts:        []backlog.RequestOption{o.WithKeyword("test")},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectID:   56,
			name:        "Test Wiki",
			content:     "content",
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamMailNotify.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			projectID: 56,
			name:      "Test Wiki",
			content:   "content",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectID:   56,
			name:        "Test Wiki",
			content:     "content",
			doFunc:      mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectID: 56,
			name:      "Test Wiki",
			content:   "content",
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

			got, err := c.Wiki.Create(ctx, tc.projectID, tc.name, tc.content, tc.opts...)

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

func TestWikiService_Update(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Wiki.Option

	cases := map[string]struct {
		wikiID int
		opt    backlog.RequestOption
		opts   []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Wiki
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-name-only": {
			wikiID: 34,
			opt:    o.WithName("New Page Name"),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/wikis/34", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name": {"New Page Name"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Wiki.MaximumJSON), nil
			},
			want: &fixture.Wiki.Maximum,
		},
		"success-content-only": {
			wikiID: 34,
			opt:    o.WithContent("Updated content."),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"content": {"Updated content."},
				}, req.PostForm)
				return mock.NewResponse(fixture.Wiki.MaximumJSON), nil
			},
			want: &fixture.Wiki.Maximum,
		},
		"success-mailNotify-and-name": {
			wikiID: 34,
			opt:    o.WithMailNotify(true),
			opts:   []backlog.RequestOption{o.WithName("Full Options Name")},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":       {"Full Options Name"},
					"mailNotify": {"true"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Wiki.MaximumJSON), nil
			},
			want: &fixture.Wiki.Maximum,
		},
		"success-multiple-options": {
			wikiID: 34,
			opt:    o.WithName("Full Options Name"),
			opts: []backlog.RequestOption{
				o.WithContent("Full Options Content"),
				o.WithMailNotify(true),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"name":       {"Full Options Name"},
					"content":    {"Full Options Content"},
					"mailNotify": {"true"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Wiki.MaximumJSON), nil
			},
			want: &fixture.Wiki.Maximum,
		},

		"error-validation-wikiID-zero": {
			wikiID:                0,
			opt:                   o.WithName("x"),
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-wikiID-negative": {
			wikiID:                -1,
			opt:                   o.WithName("x"),
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-opt-single": {
			wikiID:                34,
			opt:                   o.WithMailNotify(true),
			opts:                  []backlog.RequestOption{o.WithContent("")},
			wantValidationTargets: []string{"content"},
		},
		"error-validation-fixed-opt-empty-name": {
			wikiID:                34,
			opt:                   o.WithName(""),
			wantValidationTargets: []string{"name"},
		},
		"error-validation-opt-multiple": {
			wikiID:                34,
			opt:                   o.WithMailNotify(true),
			opts:                  []backlog.RequestOption{o.WithName(""), o.WithContent("")},
			wantValidationTargets: []string{"name", "content"},
		},
		"error-validation-all": {
			wikiID:                0,
			opt:                   o.WithName(""),
			opts:                  []backlog.RequestOption{o.WithContent("")},
			wantValidationTargets: []string{"wikiID", "name", "content"},
		},
		"error-validation-no-name-or-content": {
			wikiID:                34,
			opt:                   o.WithMailNotify(true),
			wantValidationTargets: []string{"opt"},
		},
		"error-validation-wikiID-and-no-name-or-content": {
			wikiID:                0,
			opt:                   o.WithMailNotify(true),
			wantValidationTargets: []string{"wikiID", "opt"},
		},

		"error-nil-fixed-option": {
			wikiID:      34,
			opt:         nil,
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-valid-values": {
			wikiID:      34,
			opt:         o.WithName("x"),
			opts:        []backlog.RequestOption{o.WithMailNotify(true), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			wikiID:      0,
			opt:         o.WithName(""),
			opts:        []backlog.RequestOption{nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			wikiID:      34,
			opt:         o.WithName("x"),
			opts:        []backlog.RequestOption{o.WithKeyword("test")},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			wikiID:      0,
			opt:         o.WithName(""),
			opts:        []backlog.RequestOption{o.WithKeyword("test")},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			wikiID:      34,
			opt:         o.WithName("x"),
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamMailNotify.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			wikiID: 34,
			opt:    o.WithName("x"),
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			wikiID:      34,
			opt:         o.WithName("x"),
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			wikiID: 34,
			opt:    o.WithName("x"),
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

			got, err := c.Wiki.Update(ctx, tc.wikiID, tc.opt, tc.opts...)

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

func TestWikiService_Delete(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Wiki.Option

	cases := map[string]struct {
		wikiID int
		opts   []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Wiki
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-option": {
			wikiID: 34,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/wikis/34", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				assert.Empty(t, body)
				return mock.NewResponse(fixture.Wiki.MaximumJSON), nil
			},
			want: &fixture.Wiki.Maximum,
		},
		"success-withMailNotify": {
			wikiID: 34,
			opts:   []backlog.RequestOption{o.WithMailNotify(true)},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Equal(t, url.Values{
					"mailNotify": {"true"},
				}, form)
				return mock.NewResponse(fixture.Wiki.MaximumJSON), nil
			},
			want: &fixture.Wiki.Maximum,
		},

		"error-validation-wikiID-zero": {
			wikiID:                0,
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-wikiID-negative": {
			wikiID:                -1,
			wantValidationTargets: []string{"wikiID"},
		},
		"error-validation-opt-single": {
			wikiID:                34,
			opts:                  []backlog.RequestOption{&failingCheckOption{key: option.ParamMailNotify.Value()}},
			wantValidationTargets: []string{"mailNotify"},
		},
		"error-validation-all": {
			wikiID:                0,
			opts:                  []backlog.RequestOption{&failingCheckOption{key: option.ParamMailNotify.Value()}},
			wantValidationTargets: []string{"wikiID", "mailNotify"},
		},

		"error-nil-option-with-valid-values": {
			wikiID:      34,
			opts:        []backlog.RequestOption{o.WithMailNotify(true), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			wikiID:      0,
			opts:        []backlog.RequestOption{nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			wikiID:      34,
			opts:        []backlog.RequestOption{o.WithKeyword("test")},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			wikiID:      0,
			opts:        []backlog.RequestOption{o.WithKeyword("test")},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			wikiID:      34,
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamMailNotify.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			wikiID: 34,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			wikiID:      34,
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			wikiID: 34,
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

			got, err := c.Wiki.Delete(ctx, tc.wikiID, tc.opts...)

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

func TestWikiOptionService(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	s := c.Wiki.Option

	cases := map[string]struct {
		option   backlog.RequestOption
		wantType string
		wantKey  string // the request key; empty means the same as wantType
	}{
		"WithKeyword": {
			option:   s.WithKeyword("backlog"),
			wantType: option.ParamKeyword.Value(),
		},
		"WithContent": {
			option:   s.WithContent("Wiki page content"),
			wantType: option.ParamContent.Value(),
		},
		"WithName": {
			option:   s.WithName("How to Use Backlog"),
			wantType: option.ParamName.Value(),
		},
		"WithMailNotify": {
			option:   s.WithMailNotify(true),
			wantType: option.ParamMailNotify.Value(),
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
