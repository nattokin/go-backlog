package backlog_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestRecentlyViewedService_Issues(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.RecentlyViewed.Option

	cases := map[string]struct {
		opts []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.RecentlyViewedIssue
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-option": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/users/myself/recentlyViewedIssues", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.RecentlyViewed.IssueListJSON), nil
			},
			want: fixture.RecentlyViewed.IssueList,
		},
		"success-multiple-options": {
			opts: []backlog.RequestOption{
				o.WithCount(5),
				o.WithOffset(10),
				o.WithOrder(backlog.OrderAsc),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"count":  {"5"},
					"offset": {"10"},
					"order":  {"asc"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.RecentlyViewed.IssueListJSON), nil
			},
			want: fixture.RecentlyViewed.IssueList,
		},
		"success-empty": {
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.RecentlyViewedIssue{},
		},

		"error-validation-opt-single": {
			opts:                  []backlog.RequestOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-opt-all": {
			opts:                  []backlog.RequestOption{o.WithCount(0), o.WithOffset(-1)},
			wantValidationTargets: []string{"count", "offset"},
		},

		"error-nil-option": {
			opts:        []backlog.RequestOption{o.WithCount(5), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			opts:        []backlog.RequestOption{oc.Notification.Option.WithAlreadyRead(true)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamCount.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			doFunc:      mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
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

			got, err := c.RecentlyViewed.Issues(ctx, tc.opts...)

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

func TestRecentlyViewedService_AllIssues(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.RecentlyViewed.Option

	type page struct {
		query url.Values
		body  string
	}

	// pages returns a doFunc that serves the pages in order and checks the
	// query of each request. It fails on an extra request.
	pages := func(pages ...page) func(*testing.T, *http.Request) (*http.Response, error) {
		var calls atomic.Int32
		return func(t *testing.T, req *http.Request) (*http.Response, error) {
			n := int(calls.Add(1))
			if n > len(pages) {
				t.Errorf("unexpected request #%d", n)
				return nil, mock.ErrNetwork
			}
			assert.Equal(t, http.MethodGet, req.Method)
			assert.Equal(t, "/api/v2/users/myself/recentlyViewedIssues", req.URL.Path)
			assert.Equal(t, pages[n-1].query, req.URL.Query())
			return mock.NewResponse(pages[n-1].body), nil
		}
	}

	cases := map[string]struct {
		perPage int
		opts    []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)
		// limit stops the iteration after that many issues when it is not 0.
		limit int

		want                  []*backlog.RecentlyViewedIssue
		wantIDs               []int
		assertError           assert.ErrorAssertionFunc
		assertIterError       assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-single-page": {
			perPage: 100,
			doFunc:  pages(page{url.Values{"count": {"100"}, "offset": {"0"}}, fixture.RecentlyViewed.IssueListJSON}),
			want:    fixture.RecentlyViewed.IssueList,
		},
		"success-multi-page": {
			perPage: 2,
			doFunc: pages(
				page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"issue":{"id":1}},{"issue":{"id":2}}]`},
				page{url.Values{"count": {"2"}, "offset": {"2"}}, `[{"issue":{"id":3}},{"issue":{"id":4}}]`},
				page{url.Values{"count": {"2"}, "offset": {"4"}}, `[{"issue":{"id":5}}]`},
			),
			wantIDs: []int{1, 2, 3, 4, 5},
		},
		"success-exact-multiple-of-perPage": {
			perPage: 2,
			doFunc: pages(
				page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"issue":{"id":1}},{"issue":{"id":2}}]`},
				page{url.Values{"count": {"2"}, "offset": {"2"}}, `[]`},
			),
			wantIDs: []int{1, 2},
		},
		"success-with-all-options": {
			perPage: 2,
			opts:    []backlog.RequestOption{o.WithOrder(backlog.OrderAsc)},
			doFunc: pages(
				page{url.Values{"order": {"asc"}, "count": {"2"}, "offset": {"0"}}, `[{"issue":{"id":1}},{"issue":{"id":2}}]`},
				page{url.Values{"order": {"asc"}, "count": {"2"}, "offset": {"2"}}, `[{"issue":{"id":3}}]`},
			),
			wantIDs: []int{1, 2, 3},
		},
		"success-break": {
			perPage: 2,
			doFunc:  pages(page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"issue":{"id":1}},{"issue":{"id":2}}]`}),
			limit:   1,
			wantIDs: []int{1},
		},

		"error-validation-perPage-zero": {
			perPage:               0,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-perPage-too-large": {
			perPage:               101,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-all": {
			perPage:               0,
			opts:                  []backlog.RequestOption{o.WithOrder("")},
			wantValidationTargets: []string{"perPage", "order"},
		},

		"error-nil-option": {
			perPage:     10,
			opts:        []backlog.RequestOption{nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			perPage:     10,
			opts:        []backlog.RequestOption{oc.Issue.Comment.Option.WithNotifiedUserIDs([]int{1})},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-count": {
			perPage:     10,
			opts:        []backlog.RequestOption{o.WithCount(50)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-offset": {
			perPage:     10,
			opts:        []backlog.RequestOption{o.WithOffset(5)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			perPage:     10,
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamOrder.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			perPage: 10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertIterError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			perPage: 10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertIterError: mock.ErrorAs[*json.SyntaxError](),
		},
		"error-on-second-page": {
			perPage: 2,
			doFunc: func() func(*testing.T, *http.Request) (*http.Response, error) {
				first := pages(page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"issue":{"id":1}},{"issue":{"id":2}}]`})
				var calls atomic.Int32
				return func(t *testing.T, req *http.Request) (*http.Response, error) {
					if calls.Add(1) == 1 {
						return first(t, req)
					}
					return mock.NewNotFoundResponse(), nil
				}
			}(),
			wantIDs:         []int{1, 2},
			assertIterError: mock.ErrorAs[*backlog.APIResponseError](),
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

			seq, err := c.RecentlyViewed.AllIssues(ctx, tc.perPage, tc.opts...)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, seq)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, seq)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)

			var got []*backlog.RecentlyViewedIssue
			var gotIDs []int
			var iterErr error
			for v, err := range seq {
				if err != nil {
					assert.Nil(t, v)
					iterErr = err
					break
				}
				got = append(got, v)
				gotIDs = append(gotIDs, v.Issue.ID)
				if tc.limit > 0 && len(got) == tc.limit {
					break
				}
			}

			if tc.assertIterError != nil {
				tc.assertIterError(t, iterErr)
			} else {
				require.NoError(t, iterErr)
			}

			if tc.want != nil {
				assert.Equal(t, tc.want, got)
				return
			}
			assert.Equal(t, tc.wantIDs, gotIDs)
		})
	}
}

