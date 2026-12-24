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

func TestPullRequestService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.PullRequest.Option

	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		opts               []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.PullRequest
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-options": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/PRJ/git/repositories/repo1/pullRequests", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.PullRequest.ListJSON), nil
			},
			want: fixture.PullRequest.List,
		},
		"success-with-all-options": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			opts: []backlog.RequestOption{
				o.WithStatusIDs([]backlog.PullRequestStatusType{backlog.PullRequestStatusTypeOpen, backlog.PullRequestStatusTypeClosed}),
				o.WithAssigneeIDs([]int{10}),
				o.WithIssueIDs([]int{100}),
				o.WithCreatedUserIDs([]int{11}),
				o.WithOffset(5),
				o.WithCount(50),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"statusId[]":      {"1", "2"},
					"assigneeId[]":    {"10"},
					"issueId[]":       {"100"},
					"createdUserId[]": {"11"},
					"offset":          {"5"},
					"count":           {"50"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.PullRequest.ListJSON), nil
			},
			want: fixture.PullRequest.List,
		},
		"success-repository-id": {
			projectIDOrKey:     "1",
			repositoryIDOrName: "2",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/projects/1/git/repositories/2/pullRequests", req.URL.Path)
				return mock.NewResponse(fixture.PullRequest.ListJSON), nil
			},
			want: fixture.PullRequest.List,
		},
		"success-empty": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.PullRequest{},
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo1",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			repositoryIDOrName:    "repo1",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "",
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-repositoryIDOrName-zero": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "0",
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-opt-invalid-statusID": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			opts:                  []backlog.RequestOption{o.WithStatusIDs([]backlog.PullRequestStatusType{0})},
			wantValidationTargets: []string{"statuses"},
		},
		"error-validation-opt-empty-slices": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			opts: []backlog.RequestOption{
				o.WithStatusIDs(nil),
				o.WithAssigneeIDs(nil),
				o.WithIssueIDs(nil),
				o.WithCreatedUserIDs([]int{}),
			},
			wantValidationTargets: []string{"statuses", "ids", "ids", "ids"},
		},
		"error-validation-opt-invalid-count": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			opts:                  []backlog.RequestOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			opts:                  []backlog.RequestOption{o.WithCount(0)},
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "count"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			opts:               []backlog.RequestOption{o.WithCount(10), nil},
			assertError:        mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:     "",
			repositoryIDOrName: "",
			opts:               []backlog.RequestOption{nil},
			assertError:        mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			opts:               []backlog.RequestOption{o.WithSummary("summary")},
			assertError:        mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			projectIDOrKey:     "",
			repositoryIDOrName: "",
			opts:               []backlog.RequestOption{o.WithSummary("summary")},
			assertError:        mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			opts:               []backlog.RequestOption{&failingSetOption{key: option.ParamOffset.Value()}},
			assertError:        mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			doFunc:             mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:        mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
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

			got, err := c.PullRequest.List(ctx, tc.projectIDOrKey, tc.repositoryIDOrName, tc.opts...)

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

