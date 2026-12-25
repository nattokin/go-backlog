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

func TestUserStarService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.User.Star.Option

	cases := map[string]struct {
		userID int
		opts   []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.Star
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-option": {
			userID: 1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/users/1/stars", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Star.ListJSON), nil
			},
			want: fixture.Star.List,
		},
		"success-multiple-options": {
			userID: 1,
			opts: []backlog.RequestOption{
				o.WithCount(5),
				o.WithIDAfter(100),
				o.WithIDBefore(200),
				o.WithOrder(backlog.OrderAsc),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"count": {"5"},
					"minId": {"100"},
					"maxId": {"200"},
					"order": {"asc"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Star.ListJSON), nil
			},
			want: fixture.Star.List,
		},
		"success-empty": {
			userID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.Star{},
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
			opts:                  []backlog.RequestOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-all": {
			userID:                0,
			opts:                  []backlog.RequestOption{o.WithCount(0)},
			wantValidationTargets: []string{"userID", "count"},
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
			opts:        []backlog.RequestOption{o.WithSince("2024-01-01")},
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
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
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

			got, err := c.User.Star.List(ctx, tc.userID, tc.opts...)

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

func TestUserStarService_All(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.User.Star.Option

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
			assert.Equal(t, "/api/v2/users/1234/stars", req.URL.Path)
			assert.Equal(t, pages[n-1].query, req.URL.Query())
			return mock.NewResponse(pages[n-1].body), nil
		}
	}

	cases := map[string]struct {
		userID  int
		perPage int
		opts    []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)
		// limit stops the iteration after that many stars when it is not 0.
		limit int

		want                  []*backlog.Star
		wantIDs               []int
		assertError           assert.ErrorAssertionFunc
		assertIterError       assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-single-page": {
			userID:  1234,
			perPage: 100,
			doFunc:  pages(page{url.Values{"count": {"100"}}, fixture.Star.ListJSON}),
			want:    fixture.Star.List,
		},
		"success-multi-page": {
			userID:  1234,
			perPage: 2,
			doFunc: pages(
				page{url.Values{"count": {"2"}}, `[{"id":5},{"id":4}]`},
				page{url.Values{"count": {"2"}, "maxId": {"4"}}, `[{"id":3},{"id":2}]`},
				page{url.Values{"count": {"2"}, "maxId": {"2"}}, `[{"id":1}]`},
			),
			wantIDs: []int{5, 4, 3, 2, 1},
		},
		"success-multi-page-asc": {
			userID:  1234,
			perPage: 2,
			opts:    []backlog.RequestOption{o.WithOrder(backlog.OrderAsc)},
			doFunc: pages(
				page{url.Values{"count": {"2"}, "order": {"asc"}}, `[{"id":1},{"id":2}]`},
				page{url.Values{"count": {"2"}, "order": {"asc"}, "minId": {"2"}}, `[{"id":3}]`},
			),
			wantIDs: []int{1, 2, 3},
		},
		"success-exact-multiple-of-perPage": {
			userID:  1234,
			perPage: 2,
			doFunc: pages(
				page{url.Values{"count": {"2"}}, `[{"id":2},{"id":1}]`},
				page{url.Values{"count": {"2"}, "maxId": {"1"}}, `[]`},
			),
			wantIDs: []int{2, 1},
		},
		"success-with-all-options": {
			userID:  1234,
			perPage: 2,
			opts:    []backlog.RequestOption{o.WithIDAfter(10), o.WithIDBefore(20), o.WithOrder(backlog.OrderDesc)},
			doFunc: pages(
				page{url.Values{"count": {"2"}, "minId": {"10"}, "maxId": {"20"}, "order": {"desc"}}, `[{"id":19},{"id":15}]`},
				page{url.Values{"count": {"2"}, "minId": {"10"}, "maxId": {"15"}, "order": {"desc"}}, `[{"id":11}]`},
			),
			wantIDs: []int{19, 15, 11},
		},
		"success-break": {
			userID:  1234,
			perPage: 2,
			doFunc:  pages(page{url.Values{"count": {"2"}}, `[{"id":5},{"id":4}]`}),
			limit:   1,
			wantIDs: []int{5},
		},

		"error-validation-perPage-zero": {
			userID:                1234,
			perPage:               0,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-perPage-too-large": {
			userID:                1234,
			perPage:               101,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-all": {
			userID:                0,
			perPage:               0,
			opts:                  []backlog.RequestOption{o.WithIDAfter(0)},
			wantValidationTargets: []string{"userID", "perPage", "id"},
		},

		"error-nil-option": {
			userID:      1234,
			perPage:     10,
			opts:        []backlog.RequestOption{nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			userID:      1234,
			perPage:     10,
			opts:        []backlog.RequestOption{oc.Issue.Comment.Option.WithNotifiedUserIDs([]int{1})},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-count": {
			userID:      1234,
			perPage:     10,
			opts:        []backlog.RequestOption{o.WithCount(50)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			userID:      1234,
			perPage:     10,
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamOrder.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			userID:  1234,
			perPage: 10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertIterError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			userID:  1234,
			perPage: 10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertIterError: mock.ErrorAs[*json.SyntaxError](),
		},
		"error-on-second-page": {
			userID:  1234,
			perPage: 2,
			doFunc: func() func(*testing.T, *http.Request) (*http.Response, error) {
				first := pages(page{url.Values{"count": {"2"}}, `[{"id":5},{"id":4}]`})
				var calls atomic.Int32
				return func(t *testing.T, req *http.Request) (*http.Response, error) {
					if calls.Add(1) == 1 {
						return first(t, req)
					}
					return mock.NewNotFoundResponse(), nil
				}
			}(),
			wantIDs:         []int{5, 4},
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

			seq, err := c.User.Star.All(ctx, tc.userID, tc.perPage, tc.opts...)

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

			var got []*backlog.Star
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

func TestUserStarService_Count(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.User.Star.Option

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
				assert.Equal(t, "/api/v2/users/1/stars/count", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Star.CountJSON), nil
			},
			want: 42,
		},
		"success-multiple-options": {
			userID: 1,
			opts: []backlog.RequestOption{
				o.WithSince("2024-01-01"),
				o.WithUntil("2024-12-31"),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"since": {"2024-01-01"},
					"until": {"2024-12-31"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Star.CountJSON), nil
			},
			want: 42,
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
			opts:                  []backlog.RequestOption{o.WithSince("2024/01/01")},
			wantValidationTargets: []string{"date"},
		},
		"error-validation-all": {
			userID:                0,
			opts:                  []backlog.RequestOption{o.WithSince("2024/01/01"), o.WithUntil("20241231")},
			wantValidationTargets: []string{"userID", "date", "date"},
		},

		"error-nil-option-with-valid-values": {
			userID:      1,
			opts:        []backlog.RequestOption{o.WithSince("2024-01-01"), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			userID:      0,
			opts:        []backlog.RequestOption{nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			userID:      1,
			opts:        []backlog.RequestOption{o.WithCount(5)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			userID:      1,
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamSince.Value()}},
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
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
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

			got, err := c.User.Star.Count(ctx, tc.userID, tc.opts...)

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

func TestUserStarOptionService(t *testing.T) {
	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := c.User.Star.Option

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
			"with-min-id": {
				option:    o.WithIDAfter(10),
				key:       option.ParamMinID.Value(),
				wantValue: 10,
			},
			"with-max-id": {
				option:    o.WithIDBefore(99),
				key:       option.ParamMaxID.Value(),
				wantValue: 99,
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
			"with-since": {
				option:    o.WithSince("2024-01-01"),
				key:       option.ParamSince.Value(),
				wantValue: "2024-01-01",
			},
			"with-until": {
				option:    o.WithUntil("2024-12-31"),
				key:       option.ParamUntil.Value(),
				wantValue: "2024-12-31",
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