func TestRecentlyViewedService_AddIssue(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		issueIDOrKey string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Issue
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			issueIDOrKey: "1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/users/myself/recentlyViewedIssues", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "application/x-www-form-urlencoded", req.Header.Get("Content-Type"))
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{"issueIdOrKey": {"1"}}, req.PostForm)
				return mock.NewResponse(fixture.RecentlyViewed.IssueSingleJSON), nil
			},
			want: fixture.RecentlyViewed.IssueSingle,
		},
		"success-key": {
			issueIDOrKey: "TEST-42",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{"issueIdOrKey": {"TEST-42"}}, req.PostForm)
				return mock.NewResponse(fixture.RecentlyViewed.IssueSingleJSON), nil
			},
			want: fixture.RecentlyViewed.IssueSingle,
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-issueIDOrKey-zero": {
			issueIDOrKey:          "0",
			wantValidationTargets: []string{"issueIDOrKey"},
		},

		"error-client-network": {
			issueIDOrKey: "1",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			issueIDOrKey: "1",
			doFunc:       mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:  mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "1",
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

			got, err := c.RecentlyViewed.AddIssue(ctx, tc.issueIDOrKey)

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

func TestRecentlyViewedService_Projects(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.RecentlyViewed.Option

	cases := map[string]struct {
		opts []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.RecentlyViewedProject
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-option": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/users/myself/recentlyViewedProjects", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.RecentlyViewed.ProjectListJSON), nil
			},
			want: fixture.RecentlyViewed.ProjectList,
		},
		"success-multiple-options": {
			opts: []backlog.RequestOption{
				o.WithCount(5),
				o.WithOffset(10),
				o.WithOrder(backlog.OrderAsc),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"count":  {"5"},
					"offset": {"10"},
					"order":  {"asc"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.RecentlyViewed.ProjectListJSON), nil
			},
			want: fixture.RecentlyViewed.ProjectList,
		},
		"success-empty": {
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.RecentlyViewedProject{},
		},

		"error-validation-opt-single": {
			opts:                  []backlog.RequestOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-opt-all": {
			opts:                  []backlog.RequestOption{o.WithCount(0), o.WithOffset(-1)},
			wantValidationTargets: []string{"count", "offset"},
		},

		"error-nil-option": {
			opts:        []backlog.RequestOption{o.WithCount(5), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			opts:        []backlog.RequestOption{oc.Notification.Option.WithAlreadyRead(true)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamCount.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			doFunc:      mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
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

			got, err := c.RecentlyViewed.Projects(ctx, tc.opts...)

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

func TestRecentlyViewedService_AllProjects(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.RecentlyViewed.Option

	type page struct {
		query url.Values
		body  string
	}

	// pages returns a doFunc that serves the pages in order and checks the
	// query of each request. It fails on an extra request.
	pages := func(pages ...page) func(*testing.T, *http.Request) (*http.Response, error) {
		var calls atomic.Int32
		return func(t *testing.T, req *http.Request) (*http.Response, error) {
			n := int(calls.Add(1))
			if n > len(pages) {
				t.Errorf("unexpected request #%d", n)
				return nil, mock.ErrNetwork
			}
			assert.Equal(t, http.MethodGet, req.Method)
			assert.Equal(t, "/api/v2/users/myself/recentlyViewedProjects", req.URL.Path)
			assert.Equal(t, pages[n-1].query, req.URL.Query())
			return mock.NewResponse(pages[n-1].body), nil
		}
	}

	cases := map[string]struct {
		perPage int
		opts    []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)
		// limit stops the iteration after that many projects when it is not 0.
		limit int

		want                  []*backlog.RecentlyViewedProject
		wantIDs               []int
		assertError           assert.ErrorAssertionFunc
		assertIterError       assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-single-page": {
			perPage: 100,
			doFunc:  pages(page{url.Values{"count": {"100"}, "offset": {"0"}}, fixture.RecentlyViewed.ProjectListJSON}),
			want:    fixture.RecentlyViewed.ProjectList,
		},
		"success-multi-page": {
			perPage: 2,
			doFunc: pages(
				page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"project":{"id":1}},{"project":{"id":2}}]`},
				page{url.Values{"count": {"2"}, "offset": {"2"}}, `[{"project":{"id":3}},{"project":{"id":4}}]`},
				page{url.Values{"count": {"2"}, "offset": {"4"}}, `[{"project":{"id":5}}]`},
			),
			wantIDs: []int{1, 2, 3, 4, 5},
		},
		"success-exact-multiple-of-perPage": {
			perPage: 2,
			doFunc: pages(
				page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"project":{"id":1}},{"project":{"id":2}}]`},
				page{url.Values{"count": {"2"}, "offset": {"2"}}, `[]`},
			),
			wantIDs: []int{1, 2},
		},
		"success-with-all-options": {
			perPage: 2,
			opts:    []backlog.RequestOption{o.WithOrder(backlog.OrderAsc)},
			doFunc: pages(
				page{url.Values{"order": {"asc"}, "count": {"2"}, "offset": {"0"}}, `[{"project":{"id":1}},{"project":{"id":2}}]`},
				page{url.Values{"order": {"asc"}, "count": {"2"}, "offset": {"2"}}, `[{"project":{"id":3}}]`},
			),
			wantIDs: []int{1, 2, 3},
		},
		"success-break": {
			perPage: 2,
			doFunc:  pages(page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"project":{"id":1}},{"project":{"id":2}}]`}),
			limit:   1,
			wantIDs: []int{1},
		},

		"error-validation-perPage-zero": {
			perPage:               0,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-perPage-too-large": {
			perPage:               101,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-all": {
			perPage:               0,
			opts:                  []backlog.RequestOption{o.WithOrder("")},
			wantValidationTargets: []string{"perPage", "order"},
		},

		"error-nil-option": {
			perPage:     10,
			opts:        []backlog.RequestOption{nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			perPage:     10,
			opts:        []backlog.RequestOption{oc.Issue.Comment.Option.WithNotifiedUserIDs([]int{1})},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-count": {
			perPage:     10,
			opts:        []backlog.RequestOption{o.WithCount(50)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-offset": {
			perPage:     10,
			opts:        []backlog.RequestOption{o.WithOffset(5)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			perPage:     10,
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamOrder.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			perPage: 10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertIterError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			perPage: 10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertIterError: mock.ErrorAs[*json.SyntaxError](),
		},
		"error-on-second-page": {
			perPage: 2,
			doFunc: func() func(*testing.T, *http.Request) (*http.Response, error) {
				first := pages(page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"project":{"id":1}},{"project":{"id":2}}]`})
				var calls atomic.Int32
				return func(t *testing.T, req *http.Request) (*http.Response, error) {
					if calls.Add(1) == 1 {
						return first(t, req)
					}
					return mock.NewNotFoundResponse(), nil
				}
			}(),
			wantIDs:         []int{1, 2},
			assertIterError: mock.ErrorAs[*backlog.APIResponseError](),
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

			seq, err := c.RecentlyViewed.AllProjects(ctx, tc.perPage, tc.opts...)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, seq)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, seq)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)

			var got []*backlog.RecentlyViewedProject
			var gotIDs []int
			var iterErr error
			for v, err := range seq {
				if err != nil {
					assert.Nil(t, v)
					iterErr = err
					break
				}
				got = append(got, v)
				gotIDs = append(gotIDs, v.Project.ID)
				if tc.limit > 0 && len(got) == tc.limit {
					break
				}
			}

			if tc.assertIterError != nil {
				tc.assertIterError(t, iterErr)
			} else {
				require.NoError(t, iterErr)
			}

			if tc.want != nil {
				assert.Equal(t, tc.want, got)
				return
			}
			assert.Equal(t, tc.wantIDs, gotIDs)
		})
	}
}