func TestPullRequestService_All(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.PullRequest.Option

	// pages returns a doFunc that serves the JSON bodies in order and checks
	// the offset and count of each request. It fails on an extra request.
	pages := func(perPage string, bodies ...string) func(*testing.T, *http.Request) (*http.Response, error) {
		var calls atomic.Int32
		return func(t *testing.T, req *http.Request) (*http.Response, error) {
			n := int(calls.Add(1))
			if n > len(bodies) {
				t.Errorf("unexpected request #%d", n)
				return nil, mock.ErrNetwork
			}
			assert.Equal(t, http.MethodGet, req.Method)
			assert.Equal(t, "/api/v2/projects/PRJ/git/repositories/repo1/pullRequests", req.URL.Path)
			assert.Equal(t, url.Values{
				"count":  {perPage},
				"offset": {[]string{"0", "2", "4"}[n-1]},
			}, req.URL.Query())
			return mock.NewResponse(bodies[n-1]), nil
		}
	}

	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		perPage            int
		opts               []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)
		// limit stops the iteration after that many pull requests when it is not 0.
		limit int

		want                  []*backlog.PullRequest
		wantNumbers           []int
		assertError           assert.ErrorAssertionFunc
		assertIterError       assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-single-page": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			perPage:            100,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/PRJ/git/repositories/repo1/pullRequests", req.URL.Path)
				assert.Equal(t, url.Values{
					"count":  {"100"},
					"offset": {"0"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.PullRequest.ListJSON), nil
			},
			want: fixture.PullRequest.List,
		},
		"success-multi-page": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			perPage:            2,
			doFunc:             pages("2", fixture.PullRequest.ListJSON, fixture.PullRequest.LastPageJSON),
			wantNumbers:        []int{1, 2, 3},
		},
		"success-exact-multiple-of-perPage": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			perPage:            2,
			doFunc:             pages("2", fixture.PullRequest.ListJSON, `[]`),
			wantNumbers:        []int{1, 2},
		},
		"success-break": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			perPage:            2,
			doFunc:             pages("2", fixture.PullRequest.ListJSON),
			limit:              1,
			want:               fixture.PullRequest.List[:1],
		},
		"success-with-all-options": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			perPage:            10,
			opts: []backlog.RequestOption{
				o.WithStatusIDs([]backlog.PullRequestStatusType{backlog.PullRequestStatusTypeOpen, backlog.PullRequestStatusTypeClosed}),
				o.WithAssigneeIDs([]int{10}),
				o.WithIssueIDs([]int{100}),
				o.WithCreatedUserIDs([]int{11}),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"count":           {"10"},
					"offset":          {"0"},
					"statusId[]":      {"1", "2"},
					"assigneeId[]":    {"10"},
					"issueId[]":       {"100"},
					"createdUserId[]": {"11"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.PullRequest.ListJSON), nil
			},
			want: fixture.PullRequest.List,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo1",
			perPage:               10,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "",
			perPage:               10,
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-perPage-zero": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			perPage:               0,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-perPage-too-large": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			perPage:               101,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			perPage:               0,
			opts:                  []backlog.RequestOption{o.WithStatusIDs([]backlog.PullRequestStatusType{0})},
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "perPage", "statuses"},
		},

		"error-nil-option": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			perPage:            10,
			opts:               []backlog.RequestOption{nil},
			assertError:        mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			perPage:            10,
			opts:               []backlog.RequestOption{o.WithSummary("summary")},
			assertError:        mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-offset": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			perPage:            10,
			opts:               []backlog.RequestOption{o.WithOffset(5)},
			assertError:        mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-count": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			perPage:            10,
			opts:               []backlog.RequestOption{o.WithCount(50)},
			assertError:        mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			perPage:            10,
			opts:               []backlog.RequestOption{&failingSetOption{key: option.ParamIssueIDs.Value()}},
			assertError:        mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			perPage:            10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertIterError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			perPage:            10,
			doFunc:             mock.IgnoreT(mock.NewInternalServerErrorDoFunc()),
			assertIterError:    mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			perPage:            10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertIterError: mock.ErrorAs[*json.SyntaxError](),
		},
		"error-on-second-page": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			perPage:            2,
			doFunc: func() func(*testing.T, *http.Request) (*http.Response, error) {
				first := pages("2", fixture.PullRequest.ListJSON)
				var calls atomic.Int32
				return func(t *testing.T, req *http.Request) (*http.Response, error) {
					if calls.Add(1) == 1 {
						return first(t, req)
					}
					return mock.NewNotFoundResponse(), nil
				}
			}(),
			wantNumbers:     []int{1, 2},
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

			seq, err := c.PullRequest.All(ctx, tc.projectIDOrKey, tc.repositoryIDOrName, tc.perPage, tc.opts...)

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

			var got []*backlog.PullRequest
			var iterErr error
			for pr, err := range seq {
				if err != nil {
					assert.Nil(t, pr)
					iterErr = err
					break
				}
				got = append(got, pr)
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
			gotNumbers := make([]int, len(got))
			for i, pr := range got {
				gotNumbers[i] = pr.Number
			}
			if tc.wantNumbers == nil {
				tc.wantNumbers = []int{}
			}
			assert.Equal(t, tc.wantNumbers, gotNumbers)
		})
	}
}

