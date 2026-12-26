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

func TestDocumentService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Document.Option

	cases := map[string]struct {
		opts []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.Document
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-option": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/documents", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Document.ListJSON), nil
			},
			want: fixture.Document.List,
		},
		"success-multiple-options": {
			opts: []backlog.RequestOption{
				o.WithProjectIDs([]int{1, 2}),
				o.WithKeyword("design"),
				o.WithSort(backlog.DocumentSortUpdated),
				o.WithOrder(backlog.OrderAsc),
				o.WithOffset(20),
				o.WithCount(10),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"projectId[]": {"1", "2"},
					"keyword":     {"design"},
					"sort":        {"updated"},
					"order":       {"asc"},
					"count":       {"10"},
					"offset":      {"20"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Document.ListJSON), nil
			},
			want: fixture.Document.List,
		},
		"success-empty": {
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.Document{},
		},

		"error-validation-offset-negative": {
			opts:                  []backlog.RequestOption{o.WithOffset(-1)},
			wantValidationTargets: []string{"offset"},
		},
		"error-validation-count-zero": {
			opts:                  []backlog.RequestOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-opt-empty-slice": {
			opts:                  []backlog.RequestOption{o.WithProjectIDs(nil)},
			wantValidationTargets: []string{"ids"},
		},
		"error-validation-all": {
			opts:                  []backlog.RequestOption{o.WithOffset(-1), o.WithCount(0)},
			wantValidationTargets: []string{"offset", "count"},
		},

		"error-option-not-allowed": {
			opts:        []backlog.RequestOption{o.WithTitle("title")},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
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

			got, err := c.Document.List(ctx, tc.opts...)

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

func TestDocumentService_All(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Document.Option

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
			assert.Equal(t, "/api/v2/documents", req.URL.Path)
			assert.Equal(t, pages[n-1].query, req.URL.Query())
			return mock.NewResponse(pages[n-1].body), nil
		}
	}

	// thenError answers the first request with a full page of two documents,
	// and the second with an error response.
	thenError := func(statusCode int, body string) func(*testing.T, *http.Request) (*http.Response, error) {
		var calls atomic.Int32
		return func(*testing.T, *http.Request) (*http.Response, error) {
			if calls.Add(1) == 1 {
				return mock.NewResponse(`[{"id":"1"},{"id":"2"}]`), nil
			}
			return mock.NewErrorResponse(statusCode, body), nil
		}
	}
	// pastLastMatch is the response to an offset past the last match of a
	// keyword.
	const pastLastMatch = `{"errors":[{"message":"","code":1,"moreInfo":""}]}`

	cases := map[string]struct {
		perPage int
		opts    []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)
		// limit stops the iteration after that many documents when it is not 0.
		limit int

		want                  []*backlog.Document
		wantIDs               []string
		assertError           assert.ErrorAssertionFunc
		assertIterError       assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-single-page": {
			perPage: 100,
			doFunc:  pages(page{url.Values{"count": {"100"}, "offset": {"0"}}, fixture.Document.ListJSON}),
			want:    fixture.Document.List,
		},
		"success-multi-page": {
			perPage: 2,
			doFunc: pages(
				page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"id":"1"},{"id":"2"}]`},
				page{url.Values{"count": {"2"}, "offset": {"2"}}, `[{"id":"3"},{"id":"4"}]`},
				page{url.Values{"count": {"2"}, "offset": {"4"}}, `[{"id":"5"}]`},
			),
			wantIDs: []string{"1", "2", "3", "4", "5"},
		},
		"success-exact-multiple-of-perPage": {
			perPage: 2,
			doFunc: pages(
				page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"id":"1"},{"id":"2"}]`},
				page{url.Values{"count": {"2"}, "offset": {"2"}}, `[]`},
			),
			wantIDs: []string{"1", "2"},
		},
		"success-exact-multiple-of-perPage-with-keyword": {
			perPage: 2,
			opts:    []backlog.RequestOption{o.WithKeyword("text")},
			doFunc:  thenError(http.StatusBadRequest, pastLastMatch),
			wantIDs: []string{"1", "2"},
		},
		"success-with-all-options": {
			perPage: 2,
			opts:    []backlog.RequestOption{o.WithProjectIDs([]int{1}), o.WithKeyword("text"), o.WithSort(backlog.DocumentSortCreated), o.WithOrder(backlog.OrderAsc)},
			doFunc: pages(
				page{url.Values{"projectId[]": {"1"}, "keyword": {"text"}, "sort": {"created"}, "order": {"asc"}, "count": {"2"}, "offset": {"0"}}, `[{"id":"1"},{"id":"2"}]`},
				page{url.Values{"projectId[]": {"1"}, "keyword": {"text"}, "sort": {"created"}, "order": {"asc"}, "count": {"2"}, "offset": {"2"}}, `[{"id":"3"}]`},
			),
			wantIDs: []string{"1", "2", "3"},
		},
		"success-break": {
			perPage: 2,
			doFunc:  pages(page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"id":"1"},{"id":"2"}]`}),
			limit:   1,
			wantIDs: []string{"1"},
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
			opts:        []backlog.RequestOption{o.WithTitle("title")},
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
		"error-past-last-match-without-keyword": {
			perPage:         2,
			doFunc:          thenError(http.StatusBadRequest, pastLastMatch),
			wantIDs:         []string{"1", "2"},
			assertIterError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-past-last-match-on-first-page": {
			perPage: 2,
			opts:    []backlog.RequestOption{o.WithKeyword("text")},
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewErrorResponse(http.StatusBadRequest, pastLastMatch), nil
			},
			assertIterError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-on-second-page-with-keyword-other-status": {
			perPage:         2,
			opts:            []backlog.RequestOption{o.WithKeyword("text")},
			doFunc:          thenError(http.StatusInternalServerError, pastLastMatch),
			wantIDs:         []string{"1", "2"},
			assertIterError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-on-second-page-with-keyword-other-code": {
			perPage:         2,
			opts:            []backlog.RequestOption{o.WithKeyword("text")},
			doFunc:          thenError(http.StatusBadRequest, `{"errors":[{"message":"","code":7,"moreInfo":""}]}`),
			wantIDs:         []string{"1", "2"},
			assertIterError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-on-second-page-with-keyword-with-message": {
			perPage:         2,
			opts:            []backlog.RequestOption{o.WithKeyword("text")},
			doFunc:          thenError(http.StatusBadRequest, `{"errors":[{"message":"Internal error","code":1,"moreInfo":""}]}`),
			wantIDs:         []string{"1", "2"},
			assertIterError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-on-second-page": {
			perPage: 2,
			doFunc: func() func(*testing.T, *http.Request) (*http.Response, error) {
				first := pages(page{url.Values{"count": {"2"}, "offset": {"0"}}, `[{"id":"1"},{"id":"2"}]`})
				var calls atomic.Int32
				return func(t *testing.T, req *http.Request) (*http.Response, error) {
					if calls.Add(1) == 1 {
						return first(t, req)
					}
					return mock.NewNotFoundResponse(), nil
				}
			}(),
			wantIDs:         []string{"1", "2"},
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

			seq, err := c.Document.All(ctx, tc.perPage, tc.opts...)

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

			var got []*backlog.Document
			var gotIDs []string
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

func TestDocumentService_Count(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  int
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-key": {
			projectIDOrKey: "TEST",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/documents/count", req.URL.Path)
				assert.Equal(t, url.Values{"projectIdOrKey": {"TEST"}}, req.URL.Query())
				return mock.NewResponse(`{"count": 11}`), nil
			},
			want: 11,
		},
		"success-id": {
			projectIDOrKey: "1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{"projectIdOrKey": {"1"}}, req.URL.Query())
				return mock.NewResponse(`{"count": 0}`), nil
			},
			want: 0,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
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

			got, err := c.Document.Count(ctx, tc.projectIDOrKey)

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

func TestDocumentService_Tree(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.DocumentTree
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey: "TEST",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/documents/tree", req.URL.Path)
				assert.Equal(t, url.Values{"projectIdOrKey": {"TEST"}}, req.URL.Query())
				return mock.NewResponse(fixture.Document.TreeJSON), nil
			},
			want: fixture.Document.Tree,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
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

			got, err := c.Document.Tree(ctx, tc.projectIDOrKey)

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

func TestDocumentService_One(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		documentID string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Document
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/documents/0193b335c62173de9547bab5dd0b5324", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Document.SingleJSON), nil
			},
			want: fixture.Document.Single,
		},
		"success-child-document-ids": {
			documentID: "01a272607a2174c3bc1912a5d3a51d8b",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`{
    "id": "01a272607a2174c3bc1912a5d3a51d8b",
    "statusId": 1,
    "childDocumentIds": ["01a23a98cabb76ffad67b6d294525f27"]
}`), nil
			},
			want: &backlog.Document{
				ID:               "01a272607a2174c3bc1912a5d3a51d8b",
				Status:           1,
				ChildDocumentIDs: []string{"01a23a98cabb76ffad67b6d294525f27"},
			},
		},

		"error-validation-documentID-empty": {
			documentID:            "",
			wantValidationTargets: []string{"documentID"},
		},
		"error-validation-documentID-slash": {
			documentID:            "a/b",
			wantValidationTargets: []string{"documentID"},
		},

		"error-client-network": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			documentID:  "0193b335c62173de9547bab5dd0b5324",
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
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

			got, err := c.Document.One(ctx, tc.documentID)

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

func TestDocumentService_Create(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Document.Option

	cases := map[string]struct {
		projectID int
		opts      []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Document
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-option": {
			projectID: 1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/documents", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{"projectId": {"1"}}, req.PostForm)
				return mock.NewResponse(fixture.Document.CreateJSON), nil
			},
			want: fixture.Document.Create,
		},
		"success-multiple-options": {
			projectID: 1,
			opts: []backlog.RequestOption{
				o.WithTitle("document title"),
				o.WithContent("document content"),
				o.WithEmoji("👍"),
				o.WithParentID("0193b335c62173de9547bab5dd0b5324"),
				o.WithAddLast(true),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"projectId": {"1"},
					"title":     {"document title"},
					"content":   {"document content"},
					"emoji":     {"👍"},
					"parentId":  {"0193b335c62173de9547bab5dd0b5324"},
					"addLast":   {"true"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Document.CreateJSON), nil
			},
			want: fixture.Document.Create,
		},

		"error-validation-projectID-zero": {
			projectID:             0,
			wantValidationTargets: []string{"projectID"},
		},
		"error-validation-opt": {
			projectID:             1,
			opts:                  []backlog.RequestOption{o.WithParentID("")},
			wantValidationTargets: []string{"parentID"},
		},
		"error-validation-all": {
			projectID:             0,
			opts:                  []backlog.RequestOption{o.WithParentID("")},
			wantValidationTargets: []string{"projectID", "parentID"},
		},

		"error-option-not-allowed": {
			projectID:   1,
			opts:        []backlog.RequestOption{o.WithCount(10)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},

		"error-client-network": {
			projectID: 1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectID:   1,
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectID: 1,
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

			got, err := c.Document.Create(ctx, tc.projectID, tc.opts...)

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

func TestDocumentService_Update(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Document.Option

	cases := map[string]struct {
		documentID string
		opt        backlog.RequestOption
		opts       []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Document
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-title": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			opt:        o.WithTitle("Updated title"),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/documents/0193b335c62173de9547bab5dd0b5324", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{"title": {"Updated title"}}, req.PostForm)
				return mock.NewResponse(fixture.Document.UpdateJSON), nil
			},
			want: fixture.Document.Update,
		},
		"success-title-and-emoji": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			opt:        o.WithTitle("Updated title"),
			opts:       []backlog.RequestOption{o.WithEmoji("📝")},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"title": {"Updated title"},
					"emoji": {"📝"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Document.UpdateJSON), nil
			},
			want: fixture.Document.Update,
		},
		"success-clear-emoji": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			opt:        o.WithoutEmoji(),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{"emoji": {""}}, req.PostForm)
				return mock.NewResponse(fixture.Document.UpdateJSON), nil
			},
			want: fixture.Document.Update,
		},

		"error-validation-documentID-empty": {
			documentID:            "",
			opt:                   o.WithTitle("title"),
			wantValidationTargets: []string{"documentID"},
		},
		"error-validation-emoji-empty": {
			documentID:            "0193b335c62173de9547bab5dd0b5324",
			opt:                   o.WithEmoji(""),
			wantValidationTargets: []string{"emoji"},
		},
		"error-validation-opt-no-title-or-emoji": {
			documentID:            "0193b335c62173de9547bab5dd0b5324",
			opt:                   oc.Option.CaptureHeader(&backlog.ResponseHeader{}),
			wantValidationTargets: []string{"opt"},
		},
		"error-validation-all": {
			documentID:            "",
			opt:                   oc.Option.CaptureHeader(&backlog.ResponseHeader{}),
			wantValidationTargets: []string{"documentID", "opt"},
		},

		"error-option-not-allowed": {
			documentID:  "0193b335c62173de9547bab5dd0b5324",
			opt:         o.WithContent("content"),
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},

		"error-client-network": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			opt:        o.WithTitle("title"),
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			documentID:  "0193b335c62173de9547bab5dd0b5324",
			opt:         o.WithTitle("title"),
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			opt:        o.WithTitle("title"),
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

			got, err := c.Document.Update(ctx, tc.documentID, tc.opt, tc.opts...)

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

func TestDocumentService_UpdateContent(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		documentID string
		content    string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.DocumentContentUpdate
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			content:    "# head\n\nUpdated document content",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/documents/0193b335c62173de9547bab5dd0b5324/content", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{"content": {"# head\n\nUpdated document content"}}, req.PostForm)
				return mock.NewResponse(fixture.Document.ContentUpdateJSON), nil
			},
			want: fixture.Document.ContentUpdate,
		},
		"success-no-change": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			content:    "hello",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`{"id": "0193b335c62173de9547bab5dd0b5324", "code": "NO_CHANGE"}`), nil
			},
			want: &backlog.DocumentContentUpdate{
				Document: backlog.Document{ID: "0193b335c62173de9547bab5dd0b5324"},
				Code:     "NO_CHANGE",
			},
		},

		"error-validation-content-empty": {
			documentID:            "0193b335c62173de9547bab5dd0b5324",
			content:               "",
			wantValidationTargets: []string{"content"},
		},
		"error-validation-all": {
			documentID:            "",
			content:               "",
			wantValidationTargets: []string{"documentID", "content"},
		},
		"error-validation-documentID-empty": {
			documentID:            "",
			content:               "hello",
			wantValidationTargets: []string{"documentID"},
		},
		"error-validation-documentID-slash": {
			documentID:            "a/b",
			content:               "hello",
			wantValidationTargets: []string{"documentID"},
		},

		"error-client-network": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			content:    "hello",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			documentID:  "0193b335c62173de9547bab5dd0b5324",
			content:     "hello",
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			content:    "hello",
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

			got, err := c.Document.UpdateContent(ctx, tc.documentID, tc.content)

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

func TestDocumentService_Delete(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		documentID string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Document
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/documents/0193b335c62173de9547bab5dd0b5324", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				assert.Empty(t, string(body))
				return mock.NewResponse(fixture.Document.DeleteJSON), nil
			},
			want: fixture.Document.Delete,
		},

		"error-validation-documentID-empty": {
			documentID:            "",
			wantValidationTargets: []string{"documentID"},
		},
		"error-validation-documentID-slash": {
			documentID:            "a/b",
			wantValidationTargets: []string{"documentID"},
		},

		"error-client-network": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			documentID:  "0193b335c62173de9547bab5dd0b5324",
			doFunc:      mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			documentID: "0193b335c62173de9547bab5dd0b5324",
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

			got, err := c.Document.Delete(ctx, tc.documentID)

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

func TestDocumentOptionService(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := c.Document.Option

	cases := map[string]struct {
		option    backlog.RequestOption
		key       string
		wantValue []string
	}{
		"with-add-last": {
			option:    o.WithAddLast(true),
			key:       option.ParamAddLast.Value(),
			wantValue: []string{"true"},
		},
		"with-content": {
			option:    o.WithContent("content"),
			key:       option.ParamContent.Value(),
			wantValue: []string{"content"},
		},
		"with-count": {
			option:    o.WithCount(20),
			key:       option.ParamCount.Value(),
			wantValue: []string{"20"},
		},
		"with-emoji": {
			option:    o.WithEmoji("👍"),
			key:       option.ParamEmoji.Value(),
			wantValue: []string{"👍"},
		},
		"without-emoji": {
			option:    o.WithoutEmoji(),
			key:       option.ParamEmoji.Value(),
			wantValue: []string{""},
		},
		"with-keyword": {
			option:    o.WithKeyword("design"),
			key:       option.ParamKeyword.Value(),
			wantValue: []string{"design"},
		},
		"with-offset": {
			option:    o.WithOffset(20),
			key:       option.ParamOffset.Value(),
			wantValue: []string{"20"},
		},
		"with-order": {
			option:    o.WithOrder(backlog.OrderDesc),
			key:       option.ParamOrder.Value(),
			wantValue: []string{"desc"},
		},
		"with-parent-id": {
			option:    o.WithParentID("0193b335c62173de9547bab5dd0b5324"),
			key:       option.ParamParentID.Value(),
			wantValue: []string{"0193b335c62173de9547bab5dd0b5324"},
		},
		"with-project-ids": {
			option:    o.WithProjectIDs([]int{1, 2}),
			key:       option.ParamProjectIDs.Value(),
			wantValue: []string{"1", "2"},
		},
		"with-sort": {
			option:    o.WithSort(backlog.DocumentSortCreated),
			key:       option.ParamSort.Value(),
			wantValue: []string{"created"},
		},
		"with-title": {
			option:    o.WithTitle("title"),
			key:       option.ParamTitle.Value(),
			wantValue: []string{"title"},
		},
		"with-title-empty": {
			option:    o.WithTitle(""),
			key:       option.ParamTitle.Value(),
			wantValue: []string{""},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			form := url.Values{}
			require.NoError(t, tc.option.Set(form))
			assert.Equal(t, tc.wantValue, form[tc.key])
		})
	}
}