func TestRecentlyViewedService_Wikis(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.RecentlyViewed.Option

	cases := map[string]struct {
		opts []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.RecentlyViewedWiki
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-option": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/users/myself/recentlyViewedWikis", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.RecentlyViewed.WikiListJSON), nil
			},
			want: fixture.RecentlyViewed.WikiList,
		},
		"success-multiple-options": {
			opts: []backlog.RequestOption{
				o.WithCount(5),
				o.WithOffset(10),
				o.WithOrder(backlog.OrderAsc),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"count":  {"5"},
					"offset": {"10"},
					"order":  {"asc"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.RecentlyViewed.WikiListJSON), nil
			},
			want: fixture.RecentlyViewed.WikiList,
		},
		"success-empty": {
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.RecentlyViewedWiki{},
		},

		"error-validation-opt-single": {
			opts:                  []backlog.RequestOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-opt-all": {
			opts:                  []backlog.RequestOption{o.WithCount(0), o.WithOffset(-1)},
			wantValidationTargets: []string{"count", "offset"},
		},

		"error-nil-option": {
			opts:        []backlog.RequestOption{o.WithCount(5), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			opts:        []backlog.RequestOption{oc.Notification.Option.WithAlreadyRead(true)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamCount.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			doFunc:      mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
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

			got, err := c.RecentlyViewed.Wikis(ctx, tc.opts...)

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

func TestRecentlyViewedService_AllWikis(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.RecentlyViewed.Option

	type page struct {
		query url.Values
		body  string
	}

	// pages returns a doFunc that serves the pages in order and checks the
	// query of each request. It fails on an extra request.
	pages := func(pages ...page) func(*testing.T, *http.Request) (*http.Response, error) {
		var calls atomic.Int32
		return func(t *testing.T, req *http.Request) (*http.Response, error) {
			n := int(calls.Add(1))
			if n > len(pages) {
				t.Errorf("unexpected request #%d", n)
				return nil, mock.ErrNetwork
			}
			assert.Equal(t, http.MethodGet, req.Method)
			assert.Equal(t, "/api/v2/users/myself/recentlyViewedWikis", req.URL.Path)
			assert.Equal(t, pages[n-1].query, req.URL.Query())
			return mock.NewResponse(pages[n-1].body), nil
		}
	}

	cases := map[string]struct {
		perPage int
		opts    []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)
		// limit stops the iteration after that many wiki pages when it is not 0.
		limit int

		want                  []*backlog.RecentlyViewedWiki
		wantIDs               []int
		assertError           assert.ErrorAssertionFunc
		assertIterError       assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-single-page": {
			perPage: 100,
			doFunc:  pages(page{url.Values{"count": {"100"}, "offset": {"0"}}, fixture.RecentlyViewed.WikiListJSON}),
			want:    fixture.RecentlyViewed.WikiList,
		},
		"success-multi-page": {
			perPage: 2,
			doFunc: pages(
				page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"page":{"id":1}},{"page":{"id":2}}]`},
				page{url.Values{"count": {"2"}, "offset": {"2"}}, `[{"page":{"id":3}},{"page":{"id":4}}]`},
				page{url.Values{"count": {"2"}, "offset": {"4"}}, `[{"page":{"id":5}}]`},
			),
			wantIDs: []int{1, 2, 3, 4, 5},
		},
		"success-exact-multiple-of-perPage": {
			perPage: 2,
			doFunc: pages(
				page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"page":{"id":1}},{"page":{"id":2}}]`},
				page{url.Values{"count": {"2"}, "offset": {"2"}}, `[]`},
			),
			wantIDs: []int{1, 2},
		},
		"success-with-all-options": {
			perPage: 2,
			opts:    []backlog.RequestOption{o.WithOrder(backlog.OrderAsc)},
			doFunc: pages(
				page{url.Values{"order": {"asc"}, "count": {"2"}, "offset": {"0"}}, `[{"page":{"id":1}},{"page":{"id":2}}]`},
				page{url.Values{"order": {"asc"}, "count": {"2"}, "offset": {"2"}}, `[{"page":{"id":3}}]`},
			),
			wantIDs: []int{1, 2, 3},
		},
		"success-break": {
			perPage: 2,
			doFunc:  pages(page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"page":{"id":1}},{"page":{"id":2}}]`}),
			limit:   1,
			wantIDs: []int{1},
		},

		"error-validation-perPage-zero": {
			perPage:               0,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-perPage-too-large": {
			perPage:               101,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-all": {
			perPage:               0,
			opts:                  []backlog.RequestOption{o.WithOrder("")},
			wantValidationTargets: []string{"perPage", "order"},
		},

		"error-nil-option": {
			perPage:     10,
			opts:        []backlog.RequestOption{nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			perPage:     10,
			opts:        []backlog.RequestOption{oc.Issue.Comment.Option.WithNotifiedUserIDs([]int{1})},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-count": {
			perPage:     10,
			opts:        []backlog.RequestOption{o.WithCount(50)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-offset": {
			perPage:     10,
			opts:        []backlog.RequestOption{o.WithOffset(5)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			perPage:     10,
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamOrder.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			perPage: 10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertIterError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			perPage: 10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertIterError: mock.ErrorAs[*json.SyntaxError](),
		},
		"error-on-second-page": {
			perPage: 2,
			doFunc: func() func(*testing.T, *http.Request) (*http.Response, error) {
				first := pages(page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"page":{"id":1}},{"page":{"id":2}}]`})
				var calls atomic.Int32
				return func(t *testing.T, req *http.Request) (*http.Response, error) {
					if calls.Add(1) == 1 {
						return first(t, req)
					}
					return mock.NewNotFoundResponse(), nil
				}
			}(),
			wantIDs:         []int{1, 2},
			assertIterError: mock.ErrorAs[*backlog.APIResponseError](),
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

			seq, err := c.RecentlyViewed.AllWikis(ctx, tc.perPage, tc.opts...)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, seq)
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				assert.Nil(t, seq)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)

			var got []*backlog.RecentlyViewedWiki
			var gotIDs []int
			var iterErr error
			for v, err := range seq {
				if err != nil {
					assert.Nil(t, v)
					iterErr = err
					break
				}
				got = append(got, v)
				gotIDs = append(gotIDs, v.Page.ID)
				if tc.limit > 0 && len(got) == tc.limit {
					break
				}
			}

			if tc.assertIterError != nil {
				tc.assertIterError(t, iterErr)
			} else {
				require.NoError(t, iterErr)
			}

			if tc.want != nil {
				assert.Equal(t, tc.want, got)
				return
			}
			assert.Equal(t, tc.wantIDs, gotIDs)
		})
	}
}

func TestRecentlyViewedService_AddWiki(t *testing.T) {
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
			wikiID: 10,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/users/myself/recentlyViewedWikis", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "application/x-www-form-urlencoded", req.Header.Get("Content-Type"))
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{"wikiId": {"10"}}, req.PostForm)
				return mock.NewResponse(fixture.RecentlyViewed.WikiSingleJSON), nil
			},
			want: fixture.RecentlyViewed.WikiSingle,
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
			wikiID: 10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			wikiID:      10,
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			wikiID: 10,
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

			got, err := c.RecentlyViewed.AddWiki(ctx, tc.wikiID)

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