func TestPullRequestService_Count(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.PullRequest.Option

	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		opts               []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  int
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-options": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/PRJ/git/repositories/repo1/pullRequests/count", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(`{"count":5}`), nil
			},
			want: 5,
		},
		"success-with-all-options": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			opts: []backlog.RequestOption{
				o.WithStatusIDs([]backlog.PullRequestStatusType{backlog.PullRequestStatusTypeOpen, backlog.PullRequestStatusTypeClosed}),
				o.WithAssigneeIDs([]int{10, 20}),
				o.WithIssueIDs([]int{100}),
				o.WithCreatedUserIDs([]int{11}),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"statusId[]":      {"1", "2"},
					"assigneeId[]":    {"10", "20"},
					"issueId[]":       {"100"},
					"createdUserId[]": {"11"},
				}, req.URL.Query())
				return mock.NewResponse(`{"count":2}`), nil
			},
			want: 2,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo1",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "",
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-opt-single": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			opts:                  []backlog.RequestOption{&failingCheckOption{key: option.ParamStatusIDs.Value()}},
			wantValidationTargets: []string{"statusId[]"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			opts:                  []backlog.RequestOption{&failingCheckOption{key: option.ParamStatusIDs.Value()}},
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "statusId[]"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			opts:               []backlog.RequestOption{o.WithIssueIDs([]int{1}), nil},
			assertError:        mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:     "",
			repositoryIDOrName: "",
			opts:               []backlog.RequestOption{nil},
			assertError:        mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			opts:               []backlog.RequestOption{o.WithCount(10)},
			assertError:        mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			projectIDOrKey:     "",
			repositoryIDOrName: "",
			opts:               []backlog.RequestOption{o.WithCount(10)},
			assertError:        mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			opts:               []backlog.RequestOption{&failingSetOption{key: option.ParamAssigneeIDs.Value()}},
			assertError:        mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			doFunc:             mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:        mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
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

			got, err := c.PullRequest.Count(ctx, tc.projectIDOrKey, tc.repositoryIDOrName, tc.opts...)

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

func TestPullRequestService_One(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		prNumber           int

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.PullRequest
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/projects/PRJ/git/repositories/repo1/pullRequests/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.PullRequest.SingleJSON), nil
			},
			want: &fixture.PullRequest.Single,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo1",
			prNumber:              1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "",
			prNumber:              1,
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-prNumber-zero": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			prNumber:              0,
			wantValidationTargets: []string{"prNumber"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			prNumber:              0,
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "prNumber"},
		},

		"error-client-network": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			doFunc:             mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:        mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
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

			got, err := c.PullRequest.One(ctx, tc.projectIDOrKey, tc.repositoryIDOrName, tc.prNumber)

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

