package backlog_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestWatchingService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Watching.Option

	cases := map[string]struct {
		userID int
		opts   []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.Watching
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-option": {
			userID: 1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/users/1/watchings", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Watching.ListJSON), nil
			},
			want: fixture.Watching.List,
		},
		"success-multiple-options": {
			userID: 2,
			opts: []backlog.RequestOption{
				o.WithOrder(backlog.OrderAsc),
				o.WithSort(backlog.WatchingSortIssueUpdated),
				o.WithCount(10),
				o.WithOffset(20),
				o.WithResourceAlreadyRead(false),
				o.WithIssueIDs([]int{3, 4}),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/users/2/watchings", req.URL.Path)
				assert.Equal(t, url.Values{
					"order":               {"asc"},
					"sort":                {"issueUpdated"},
					"count":               {"10"},
					"offset":              {"20"},
					"resourceAlreadyRead": {"false"},
					"issueId[]":           {"3", "4"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Watching.ListJSON), nil
			},
			want: fixture.Watching.List,
		},
		"success-empty": {
			userID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.Watching{},
		},

		"error-validation-userID-zero": {
			userID:                0,
			wantValidationTargets: []string{"userID"},
		},
		"error-validation-userID-negative": {
			userID:                -1,
			wantValidationTargets: []string{"userID"},
		},
		"error-validation-opt-single": {
			userID:                1,
			opts:                  []backlog.RequestOption{o.WithSort("")},
			wantValidationTargets: []string{"sort"},
		},
		"error-validation-opt-empty-slice": {
			userID:                1,
			opts:                  []backlog.RequestOption{o.WithIssueIDs(nil)},
			wantValidationTargets: []string{"ids"},
		},
		"error-validation-all": {
			userID:                0,
			opts:                  []backlog.RequestOption{o.WithCount(0), o.WithSort("")},
			wantValidationTargets: []string{"userID", "count", "sort"},
		},

		"error-nil-option-with-valid-values": {
			userID:      1,
			opts:        []backlog.RequestOption{o.WithCount(5), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			userID:      0,
			opts:        []backlog.RequestOption{nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			userID:      1,
			opts:        []backlog.RequestOption{o.WithAlreadyRead(true)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			userID:      1,
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamCount.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			userID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			userID:      1,
			doFunc:      mock.IgnoreT(mock.NewInternalServerErrorDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			userID: 1,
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

			got, err := c.Watching.List(ctx, tc.userID, tc.opts...)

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

func TestWatchingService_All(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Watching.Option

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
			assert.Equal(t, "/api/v2/users/1/watchings", req.URL.Path)
			assert.Equal(t, pages[n-1].query, req.URL.Query())
			return mock.NewResponse(pages[n-1].body), nil
		}
	}

	cases := map[string]struct {
		userID  int
		perPage int
		opts    []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)
		// limit stops the iteration after that many watchings when it is not 0.
		limit int

		want                  []*backlog.Watching
		wantIDs               []int
		assertError           assert.ErrorAssertionFunc
		assertIterError       assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-single-page": {
			userID:  1,
			perPage: 100,
			doFunc:  pages(page{url.Values{"count": {"100"}, "offset": {"0"}}, fixture.Watching.ListJSON}),
			want:    fixture.Watching.List,
		},
		"success-multi-page": {
			userID:  1,
			perPage: 2,
			doFunc: pages(
				page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"id":1},{"id":2}]`},
				page{url.Values{"count": {"2"}, "offset": {"2"}}, `[{"id":3},{"id":4}]`},
				page{url.Values{"count": {"2"}, "offset": {"4"}}, `[{"id":5}]`},
			),
			wantIDs: []int{1, 2, 3, 4, 5},
		},
		"success-exact-multiple-of-perPage": {
			userID:  1,
			perPage: 2,
			doFunc: pages(
				page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"id":1},{"id":2}]`},
				page{url.Values{"count": {"2"}, "offset": {"2"}}, `[]`},
			),
			wantIDs: []int{1, 2},
		},
		"success-with-all-options": {
			userID:  1,
			perPage: 2,
			opts:    []backlog.RequestOption{o.WithIssueIDs([]int{1}), o.WithResourceAlreadyRead(true), o.WithSort(backlog.WatchingSortCreated), o.WithOrder(backlog.OrderAsc)},
			doFunc: pages(
				page{url.Values{"issueId[]": {"1"}, "resourceAlreadyRead": {"true"}, "sort": {"created"}, "order": {"asc"}, "count": {"2"}, "offset": {"0"}}, `[{"id":1},{"id":2}]`},
				page{url.Values{"issueId[]": {"1"}, "resourceAlreadyRead": {"true"}, "sort": {"created"}, "order": {"asc"}, "count": {"2"}, "offset": {"2"}}, `[{"id":3}]`},
			),
			wantIDs: []int{1, 2, 3},
		},
		"success-break": {
			userID:  1,
			perPage: 2,
			doFunc:  pages(page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"id":1},{"id":2}]`}),
			limit:   1,
			wantIDs: []int{1},
		},

		"error-validation-perPage-zero": {
			userID:                1,
			perPage:               0,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-perPage-too-large": {
			userID:                1,
			perPage:               101,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-all": {
			userID:                0,
			perPage:               0,
			opts:                  []backlog.RequestOption{o.WithOrder("")},
			wantValidationTargets: []string{"userID", "perPage", "order"},
		},

		"error-nil-option": {
			userID:      1,
			perPage:     10,
			opts:        []backlog.RequestOption{nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			userID:      1,
			perPage:     10,
			opts:        []backlog.RequestOption{o.WithNote("note")},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-count": {
			userID:      1,
			perPage:     10,
			opts:        []backlog.RequestOption{o.WithCount(50)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-offset": {
			userID:      1,
			perPage:     10,
			opts:        []backlog.RequestOption{o.WithOffset(5)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			userID:      1,
			perPage:     10,
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamOrder.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			userID:  1,
			perPage: 10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertIterError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			userID:  1,
			perPage: 10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertIterError: mock.ErrorAs[*json.SyntaxError](),
		},
		"error-on-second-page": {
			userID:  1,
			perPage: 2,
			doFunc: func() func(*testing.T, *http.Request) (*http.Response, error) {
				first := pages(page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"id":1},{"id":2}]`})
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

			seq, err := c.Watching.All(ctx, tc.userID, tc.perPage, tc.opts...)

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

			var got []*backlog.Watching
			var gotIDs []int
			var iterErr error
			for v, err := range seq {
				if err != nil {
					assert.Nil(t, v)
					iterErr = err
					break
				}
				got = append(got, v)
				gotIDs = append(gotIDs, v.ID)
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

func TestWatchingService_Count(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Watching.Option

	cases := map[string]struct {
		userID int
		opts   []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  int
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-option": {
			userID: 1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/users/1/watchings/count", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Watching.CountJSON), nil
			},
			want: 138,
		},
		"success-multiple-options": {
			userID: 1,
			opts: []backlog.RequestOption{
				o.WithResourceAlreadyRead(true),
				o.WithAlreadyRead(false),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"resourceAlreadyRead": {"true"},
					"alreadyRead":         {"false"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Watching.CountJSON), nil
			},
			want: 138,
		},

		"error-validation-userID-zero": {
			userID:                0,
			wantValidationTargets: []string{"userID"},
		},
		"error-validation-userID-negative": {
			userID:                -1,
			wantValidationTargets: []string{"userID"},
		},
		"error-validation-opt-single": {
			userID:                1,
			opts:                  []backlog.RequestOption{&failingCheckOption{key: option.ParamAlreadyRead.Value()}},
			wantValidationTargets: []string{"alreadyRead"},
		},
		"error-validation-all": {
			userID:                0,
			opts:                  []backlog.RequestOption{&failingCheckOption{key: option.ParamAlreadyRead.Value()}},
			wantValidationTargets: []string{"userID", "alreadyRead"},
		},

		"error-nil-option-with-valid-values": {
			userID:      1,
			opts:        []backlog.RequestOption{o.WithAlreadyRead(true), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			userID:      0,
			opts:        []backlog.RequestOption{nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			userID:      1,
			opts:        []backlog.RequestOption{o.WithCount(10)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			userID:      1,
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamAlreadyRead.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			userID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			userID:      1,
			doFunc:      mock.IgnoreT(mock.NewInternalServerErrorDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			userID: 1,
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

			got, err := c.Watching.Count(ctx, tc.userID, tc.opts...)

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

func TestWatchingService_One(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		watchingID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Watching
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			watchingID: 1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/watchings/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Watching.SingleJSON), nil
			},
			want: &fixture.Watching.Single,
		},

		"error-validation-watchingID-zero": {
			watchingID:            0,
			wantValidationTargets: []string{"watchingID"},
		},
		"error-validation-watchingID-negative": {
			watchingID:            -1,
			wantValidationTargets: []string{"watchingID"},
		},

		"error-client-network": {
			watchingID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			watchingID:  1,
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			watchingID: 1,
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

			got, err := c.Watching.One(ctx, tc.watchingID)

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

func TestWatchingService_Add(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Watching.Option

	cases := map[string]struct {
		issueIDOrKey string
		opts         []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Watching
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-issue-key": {
			issueIDOrKey: "PRJ-1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/watchings", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				assert.Equal(t, "application/x-www-form-urlencoded", req.Header.Get("Content-Type"))
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"issueIdOrKey": {"PRJ-1"},
				}, req.PostForm)
				return mock.NewCreatedResponse(fixture.Watching.SingleJSON), nil
			},
			want: &fixture.Watching.Single,
		},
		"success-issue-id-withNote": {
			issueIDOrKey: "1",
			opts:         []backlog.RequestOption{o.WithNote("Check before release")},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"issueIdOrKey": {"1"},
					"note":         {"Check before release"},
				}, req.PostForm)
				return mock.NewCreatedResponse(fixture.Watching.SingleJSON), nil
			},
			want: &fixture.Watching.Single,
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-opt-single": {
			issueIDOrKey:          "PRJ-1",
			opts:                  []backlog.RequestOption{&failingCheckOption{key: option.ParamNote.Value()}},
			wantValidationTargets: []string{"note"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			opts:                  []backlog.RequestOption{&failingCheckOption{key: option.ParamNote.Value()}},
			wantValidationTargets: []string{"issueIDOrKey", "note"},
		},

		"error-nil-option-with-valid-values": {
			issueIDOrKey: "PRJ-1",
			opts:         []backlog.RequestOption{o.WithNote("note"), nil},
			assertError:  mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			issueIDOrKey: "",
			opts:         []backlog.RequestOption{nil},
			assertError:  mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			issueIDOrKey: "PRJ-1",
			opts:         []backlog.RequestOption{o.WithCount(10)},
			assertError:  mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			issueIDOrKey: "PRJ-1",
			opts:         []backlog.RequestOption{&failingSetOption{key: option.ParamNote.Value()}},
			assertError:  mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			issueIDOrKey: "PRJ-1",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			issueIDOrKey: "PRJ-1",
			doFunc:       mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:  mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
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

			got, err := c.Watching.Add(ctx, tc.issueIDOrKey, tc.opts...)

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

func TestWatchingService_Update(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		watchingID int
		note       string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Watching
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			watchingID: 1,
			note:       "Check before release",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/watchings/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{"note": {"Check before release"}}, req.PostForm)
				return mock.NewResponse(fixture.Watching.SingleJSON), nil
			},
			want: &fixture.Watching.Single,
		},
		"success-empty-note": {
			watchingID: 1,
			note:       "",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{"note": {""}}, req.PostForm)
				return mock.NewResponse(fixture.Watching.SingleJSON), nil
			},
			want: &fixture.Watching.Single,
		},

		"error-validation-watchingID-zero": {
			watchingID:            0,
			wantValidationTargets: []string{"watchingID"},
		},
		"error-validation-watchingID-negative": {
			watchingID:            -1,
			wantValidationTargets: []string{"watchingID"},
		},

		"error-client-network": {
			watchingID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			watchingID:  1,
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			watchingID: 1,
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

			got, err := c.Watching.Update(ctx, tc.watchingID, tc.note)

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

func TestWatchingService_Delete(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		watchingID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Watching
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			watchingID: 1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/watchings/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				assert.Empty(t, body)
				return mock.NewResponse(fixture.Watching.SingleJSON), nil
			},
			want: &fixture.Watching.Single,
		},

		"error-validation-watchingID-zero": {
			watchingID:            0,
			wantValidationTargets: []string{"watchingID"},
		},
		"error-validation-watchingID-negative": {
			watchingID:            -1,
			wantValidationTargets: []string{"watchingID"},
		},

		"error-client-network": {
			watchingID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			watchingID:  1,
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			watchingID: 1,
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

			got, err := c.Watching.Delete(ctx, tc.watchingID)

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

func TestWatchingService_MarkAsRead(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		watchingID int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			watchingID: 1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/watchings/1/markAsRead", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Empty(t, req.PostForm)
				return mock.NewNoContentResponse(), nil
			},
		},
		"success-ok-with-body": {
			watchingID: 1,
			doFunc: func(t *testing.T, _ *http.Request) (*http.Response, error) {
				return mock.NewMustCloseResponse(t, `{}`), nil
			},
		},

		"error-validation-watchingID-zero": {
			watchingID:            0,
			wantValidationTargets: []string{"watchingID"},
		},
		"error-validation-watchingID-negative": {
			watchingID:            -1,
			wantValidationTargets: []string{"watchingID"},
		},

		"error-client-network": {
			watchingID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			watchingID:  1,
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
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

			err = c.Watching.MarkAsRead(ctx, tc.watchingID)

			if len(tc.wantValidationTargets) > 0 {
				var target *backlog.ValidationError
				if assert.ErrorAs(t, err, &target) {
					assert.Equal(t, tc.wantValidationTargets, mock.JoinedValidationTargets(err))
				}
				return
			}

			if tc.assertError != nil {
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
		})
	}
}
