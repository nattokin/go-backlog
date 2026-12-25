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

func TestIssueCommentService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Issue.Comment.Option

	cases := map[string]struct {
		issueIDOrKey string
		opts         []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.IssueComment
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-options": {
			issueIDOrKey: "PRJ-1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1/comments", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.IssueComment.ListJSON), nil
			},
			want: fixture.IssueComment.List,
		},
		"success-by-numeric-id": {
			issueIDOrKey: "1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/issues/1/comments", req.URL.Path)
				return mock.NewResponse(fixture.IssueComment.ListJSON), nil
			},
			want: fixture.IssueComment.List,
		},
		"success-with-count-and-order": {
			issueIDOrKey: "PRJ-1",
			opts:         []backlog.RequestOption{o.WithCount(20), o.WithOrder(backlog.OrderAsc)},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"count": {"20"},
					"order": {"asc"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.IssueComment.ListJSON), nil
			},
			want: fixture.IssueComment.List,
		},
		"success-with-minID-maxID": {
			issueIDOrKey: "PRJ-1",
			opts:         []backlog.RequestOption{o.WithIDAfter(10), o.WithIDBefore(100)},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"minId": {"10"},
					"maxId": {"100"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.IssueComment.ListJSON), nil
			},
			want: fixture.IssueComment.List,
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-issueIDOrKey-zero": {
			issueIDOrKey:          "0",
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-opt-count-zero": {
			issueIDOrKey:          "PRJ-1",
			opts:                  []backlog.RequestOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			opts:                  []backlog.RequestOption{o.WithCount(0)},
			wantValidationTargets: []string{"issueIDOrKey", "count"},
		},

		"error-nil-option-with-valid-values": {
			issueIDOrKey: "PRJ-1",
			opts:         []backlog.RequestOption{o.WithCount(10), nil},
			assertError:  mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			issueIDOrKey: "",
			opts:         []backlog.RequestOption{nil},
			assertError:  mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			issueIDOrKey: "PRJ-1",
			opts:         []backlog.RequestOption{o.WithNotifiedUserIDs([]int{1})},
			assertError:  mock.ErrorAs[*backlog.UnsupportedOptionError](),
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

			got, err := c.Issue.Comment.List(ctx, tc.issueIDOrKey, tc.opts...)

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

func TestIssueCommentService_All(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Issue.Comment.Option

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
			assert.Equal(t, "/api/v2/issues/PRJ-1/comments", req.URL.Path)
			assert.Equal(t, pages[n-1].query, req.URL.Query())
			return mock.NewResponse(pages[n-1].body), nil
		}
	}

	cases := map[string]struct {
		issueIDOrKey string
		perPage      int
		opts         []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)
		// limit stops the iteration after that many comments when it is not 0.
		limit int

		want                  []*backlog.IssueComment
		wantIDs               []int
		assertError           assert.ErrorAssertionFunc
		assertIterError       assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-single-page": {
			issueIDOrKey: "PRJ-1",
			perPage:      100,
			doFunc:       pages(page{url.Values{"count": {"100"}}, fixture.IssueComment.ListJSON}),
			want:         fixture.IssueComment.List,
		},
		"success-multi-page": {
			issueIDOrKey: "PRJ-1",
			perPage:      2,
			doFunc: pages(
				page{url.Values{"count": {"2"}}, `[{"id":5},{"id":4}]`},
				page{url.Values{"count": {"2"}, "maxId": {"4"}}, `[{"id":3},{"id":2}]`},
				page{url.Values{"count": {"2"}, "maxId": {"2"}}, `[{"id":1}]`},
			),
			wantIDs: []int{5, 4, 3, 2, 1},
		},
		"success-multi-page-asc": {
			issueIDOrKey: "PRJ-1",
			perPage:      2,
			opts:         []backlog.RequestOption{o.WithOrder(backlog.OrderAsc)},
			doFunc: pages(
				page{url.Values{"count": {"2"}, "order": {"asc"}}, `[{"id":1},{"id":2}]`},
				page{url.Values{"count": {"2"}, "order": {"asc"}, "minId": {"2"}}, `[{"id":3}]`},
			),
			wantIDs: []int{1, 2, 3},
		},
		"success-exact-multiple-of-perPage": {
			issueIDOrKey: "PRJ-1",
			perPage:      2,
			doFunc: pages(
				page{url.Values{"count": {"2"}}, `[{"id":2},{"id":1}]`},
				page{url.Values{"count": {"2"}, "maxId": {"1"}}, `[]`},
			),
			wantIDs: []int{2, 1},
		},
		"success-with-all-options": {
			issueIDOrKey: "PRJ-1",
			perPage:      2,
			opts:         []backlog.RequestOption{o.WithIDAfter(10), o.WithIDBefore(20), o.WithOrder(backlog.OrderDesc)},
			doFunc: pages(
				page{url.Values{"count": {"2"}, "minId": {"10"}, "maxId": {"20"}, "order": {"desc"}}, `[{"id":19},{"id":15}]`},
				page{url.Values{"count": {"2"}, "minId": {"10"}, "maxId": {"15"}, "order": {"desc"}}, `[{"id":11}]`},
			),
			wantIDs: []int{19, 15, 11},
		},
		"success-break": {
			issueIDOrKey: "PRJ-1",
			perPage:      2,
			doFunc:       pages(page{url.Values{"count": {"2"}}, `[{"id":5},{"id":4}]`}),
			limit:        1,
			wantIDs:      []int{5},
		},

		"error-validation-perPage-zero": {
			issueIDOrKey:          "PRJ-1",
			perPage:               0,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-perPage-too-large": {
			issueIDOrKey:          "PRJ-1",
			perPage:               101,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			perPage:               0,
			opts:                  []backlog.RequestOption{o.WithIDAfter(0)},
			wantValidationTargets: []string{"issueIDOrKey", "perPage", "id"},
		},

		"error-nil-option": {
			issueIDOrKey: "PRJ-1",
			perPage:      10,
			opts:         []backlog.RequestOption{nil},
			assertError:  mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			issueIDOrKey: "PRJ-1",
			perPage:      10,
			opts:         []backlog.RequestOption{o.WithNotifiedUserIDs([]int{1})},
			assertError:  mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-count": {
			issueIDOrKey: "PRJ-1",
			perPage:      10,
			opts:         []backlog.RequestOption{o.WithCount(50)},
			assertError:  mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			issueIDOrKey: "PRJ-1",
			perPage:      10,
			opts:         []backlog.RequestOption{&failingSetOption{key: option.ParamOrder.Value()}},
			assertError:  mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			issueIDOrKey: "PRJ-1",
			perPage:      10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertIterError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
			perPage:      10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertIterError: mock.ErrorAs[*json.SyntaxError](),
		},
		"error-on-second-page": {
			issueIDOrKey: "PRJ-1",
			perPage:      2,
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

			seq, err := c.Issue.Comment.All(ctx, tc.issueIDOrKey, tc.perPage, tc.opts...)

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

			var got []*backlog.IssueComment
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

func TestIssueCommentService_Add(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Issue.Comment.Option

	cases := map[string]struct {
		issueIDOrKey string
		content      string
		opts         []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.IssueComment
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-required-only": {
			issueIDOrKey: "PRJ-1",
			content:      "This is a comment.",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1/comments", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"content": {"This is a comment."},
				}, req.PostForm)
				return mock.NewCreatedResponse(fixture.IssueComment.SingleJSON), nil
			},
			want: fixture.IssueComment.Single,
		},
		"success-with-notifiedUserIDs": {
			issueIDOrKey: "PRJ-1",
			content:      "Notifying users.",
			opts:         []backlog.RequestOption{o.WithNotifiedUserIDs([]int{5, 6})},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"content":          {"Notifying users."},
					"notifiedUserId[]": {"5", "6"},
				}, req.PostForm)
				return mock.NewCreatedResponse(fixture.IssueComment.SingleJSON), nil
			},
			want: fixture.IssueComment.Single,
		},
		"success-with-attachmentIDs": {
			issueIDOrKey: "PRJ-1",
			content:      "With attachments.",
			opts:         []backlog.RequestOption{o.WithAttachmentIDs([]int{7, 8})},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"content":        {"With attachments."},
					"attachmentId[]": {"7", "8"},
				}, req.PostForm)
				return mock.NewCreatedResponse(fixture.IssueComment.SingleJSON), nil
			},
			want: fixture.IssueComment.Single,
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			content:               "x",
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-issueIDOrKey-zero": {
			issueIDOrKey:          "0",
			content:               "x",
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-content-empty": {
			issueIDOrKey:          "PRJ-1",
			content:               "",
			wantValidationTargets: []string{"content"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			content:               "",
			opts:                  []backlog.RequestOption{o.WithNotifiedUserIDs([]int{0})},
			wantValidationTargets: []string{"issueIDOrKey", "content", "ids"},
		},

		"error-nil-option-with-valid-values": {
			issueIDOrKey: "PRJ-1",
			content:      "x",
			opts:         []backlog.RequestOption{nil},
			assertError:  mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			issueIDOrKey: "",
			content:      "",
			opts:         []backlog.RequestOption{nil},
			assertError:  mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-fixed-arg-content": {
			issueIDOrKey: "PRJ-1",
			content:      "x",
			opts:         []backlog.RequestOption{&failingSetOption{key: option.ParamContent.Value()}},
			assertError:  mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed": {
			issueIDOrKey: "PRJ-1",
			content:      "x",
			opts:         []backlog.RequestOption{o.WithCount(10)},
			assertError:  mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},

		"error-client-network": {
			issueIDOrKey: "PRJ-1",
			content:      "x",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			issueIDOrKey: "PRJ-1",
			content:      "x",
			doFunc:       mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:  mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
			content:      "x",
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

			got, err := c.Issue.Comment.Add(ctx, tc.issueIDOrKey, tc.content, tc.opts...)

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

func TestIssueCommentService_Count(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		issueIDOrKey string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  int
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			issueIDOrKey: "PRJ-1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1/comments/count", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(`{"count":7}`), nil
			},
			want: 7,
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

			got, err := c.Issue.Comment.Count(ctx, tc.issueIDOrKey)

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

func TestIssueCommentService_One(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		issueIDOrKey string
		commentID    int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.IssueComment
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1/comments/42", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.IssueComment.SingleJSON), nil
			},
			want: fixture.IssueComment.Single,
		},
		"success-issue-fields": {
			issueIDOrKey: "PRJ-1",
			commentID:    6586,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/issues/PRJ-1/comments/6586", req.URL.Path)
				return mock.NewResponse(fixture.IssueComment.SingleJSON), nil
			},
			want: fixture.IssueComment.Single,
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			commentID:             1,
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-commentID-zero": {
			issueIDOrKey:          "PRJ-1",
			commentID:             0,
			wantValidationTargets: []string{"commentID"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			commentID:             0,
			wantValidationTargets: []string{"issueIDOrKey", "commentID"},
		},

		"error-client-network": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			doFunc:       mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:  mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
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

			got, err := c.Issue.Comment.One(ctx, tc.issueIDOrKey, tc.commentID)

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