func TestPullRequestService_Create(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.PullRequest.Option

	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		summary            string
		description        string
		base               string
		branch             string
		opts               []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.PullRequest
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-required-only": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			summary:            "test PR",
			description:        "test description",
			base:               "main",
			branch:             "feature/foo",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/projects/PRJ/git/repositories/repo1/pullRequests", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"summary":     {"test PR"},
					"description": {"test description"},
					"base":        {"main"},
					"branch":      {"feature/foo"},
				}, req.PostForm)
				return mock.NewResponse(fixture.PullRequest.SingleJSON), nil
			},
			want: &fixture.PullRequest.Single,
		},
		"success-with-options": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			summary:            "test PR",
			description:        "test description",
			base:               "main",
			branch:             "feature/foo",
			opts: []backlog.RequestOption{
				o.WithIssueID(10),
				o.WithAssigneeID(5),
				o.WithNotifiedUserIDs([]int{6, 7}),
				o.WithAttachmentIDs([]int{8}),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"summary":          {"test PR"},
					"description":      {"test description"},
					"base":             {"main"},
					"branch":           {"feature/foo"},
					"issueId":          {"10"},
					"assigneeId":       {"5"},
					"notifiedUserId[]": {"6", "7"},
					"attachmentId[]":   {"8"},
				}, req.PostForm)
				return mock.NewResponse(fixture.PullRequest.SingleJSON), nil
			},
			want: &fixture.PullRequest.Single,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo1",
			summary:               "test PR",
			description:           "test description",
			base:                  "main",
			branch:                "feature/foo",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "",
			summary:               "test PR",
			description:           "test description",
			base:                  "main",
			branch:                "feature/foo",
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-summary-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			summary:               "",
			description:           "test description",
			base:                  "main",
			branch:                "feature/foo",
			wantValidationTargets: []string{"summary"},
		},
		"error-validation-base-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			summary:               "test PR",
			description:           "test description",
			base:                  "",
			branch:                "feature/foo",
			wantValidationTargets: []string{"base"},
		},
		"error-validation-branch-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			summary:               "test PR",
			description:           "test description",
			base:                  "main",
			branch:                "",
			wantValidationTargets: []string{"branch"},
		},
		"error-validation-opt-single": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			summary:               "test PR",
			description:           "test description",
			base:                  "main",
			branch:                "feature/foo",
			opts:                  []backlog.RequestOption{o.WithAssigneeID(0)},
			wantValidationTargets: []string{"id"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			summary:               "",
			description:           "",
			base:                  "",
			branch:                "",
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "summary", "base", "branch"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			summary:            "test PR",
			description:        "test description",
			base:               "main",
			branch:             "feature/foo",
			opts:               []backlog.RequestOption{o.WithIssueID(1), nil},
			assertError:        mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:     "",
			repositoryIDOrName: "",
			summary:            "",
			description:        "",
			base:               "",
			branch:             "",
			opts:               []backlog.RequestOption{nil},
			assertError:        mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-fixed-arg-summary": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			summary:            "test PR",
			description:        "test description",
			base:               "main",
			branch:             "feature/foo",
			opts:               []backlog.RequestOption{o.WithSummary("other")},
			assertError:        mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-fixed-arg-description": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			summary:            "test PR",
			description:        "test description",
			base:               "main",
			branch:             "feature/foo",
			opts:               []backlog.RequestOption{o.WithDescription("other")},
			assertError:        mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-fixed-arg-base": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			summary:            "test PR",
			description:        "test description",
			base:               "main",
			branch:             "feature/foo",
			opts:               []backlog.RequestOption{&failingSetOption{key: option.ParamBase.Value()}},
			assertError:        mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-fixed-arg-branch": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			summary:            "test PR",
			description:        "test description",
			base:               "main",
			branch:             "feature/foo",
			opts:               []backlog.RequestOption{&failingSetOption{key: option.ParamBranch.Value()}},
			assertError:        mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			summary:            "test PR",
			description:        "test description",
			base:               "main",
			branch:             "feature/foo",
			opts:               []backlog.RequestOption{o.WithComment("note")},
			assertError:        mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			projectIDOrKey:     "",
			repositoryIDOrName: "",
			summary:            "",
			description:        "",
			base:               "",
			branch:             "",
			opts:               []backlog.RequestOption{o.WithComment("note")},
			assertError:        mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			summary:            "test PR",
			description:        "test description",
			base:               "main",
			branch:             "feature/foo",
			opts:               []backlog.RequestOption{&failingSetOption{key: option.ParamIssueID.Value()}},
			assertError:        mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			summary:            "test PR",
			description:        "test description",
			base:               "main",
			branch:             "feature/foo",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			summary:            "test PR",
			description:        "test description",
			base:               "main",
			branch:             "feature/foo",
			doFunc:             mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:        mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			summary:            "test PR",
			description:        "test description",
			base:               "main",
			branch:             "feature/foo",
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

			got, err := c.PullRequest.Create(ctx, tc.projectIDOrKey, tc.repositoryIDOrName, tc.summary, tc.description, tc.base, tc.branch, tc.opts...)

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

func TestPullRequestService_Update(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.PullRequest.Option

	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		prNumber           int
		opt                backlog.RequestOption
		opts               []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.PullRequest
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-summary": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			opt:                o.WithSummary("Updated PR"),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/projects/PRJ/git/repositories/repo1/pullRequests/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"summary": {"Updated PR"},
				}, req.PostForm)
				return mock.NewResponse(fixture.PullRequest.SingleJSON), nil
			},
			want: &fixture.PullRequest.Single,
		},
		"success-with-comment": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			opt:                o.WithSummary("Updated PR"),
			opts: []backlog.RequestOption{
				o.WithComment("looks good"),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"summary": {"Updated PR"},
					"comment": {"looks good"},
				}, req.PostForm)
				return mock.NewResponse(fixture.PullRequest.SingleJSON), nil
			},
			want: &fixture.PullRequest.Single,
		},
		"success-with-issueID": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			opt:                o.WithIssueID(42),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"issueId": {"42"},
				}, req.PostForm)
				return mock.NewResponse(fixture.PullRequest.SingleJSON), nil
			},
			want: &fixture.PullRequest.Single,
		},
		"success-clear-fields": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			opt:                o.WithoutAssignee(),
			opts:               []backlog.RequestOption{o.WithoutIssue()},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"assigneeId": {""},
					"issueId":    {""},
				}, req.PostForm)
				return mock.NewResponse(fixture.PullRequest.SingleJSON), nil
			},
			want: &fixture.PullRequest.Single,
		},
		"success-all-options": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			opt:                o.WithSummary("Updated PR"),
			opts: []backlog.RequestOption{
				o.WithDescription("desc"),
				o.WithIssueID(42),
				o.WithAssigneeID(5),
				o.WithNotifiedUserIDs([]int{6, 7}),
				o.WithComment("looks good"),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"summary":          {"Updated PR"},
					"description":      {"desc"},
					"issueId":          {"42"},
					"assigneeId":       {"5"},
					"notifiedUserId[]": {"6", "7"},
					"comment":          {"looks good"},
				}, req.PostForm)
				return mock.NewResponse(fixture.PullRequest.SingleJSON), nil
			},
			want: &fixture.PullRequest.Single,
		},

		"error-validation-opt-no-parameter": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			prNumber:              1,
			opt:                   oc.Option.CaptureHeader(&backlog.ResponseHeader{}),
			wantValidationTargets: []string{"opt"},
		},
		"error-validation-opt-no-parameter-empty-slice": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			prNumber:              1,
			opt:                   o.WithNotifiedUserIDs(nil),
			wantValidationTargets: []string{"opt"},
		},
		"error-validation-opt-no-parameter-and-projectIDOrKey": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo1",
			prNumber:              1,
			opt:                   oc.Option.CaptureHeader(&backlog.ResponseHeader{}),
			wantValidationTargets: []string{"projectIDOrKey", "opt"},
		},
		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo1",
			prNumber:              1,
			opt:                   o.WithSummary("x"),
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "",
			prNumber:              1,
			opt:                   o.WithSummary("x"),
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-prNumber-zero": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			prNumber:              0,
			opt:                   o.WithSummary("x"),
			wantValidationTargets: []string{"prNumber"},
		},
		"error-validation-fixed-option": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo1",
			prNumber:              1,
			opt:                   o.WithAssigneeID(0),
			wantValidationTargets: []string{"id"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			prNumber:              0,
			opt:                   o.WithSummary(""),
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "prNumber", "summary"},
		},

		"error-nil-fixed-option": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			opt:                nil,
			assertError:        mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-valid-values": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			opt:                o.WithSummary("x"),
			opts:               []backlog.RequestOption{nil},
			assertError:        mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:     "",
			repositoryIDOrName: "",
			prNumber:           0,
			opt:                o.WithSummary(""),
			opts:               []backlog.RequestOption{nil},
			assertError:        mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			opt:                &failingSetOption{key: option.ParamBase.Value()},
			assertError:        mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			projectIDOrKey:     "",
			repositoryIDOrName: "",
			prNumber:           0,
			opt:                &failingSetOption{key: option.ParamBase.Value()},
			assertError:        mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			opt:                &failingSetOption{key: option.ParamComment.Value()},
			assertError:        mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			opt:                o.WithSummary("x"),
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			opt:                o.WithSummary("x"),
			doFunc:             mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:        mock.ErrorAs[*backlog.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo1",
			prNumber:           1,
			opt:                o.WithSummary("x"),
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

			got, err := c.PullRequest.Update(ctx, tc.projectIDOrKey, tc.repositoryIDOrName, tc.prNumber, tc.opt, tc.opts...)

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

func TestPullRequestStarService(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	cases := map[string]struct {
		doFunc func(t *testing.T, req *http.Request) (*http.Response, error)
		call   func(t *testing.T, c *backlog.Client)
	}{
		"Add": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/stars", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, "2", req.FormValue("pullRequestId"))
				return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				err := c.PullRequest.Star.Add(ctx, 2)
				require.NoError(t, err)
			},
		},
		"Add/error": {
			doFunc: mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				err := c.PullRequest.Star.Add(ctx, 2)
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
		"Remove": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/stars/42", req.URL.Path)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				form, err := url.ParseQuery(string(body))
				require.NoError(t, err)
				assert.Empty(t, form)
				return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				err := c.PullRequest.Star.Remove(ctx, 42)
				require.NoError(t, err)
			},
		},
		"Remove/error": {
			doFunc: mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				err := c.PullRequest.Star.Remove(ctx, 42)
				var target *backlog.APIResponseError
				assert.ErrorAs(t, err, &target)
			},
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, func(req *http.Request) (*http.Response, error) {
				return tc.doFunc(t, req)
			})))
			require.NoError(t, err)
			tc.call(t, c)
		})
	}
}

func TestPullRequestOptionService(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	s := c.PullRequest.Option

	cases := map[string]struct {
		option   backlog.RequestOption
		wantType string
		wantKey  string // the request key; empty means the same as wantType
	}{
		"WithAssigneeID":      {option: s.WithAssigneeID(1), wantType: option.ParamAssigneeID.Value()},
		"WithAssigneeIDs":     {option: s.WithAssigneeIDs([]int{1}), wantType: option.ParamAssigneeIDs.Value()},
		"WithAttachmentIDs":   {option: s.WithAttachmentIDs([]int{1}), wantType: option.ParamAttachmentIDs.Value()},
		"WithComment":         {option: s.WithComment("note"), wantType: option.ParamComment.Value()},
		"WithCount":           {option: s.WithCount(20), wantType: option.ParamCount.Value()},
		"WithCreatedUserIDs":  {option: s.WithCreatedUserIDs([]int{1}), wantType: option.ParamCreatedUserIDs.Value()},
		"WithDescription":     {option: s.WithDescription("desc"), wantType: option.ParamDescription.Value()},
		"WithIssueID":         {option: s.WithIssueID(1), wantType: option.ParamIssueID.Value()},
		"WithIssueIDs":        {option: s.WithIssueIDs([]int{1}), wantType: option.ParamIssueIDs.Value()},
		"WithNotifiedUserIDs": {option: s.WithNotifiedUserIDs([]int{1}), wantType: option.ParamNotifiedUserIDs.Value()},
		"WithOffset":          {option: s.WithOffset(0), wantType: option.ParamOffset.Value()},
		"WithStatusIDs":       {option: s.WithStatusIDs([]backlog.PullRequestStatusType{backlog.PullRequestStatusTypeOpen}), wantType: option.ParamStatusIDs.Value()},
		"WithSummary":         {option: s.WithSummary("summary"), wantType: option.ParamSummary.Value()},
		"WithoutAssignee":     {option: s.WithoutAssignee(), wantType: option.ClearAssigneeID.Value(), wantKey: "assigneeId"},
		"WithoutIssue":        {option: s.WithoutIssue(), wantType: option.ClearIssueID.Value(), wantKey: "issueId"},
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

func TestPullRequestStatus_Is(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		status *backlog.PullRequestStatus
		t      backlog.PullRequestStatusType
		want   bool
	}{
		"match": {
			status: &backlog.PullRequestStatus{ID: 3, Name: "Merged"},
			t:      backlog.PullRequestStatusTypeMerged,
			want:   true,
		},
		"mismatch": {
			status: &backlog.PullRequestStatus{ID: 1, Name: "Open"},
			t:      backlog.PullRequestStatusTypeMerged,
			want:   false,
		},
		"nil": {
			status: nil,
			t:      backlog.PullRequestStatusTypeOpen,
			want:   false,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, tc.status.Is(tc.t))
		})
	}
}