func TestIssueCommentService_Delete(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		issueIDOrKey string
		commentID    int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.IssueComment
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1/comments/42", req.URL.Path)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.IssueComment.SingleJSON), nil
			},
			want: fixture.IssueComment.Single,
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			commentID:             1,
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-commentID-zero": {
			issueIDOrKey:          "PRJ-1",
			commentID:             0,
			wantValidationTargets: []string{"commentID"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			commentID:             0,
			wantValidationTargets: []string{"issueIDOrKey", "commentID"},
		},

		"error-client-network": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			doFunc:       mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:  mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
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

			got, err := c.Issue.Comment.Delete(ctx, tc.issueIDOrKey, tc.commentID)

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

func TestIssueCommentService_Update(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		issueIDOrKey string
		commentID    int
		content      string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.IssueComment
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			content:      "Updated content.",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1/comments/42", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"content": {"Updated content."},
				}, req.PostForm)
				return mock.NewResponse(fixture.IssueComment.SingleJSON), nil
			},
			want: fixture.IssueComment.Single,
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			commentID:             1,
			content:               "x",
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-commentID-zero": {
			issueIDOrKey:          "PRJ-1",
			commentID:             0,
			content:               "x",
			wantValidationTargets: []string{"commentID"},
		},
		"error-validation-content-empty": {
			issueIDOrKey:          "PRJ-1",
			commentID:             1,
			content:               "",
			wantValidationTargets: []string{"content"},
		},
		"error-validation-content-whitespace": {
			issueIDOrKey:          "PRJ-1",
			commentID:             1,
			content:               " \t\n ",
			wantValidationTargets: []string{"content"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			commentID:             0,
			content:               "",
			wantValidationTargets: []string{"issueIDOrKey", "commentID", "content"},
		},

		"error-client-network": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			content:      "x",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			content:      "x",
			doFunc:       mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:  mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			content:      "x",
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

			got, err := c.Issue.Comment.Update(ctx, tc.issueIDOrKey, tc.commentID, tc.content)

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

func TestIssueCommentService_Notifications(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		issueIDOrKey string
		commentID    int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.Notification
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1/comments/42/notifications", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Notification.ListJSON), nil
			},
			want: fixture.Notification.List,
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			commentID:             1,
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-commentID-zero": {
			issueIDOrKey:          "PRJ-1",
			commentID:             0,
			wantValidationTargets: []string{"commentID"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			commentID:             0,
			wantValidationTargets: []string{"issueIDOrKey", "commentID"},
		},

		"error-client-network": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			doFunc:       mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:  mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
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

			got, err := c.Issue.Comment.Notifications(ctx, tc.issueIDOrKey, tc.commentID)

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

func TestIssueCommentService_Notify(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		issueIDOrKey string
		commentID    int
		userIDs      []int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.IssueComment
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			userIDs:      []int{5, 6},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1/comments/42/notifications", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"notifiedUserId[]": {"5", "6"},
				}, req.PostForm)
				return mock.NewResponse(fixture.IssueComment.SingleJSON), nil
			},
			want: fixture.IssueComment.Single,
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			commentID:             1,
			userIDs:               []int{5},
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-commentID-zero": {
			issueIDOrKey:          "PRJ-1",
			commentID:             0,
			userIDs:               []int{5},
			wantValidationTargets: []string{"commentID"},
		},
		"error-validation-userID-zero": {
			issueIDOrKey:          "PRJ-1",
			commentID:             42,
			userIDs:               []int{0},
			wantValidationTargets: []string{"userIDs"},
		},
		"error-validation-userIDs-empty": {
			issueIDOrKey:          "PRJ-1",
			commentID:             42,
			userIDs:               []int{},
			wantValidationTargets: []string{"userIDs"},
		},
		"error-validation-userIDs-nil": {
			issueIDOrKey:          "PRJ-1",
			commentID:             42,
			userIDs:               nil,
			wantValidationTargets: []string{"userIDs"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			commentID:             0,
			userIDs:               []int{0},
			wantValidationTargets: []string{"issueIDOrKey", "commentID", "userIDs"},
		},
		"error-validation-all-userIDs-empty": {
			issueIDOrKey:          "",
			commentID:             0,
			userIDs:               nil,
			wantValidationTargets: []string{"issueIDOrKey", "commentID", "userIDs"},
		},

		"error-client-network": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			userIDs:      []int{5},
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			userIDs:      []int{5},
			doFunc:       mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:  mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			userIDs:      []int{5},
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

			got, err := c.Issue.Comment.Notify(ctx, tc.issueIDOrKey, tc.commentID, tc.userIDs)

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

func TestIssueCommentOptionService(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	s := c.Issue.Comment.Option

	cases := map[string]struct {
		option   backlog.RequestOption
		wantType string
		wantKey  string // the request key; empty means the same as wantType
	}{
		"WithCount":           {option: s.WithCount(20), wantType: option.ParamCount.Value()},
		"WithIDBefore":        {option: s.WithIDBefore(100), wantType: option.ParamMaxID.Value()},
		"WithIDAfter":         {option: s.WithIDAfter(10), wantType: option.ParamMinID.Value()},
		"WithOrder":           {option: s.WithOrder(backlog.OrderAsc), wantType: option.ParamOrder.Value()},
		"WithNotifiedUserIDs": {option: s.WithNotifiedUserIDs([]int{1}), wantType: option.ParamNotifiedUserIDs.Value()},
		"WithAttachmentIDs":   {option: s.WithAttachmentIDs([]int{1}), wantType: option.ParamAttachmentIDs.Value()},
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
