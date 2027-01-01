package backlog_test

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	backlog "github.com/nattokin/go-backlog"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
)

func TestIssueService_List(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Issue.Option

	cases := map[string]struct {
		opts []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.Issue
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-option": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/issues", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			want: fixture.Issue.List,
		},
		"success-with-custom-field-filters": {
			opts: []backlog.RequestOption{
				o.WithCustomFieldFilterKeyword(1, "text"),
				o.WithCustomFieldFilterNumberMin(2, -1.5),
				o.WithCustomFieldFilterNumberMax(2, 10),
				o.WithCustomFieldFilterDateSince(3, "2024-05-01"),
				o.WithCustomFieldFilterDateUntil(3, "2024-08-31"),
				o.WithCustomFieldFilterItems(4, []int{101, 202}),
				o.WithCustomFieldSort(5),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/issues", req.URL.Path)
				assert.Equal(t, url.Values{
					"customField_1":     {"text"},
					"customField_2_min": {"-1.5"},
					"customField_2_max": {"10"},
					"customField_3_min": {"2024-05-01"},
					"customField_3_max": {"2024-08-31"},
					"customField_4[]":   {"101", "202"},
					"sort":              {"customField_5"},
				}, req.URL.Query())
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.Issue{},
		},
		"success-with-all-options": {
			opts: []backlog.RequestOption{
				o.WithProjectIDs([]int{1}),
				o.WithIssueTypeIDs([]int{2}),
				o.WithCategoryIDs([]int{3}),
				o.WithVersionIDs([]int{4}),
				o.WithMilestoneIDs([]int{5}),
				o.WithStatusIDs([]int{1}),
				o.WithPriorityIDs([]int{2}),
				o.WithAssigneeIDs([]int{10}),
				o.WithCreatedUserIDs([]int{11}),
				o.WithResolutionIDs([]int{1}),
				o.WithParentChild(backlog.IssueParentChildAll),
				o.WithHasAttachment(true),
				o.WithHasSharedFile(true),
				o.WithCreatedSince("2024-01-01"),
				o.WithCreatedUntil("2024-12-31"),
				o.WithUpdatedSince("2024-02-01"),
				o.WithUpdatedUntil("2024-11-30"),
				o.WithStartDateSince("2024-03-01"),
				o.WithStartDateUntil("2024-10-31"),
				o.WithDueDateSince("2024-04-01"),
				o.WithDueDateUntil("2024-09-30"),
				o.WithHasNoDueDate(),
				o.WithIDs([]int{100}),
				o.WithParentIssueIDs([]int{200}),
				o.WithKeyword("test"),
				o.WithSort(backlog.IssueSortCreated),
				o.WithOrder(backlog.OrderAsc),
				o.WithExpand([]backlog.IssueExpand{backlog.IssueExpandChildIssueSummary}),
				o.WithOffset(10),
				o.WithCount(50),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"projectId[]":     {"1"},
					"issueTypeId[]":   {"2"},
					"categoryId[]":    {"3"},
					"versionId[]":     {"4"},
					"milestoneId[]":   {"5"},
					"statusId[]":      {"1"},
					"priorityId[]":    {"2"},
					"assigneeId[]":    {"10"},
					"createdUserId[]": {"11"},
					"resolutionId[]":  {"1"},
					"parentChild":     {"0"},
					"attachment":      {"true"},
					"sharedFile":      {"true"},
					"createdSince":    {"2024-01-01"},
					"createdUntil":    {"2024-12-31"},
					"updatedSince":    {"2024-02-01"},
					"updatedUntil":    {"2024-11-30"},
					"startDateSince":  {"2024-03-01"},
					"startDateUntil":  {"2024-10-31"},
					"dueDateSince":    {"2024-04-01"},
					"dueDateUntil":    {"2024-09-30"},
					"hasDueDate":      {"false"},
					"id[]":            {"100"},
					"parentIssueId[]": {"200"},
					"keyword":         {"test"},
					"sort":            {"created"},
					"order":           {"asc"},
					"expand[]":        {"childIssueSummary"},
					"offset":          {"10"},
					"count":           {"50"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			want: fixture.Issue.List,
		},
		"success-with-multiple-values": {
			opts: []backlog.RequestOption{
				o.WithKeyword("bug"),
				o.WithProjectIDs([]int{10, 20}),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"keyword":     {"bug"},
					"projectId[]": {"10", "20"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			want: fixture.Issue.List,
		},
		"success-empty": {
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.Issue{},
		},

		"error-validation-opt-projectIDs": {
			opts:                  []backlog.RequestOption{o.WithProjectIDs([]int{0})},
			wantValidationTargets: []string{"ids"},
		},
		"error-validation-opt-empty-slices": {
			opts: []backlog.RequestOption{
				o.WithProjectIDs(nil),
				o.WithIssueTypeIDs(nil),
				o.WithCategoryIDs(nil),
				o.WithVersionIDs(nil),
				o.WithMilestoneIDs([]int{}),
				o.WithStatusIDs(nil),
				o.WithPriorityIDs(nil),
				o.WithAssigneeIDs(nil),
				o.WithCreatedUserIDs(nil),
				o.WithResolutionIDs(nil),
				o.WithIDs(nil),
				o.WithParentIssueIDs([]int{}),
			},
			wantValidationTargets: slices.Repeat([]string{"ids"}, 12),
		},
		"error-validation-opt-sort": {
			opts:                  []backlog.RequestOption{o.WithSort("")},
			wantValidationTargets: []string{"sort"},
		},
		"error-validation-opt-parentChild": {
			opts:                  []backlog.RequestOption{o.WithParentChild(-1)},
			wantValidationTargets: []string{"parentChild"},
		},
		"error-validation-opt-count": {
			opts:                  []backlog.RequestOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-opt-offset": {
			opts:                  []backlog.RequestOption{o.WithOffset(-1)},
			wantValidationTargets: []string{"offset"},
		},
		"error-validation-opt-multiple": {
			opts:                  []backlog.RequestOption{o.WithProjectIDs([]int{0}), o.WithCount(0)},
			wantValidationTargets: []string{"ids", "count"},
		},

		"error-nil-option-with-valid-values": {
			opts:        []backlog.RequestOption{o.WithProjectIDs([]int{1}), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			opts:        []backlog.RequestOption{o.WithProjectIDs([]int{0}), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			opts:        []backlog.RequestOption{o.WithSummary("summary")},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-duplicate": {
			opts:        []backlog.RequestOption{o.WithKeyword("a"), o.WithProjectIDs([]int{1}), o.WithKeyword("b")},
			assertError: mock.ErrorAs[*backlog.DuplicateOptionError](),
		},
		"error-option-duplicate-slice": {
			opts:        []backlog.RequestOption{o.WithProjectIDs([]int{1}), o.WithProjectIDs([]int{2})},
			assertError: mock.ErrorAs[*backlog.DuplicateOptionError](),
		},
		"error-option-duplicate-with-invalid-values": {
			opts:        []backlog.RequestOption{o.WithProjectIDs([]int{0}), o.WithProjectIDs([]int{0})},
			assertError: mock.ErrorAs[*backlog.DuplicateOptionError](),
		},
		"error-option-set-failed": {
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamKeyword.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			doFunc:      mock.IgnoreT(mock.NewInternalServerErrorDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIError](),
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

			got, err := c.Issue.List(ctx, tc.opts...)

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

func TestIssueService_All(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Issue.Option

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
			assert.Equal(t, "/api/v2/issues", req.URL.Path)
			assert.Equal(t, url.Values{
				"count":  {perPage},
				"offset": {[]string{"0", "2", "4"}[n-1]},
			}, req.URL.Query())
			return mock.NewResponse(bodies[n-1]), nil
		}
	}

	cases := map[string]struct {
		perPage int
		opts    []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)
		// limit stops the iteration after that many issues when it is not 0.
		limit int

		want                  []*backlog.Issue
		wantIDs               []int
		assertError           assert.ErrorAssertionFunc
		assertIterError       assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-single-page": {
			perPage: 100,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/issues", req.URL.Path)
				assert.Equal(t, url.Values{
					"count":  {"100"},
					"offset": {"0"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			want: fixture.Issue.List,
		},
		"success-multi-page": {
			perPage: 2,
			doFunc:  pages("2", fixture.Issue.ListJSON, fixture.Issue.LastPageJSON),
			wantIDs: []int{1, 2, 3},
		},
		"success-exact-multiple-of-perPage": {
			perPage: 2,
			doFunc:  pages("2", fixture.Issue.ListJSON, `[]`),
			wantIDs: []int{1, 2},
		},
		"success-break": {
			perPage: 2,
			doFunc:  pages("2", fixture.Issue.ListJSON),
			limit:   1,
			want:    fixture.Issue.List[:1],
		},
		"success-with-custom-field-filters": {
			perPage: 2,
			opts: []backlog.RequestOption{
				o.WithCustomFieldFilterKeyword(1, "text"),
				o.WithCustomFieldFilterNumberMin(2, -1.5),
				o.WithCustomFieldFilterNumberMax(2, 10),
				o.WithCustomFieldFilterDateSince(3, "2024-05-01"),
				o.WithCustomFieldFilterDateUntil(3, "2024-08-31"),
				o.WithCustomFieldFilterItems(4, []int{101, 202}),
				o.WithCustomFieldSort(5),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/issues", req.URL.Path)
				assert.Equal(t, url.Values{
					"customField_1":     {"text"},
					"customField_2_min": {"-1.5"},
					"customField_2_max": {"10"},
					"customField_3_min": {"2024-05-01"},
					"customField_3_max": {"2024-08-31"},
					"customField_4[]":   {"101", "202"},
					"sort":              {"customField_5"},
					"count":             {"2"},
					"offset":            {"0"},
				}, req.URL.Query())
				return mock.NewResponse(`[]`), nil
			},
			wantIDs: []int{},
		},
		"success-with-all-options": {
			perPage: 10,
			opts: []backlog.RequestOption{
				o.WithProjectIDs([]int{1}),
				o.WithIssueTypeIDs([]int{2}),
				o.WithCategoryIDs([]int{3}),
				o.WithVersionIDs([]int{4}),
				o.WithMilestoneIDs([]int{5}),
				o.WithStatusIDs([]int{1}),
				o.WithPriorityIDs([]int{2}),
				o.WithAssigneeIDs([]int{10}),
				o.WithCreatedUserIDs([]int{11}),
				o.WithResolutionIDs([]int{1}),
				o.WithParentChild(backlog.IssueParentChildAll),
				o.WithHasAttachment(true),
				o.WithHasSharedFile(true),
				o.WithCreatedSince("2024-01-01"),
				o.WithCreatedUntil("2024-12-31"),
				o.WithUpdatedSince("2024-02-01"),
				o.WithUpdatedUntil("2024-11-30"),
				o.WithStartDateSince("2024-03-01"),
				o.WithStartDateUntil("2024-10-31"),
				o.WithDueDateSince("2024-04-01"),
				o.WithDueDateUntil("2024-09-30"),
				o.WithHasNoDueDate(),
				o.WithIDs([]int{100}),
				o.WithParentIssueIDs([]int{200}),
				o.WithKeyword("test"),
				o.WithSort(backlog.IssueSortCreated),
				o.WithOrder(backlog.OrderAsc),
				o.WithExpand([]backlog.IssueExpand{backlog.IssueExpandChildIssueSummary}),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"count":           {"10"},
					"offset":          {"0"},
					"projectId[]":     {"1"},
					"issueTypeId[]":   {"2"},
					"categoryId[]":    {"3"},
					"versionId[]":     {"4"},
					"milestoneId[]":   {"5"},
					"statusId[]":      {"1"},
					"priorityId[]":    {"2"},
					"assigneeId[]":    {"10"},
					"createdUserId[]": {"11"},
					"resolutionId[]":  {"1"},
					"parentChild":     {"0"},
					"attachment":      {"true"},
					"sharedFile":      {"true"},
					"createdSince":    {"2024-01-01"},
					"createdUntil":    {"2024-12-31"},
					"updatedSince":    {"2024-02-01"},
					"updatedUntil":    {"2024-11-30"},
					"startDateSince":  {"2024-03-01"},
					"startDateUntil":  {"2024-10-31"},
					"dueDateSince":    {"2024-04-01"},
					"dueDateUntil":    {"2024-09-30"},
					"hasDueDate":      {"false"},
					"id[]":            {"100"},
					"parentIssueId[]": {"200"},
					"keyword":         {"test"},
					"sort":            {"created"},
					"order":           {"asc"},
					"expand[]":        {"childIssueSummary"},
				}, req.URL.Query())
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			want: fixture.Issue.List,
		},

		"error-validation-perPage-zero": {
			perPage:               0,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-perPage-too-large": {
			perPage:               101,
			wantValidationTargets: []string{"perPage"},
		},
		"error-validation-opt": {
			perPage:               10,
			opts:                  []backlog.RequestOption{o.WithProjectIDs([]int{0})},
			wantValidationTargets: []string{"ids"},
		},
		"error-validation-all": {
			perPage:               0,
			opts:                  []backlog.RequestOption{o.WithProjectIDs([]int{0})},
			wantValidationTargets: []string{"perPage", "ids"},
		},

		"error-nil-option": {
			perPage:     10,
			opts:        []backlog.RequestOption{nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed": {
			perPage:     10,
			opts:        []backlog.RequestOption{o.WithSummary("summary")},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-offset": {
			perPage:     10,
			opts:        []backlog.RequestOption{o.WithOffset(5)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-count": {
			perPage:     10,
			opts:        []backlog.RequestOption{o.WithCount(50)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			perPage:     10,
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamKeyword.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			perPage: 10,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertIterError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			perPage:         10,
			doFunc:          mock.IgnoreT(mock.NewInternalServerErrorDoFunc()),
			assertIterError: mock.ErrorAs[*backlog.APIError](),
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
				first := pages("2", fixture.Issue.ListJSON)
				var calls atomic.Int32
				return func(t *testing.T, req *http.Request) (*http.Response, error) {
					if calls.Add(1) == 1 {
						return first(t, req)
					}
					return mock.NewNotFoundResponse(), nil
				}
			}(),
			wantIDs:         []int{1, 2},
			assertIterError: mock.ErrorAs[*backlog.APIError](),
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

			seq, err := c.Issue.All(ctx, tc.perPage, tc.opts...)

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

			var got []*backlog.Issue
			var iterErr error
			for iss, err := range seq {
				if err != nil {
					assert.Nil(t, iss)
					iterErr = err
					break
				}
				got = append(got, iss)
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
			gotIDs := make([]int, len(got))
			for i, iss := range got {
				gotIDs[i] = iss.ID
			}
			if tc.wantIDs == nil {
				tc.wantIDs = []int{}
			}
			assert.Equal(t, tc.wantIDs, gotIDs)
		})
	}
}

func TestIssueService_Count(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Issue.Option

	cases := map[string]struct {
		opts []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  int
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-option": {
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/issues/count", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(`{"count":42}`), nil
			},
			want: 42,
		},
		"success-with-custom-field-filters": {
			opts: []backlog.RequestOption{
				o.WithCustomFieldFilterKeyword(1, "text"),
				o.WithCustomFieldFilterNumberMin(2, -1.5),
				o.WithCustomFieldFilterNumberMax(2, 10),
				o.WithCustomFieldFilterDateSince(3, "2024-05-01"),
				o.WithCustomFieldFilterDateUntil(3, "2024-08-31"),
				o.WithCustomFieldFilterItems(4, []int{101, 202}),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/issues/count", req.URL.Path)
				assert.Equal(t, url.Values{
					"customField_1":     {"text"},
					"customField_2_min": {"-1.5"},
					"customField_2_max": {"10"},
					"customField_3_min": {"2024-05-01"},
					"customField_3_max": {"2024-08-31"},
					"customField_4[]":   {"101", "202"},
				}, req.URL.Query())
				return mock.NewResponse(`{"count":2}`), nil
			},
			want: 2,
		},
		"success-with-options": {
			opts: []backlog.RequestOption{
				o.WithKeyword("bug"),
				o.WithProjectIDs([]int{10, 20}),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/issues/count", req.URL.Path)
				assert.Equal(t, url.Values{
					"keyword":     {"bug"},
					"projectId[]": {"10", "20"},
				}, req.URL.Query())
				return mock.NewResponse(`{"count":2}`), nil
			},
			want: 2,
		},

		"error-validation-opt": {
			opts:                  []backlog.RequestOption{o.WithProjectIDs([]int{0})},
			wantValidationTargets: []string{"ids"},
		},

		"error-nil-option-with-valid-values": {
			opts:        []backlog.RequestOption{o.WithProjectIDs([]int{1}), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			opts:        []backlog.RequestOption{o.WithProjectIDs([]int{0}), nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		// Count Issue does not accept count, offset, sort, order or expand[].
		"error-option-not-allowed-count": {
			opts:        []backlog.RequestOption{o.WithProjectIDs([]int{0}), o.WithCount(0)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-offset": {
			opts:        []backlog.RequestOption{o.WithOffset(10)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-sort": {
			opts:        []backlog.RequestOption{o.WithSort(backlog.IssueSortCreated)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-order": {
			opts:        []backlog.RequestOption{o.WithOrder(backlog.OrderAsc)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-expand": {
			opts:        []backlog.RequestOption{o.WithExpand([]backlog.IssueExpand{backlog.IssueExpandChildIssueSummary})},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-custom-field-sort": {
			opts:        []backlog.RequestOption{o.WithCustomFieldSort(1)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-custom-field-value": {
			opts:        []backlog.RequestOption{o.WithCustomFieldText(1, "a")},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamKeyword.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			doFunc:      mock.IgnoreT(mock.NewInternalServerErrorDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIError](),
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

			got, err := c.Issue.Count(ctx, tc.opts...)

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

func TestIssueService_One(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Issue.Option

	zero := 0.0

	cases := map[string]struct {
		issueIDOrKey string
		opts         []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Issue
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-by-key": {
			issueIDOrKey: "PRJ-1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Issue.SingleJSON), nil
			},
			want: &fixture.Issue.Single,
		},
		"success-by-id": {
			issueIDOrKey: "1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/issues/1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.Issue.SingleJSON), nil
			},
			want: &fixture.Issue.Single,
		},
		"success-with-expand": {
			issueIDOrKey: "PRJ-1",
			opts:         []backlog.RequestOption{o.WithExpand([]backlog.IssueExpand{backlog.IssueExpandChildIssueSummary})},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/issues/PRJ-1", req.URL.Path)
				assert.Equal(t, url.Values{
					"expand[]": {"childIssueSummary"},
				}, req.URL.Query())
				return mock.NewResponse(`{"id": 1, "childIssueSummary": {"total": 2, "closed": 2}}`), nil
			},
			want: &backlog.Issue{
				ID:                1,
				ChildIssueSummary: &backlog.ChildIssueSummary{Total: 2, Closed: 2},
			},
		},
		"success-hours-null": {
			issueIDOrKey: "PRJ-1",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`{"id": 1, "estimatedHours": null, "actualHours": null}`), nil
			},
			want: &backlog.Issue{ID: 1},
		},
		"success-hours-zero": {
			issueIDOrKey: "PRJ-1",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`{"id": 1, "estimatedHours": 0, "actualHours": 0}`), nil
			},
			want: &backlog.Issue{ID: 1, EstimatedHours: &zero, ActualHours: &zero},
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-issueIDOrKey-zero": {
			issueIDOrKey:          "0",
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-opt": {
			issueIDOrKey:          "PRJ-1",
			opts:                  []backlog.RequestOption{o.WithExpand([]backlog.IssueExpand{""})},
			wantValidationTargets: []string{"expands"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			opts:                  []backlog.RequestOption{o.WithExpand([]backlog.IssueExpand{""})},
			wantValidationTargets: []string{"issueIDOrKey", "expands"},
		},

		"error-nil-option-with-valid-values": {
			issueIDOrKey: "PRJ-1",
			opts:         []backlog.RequestOption{nil},
			assertError:  mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			issueIDOrKey: "",
			opts:         []backlog.RequestOption{nil},
			assertError:  mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			issueIDOrKey: "PRJ-1",
			opts:         []backlog.RequestOption{o.WithKeyword("foo")},
			assertError:  mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			issueIDOrKey: "",
			opts:         []backlog.RequestOption{o.WithKeyword("foo")},
			assertError:  mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			issueIDOrKey: "PRJ-1",
			opts:         []backlog.RequestOption{&failingSetOption{key: option.ParamExpand.Value()}},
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
			assertError:  mock.ErrorAs[*backlog.APIError](),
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

			got, err := c.Issue.One(ctx, tc.issueIDOrKey, tc.opts...)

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

func TestIssueService_Create(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Issue.Option

	cases := map[string]struct {
		projectID   int
		summary     string
		issueTypeID int
		priorityID  int
		opts        []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Issue
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-required-only": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPost, req.Method)
				assert.Equal(t, "/api/v2/issues", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"projectId":   {"10"},
					"summary":     {"New issue"},
					"issueTypeId": {"2"},
					"priorityId":  {"3"},
				}, req.PostForm)
				return mock.NewCreatedResponse(fixture.Issue.SingleJSON), nil
			},
			want: &fixture.Issue.Single,
		},
		"success-with-all-options": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			opts: []backlog.RequestOption{
				o.WithDescription("details here"),
				o.WithStartDate("2025-01-01"),
				o.WithDueDate("2025-01-31"),
				o.WithEstimatedHours(1.5),
				o.WithActualHours(2),
				o.WithCategoryIDs([]int{4}),
				o.WithVersionIDs([]int{5}),
				o.WithMilestoneIDs([]int{6}),
				o.WithAssigneeID(5),
				o.WithParentIssueID(7),
				o.WithNotifiedUserIDs([]int{8, 9}),
				o.WithAttachmentIDs([]int{3, 4}),
				o.WithCustomFieldNumber(1, 1.5),
				o.WithCustomFieldText(2, "text"),
				o.WithCustomFieldDate(3, "2025-02-01"),
				o.WithCustomFieldItems(4, []int{101, 202}),
				o.WithCustomFieldOtherValue(4, "other"),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"projectId":                {"10"},
					"summary":                  {"New issue"},
					"issueTypeId":              {"2"},
					"priorityId":               {"3"},
					"description":              {"details here"},
					"startDate":                {"2025-01-01"},
					"dueDate":                  {"2025-01-31"},
					"estimatedHours":           {"1.5"},
					"actualHours":              {"2"},
					"categoryId[]":             {"4"},
					"versionId[]":              {"5"},
					"milestoneId[]":            {"6"},
					"assigneeId":               {"5"},
					"parentIssueId":            {"7"},
					"notifiedUserId[]":         {"8", "9"},
					"attachmentId[]":           {"3", "4"},
					"customField_1":            {"1.5"},
					"customField_2":            {"text"},
					"customField_3":            {"2025-02-01"},
					"customField_4":            {"101", "202"},
					"customField_4_otherValue": {"other"},
				}, req.PostForm)
				return mock.NewCreatedResponse(fixture.Issue.SingleJSON), nil
			},
			want: &fixture.Issue.Single,
		},

		"error-validation-projectID-zero": {
			projectID:             0,
			summary:               "New issue",
			issueTypeID:           2,
			priorityID:            3,
			wantValidationTargets: []string{"projectID"},
		},
		"error-validation-summary-empty": {
			projectID:             10,
			summary:               "",
			issueTypeID:           2,
			priorityID:            3,
			wantValidationTargets: []string{"summary"},
		},
		"error-validation-issueTypeID-zero": {
			projectID:             10,
			summary:               "New issue",
			issueTypeID:           0,
			priorityID:            3,
			wantValidationTargets: []string{"issueTypeID"},
		},
		"error-validation-priorityID-zero": {
			projectID:             10,
			summary:               "New issue",
			issueTypeID:           2,
			priorityID:            0,
			wantValidationTargets: []string{"priorityID"},
		},
		"error-validation-opt": {
			projectID:             10,
			summary:               "New issue",
			issueTypeID:           2,
			priorityID:            3,
			opts:                  []backlog.RequestOption{o.WithAssigneeID(0)},
			wantValidationTargets: []string{"id"},
		},
		"error-validation-all": {
			projectID:             0,
			summary:               "",
			issueTypeID:           0,
			priorityID:            0,
			opts:                  []backlog.RequestOption{o.WithAssigneeID(0)},
			wantValidationTargets: []string{"projectID", "summary", "issueTypeID", "priorityID", "id"},
		},

		"error-nil-option-with-valid-values": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			opts:        []backlog.RequestOption{nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			projectID:   0,
			summary:     "",
			issueTypeID: 0,
			priorityID:  0,
			opts:        []backlog.RequestOption{nil},
			assertError: mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-fixed-arg-summary": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			opts:        []backlog.RequestOption{o.WithSummary("other")},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-fixed-arg-issueTypeId": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			opts:        []backlog.RequestOption{o.WithIssueTypeID(9)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-fixed-arg-priorityId": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			opts:        []backlog.RequestOption{o.WithPriorityID(9)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			opts:        []backlog.RequestOption{o.WithStatusID(1)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-clear": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			opts:        []backlog.RequestOption{o.WithoutAssignee()},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-clear-custom-field": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			opts:        []backlog.RequestOption{o.WithoutCustomField(1)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-custom-field-filter": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			opts:        []backlog.RequestOption{o.WithCustomFieldFilterKeyword(1, "a")},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			projectID:   0,
			summary:     "",
			issueTypeID: 0,
			priorityID:  0,
			opts:        []backlog.RequestOption{o.WithStatusID(1)},
			assertError: mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-set-failed": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			opts:        []backlog.RequestOption{&failingSetOption{key: option.ParamDescription.Value()}},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			doFunc:      mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			assertError: mock.ErrorAs[*backlog.APIError](),
		},
		"error-response-invalid-json": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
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

			got, err := c.Issue.Create(ctx, tc.projectID, tc.summary, tc.issueTypeID, tc.priorityID, tc.opts...)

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

func TestIssueService_Update(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	oc, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	o := oc.Issue.Option

	cases := map[string]struct {
		issueIDOrKey string
		opt          backlog.RequestOption
		opts         []backlog.RequestOption

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Issue
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-by-key": {
			issueIDOrKey: "PRJ-1",
			opt:          o.WithSummary("Updated summary"),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodPatch, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"summary": {"Updated summary"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Issue.SingleJSON), nil
			},
			want: &fixture.Issue.Single,
		},
		"success-by-id": {
			issueIDOrKey: "1",
			opt:          o.WithDescription("updated desc"),
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/issues/1", req.URL.Path)
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"description": {"updated desc"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Issue.SingleJSON), nil
			},
			want: &fixture.Issue.Single,
		},
		"success-with-all-options": {
			issueIDOrKey: "PRJ-1",
			opt:          o.WithSummary("Updated summary"),
			opts: []backlog.RequestOption{
				o.WithDescription("details here"),
				o.WithIssueTypeID(2),
				o.WithCategoryIDs([]int{4}),
				o.WithVersionIDs([]int{5}),
				o.WithMilestoneIDs([]int{6}),
				o.WithStartDate("2025-01-01"),
				o.WithDueDate("2025-01-31"),
				o.WithEstimatedHours(1.5),
				o.WithActualHours(2),
				o.WithAssigneeID(5),
				o.WithParentIssueID(7),
				o.WithPriorityID(3),
				o.WithStatusID(2),
				o.WithResolutionID(1),
				o.WithNotifiedUserIDs([]int{8, 9}),
				o.WithAttachmentIDs([]int{3, 4}),
				o.WithComment("fixed"),
				o.WithCustomFieldNumber(1, -3),
				o.WithCustomFieldText(2, "text"),
				o.WithCustomFieldDate(3, "2025-02-01"),
				o.WithCustomFieldItems(4, []int{101}),
				o.WithCustomFieldOtherValue(4, "other"),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"summary":                  {"Updated summary"},
					"description":              {"details here"},
					"issueTypeId":              {"2"},
					"categoryId[]":             {"4"},
					"versionId[]":              {"5"},
					"milestoneId[]":            {"6"},
					"startDate":                {"2025-01-01"},
					"dueDate":                  {"2025-01-31"},
					"estimatedHours":           {"1.5"},
					"actualHours":              {"2"},
					"assigneeId":               {"5"},
					"parentIssueId":            {"7"},
					"priorityId":               {"3"},
					"statusId":                 {"2"},
					"resolutionId":             {"1"},
					"notifiedUserId[]":         {"8", "9"},
					"attachmentId[]":           {"3", "4"},
					"comment":                  {"fixed"},
					"customField_1":            {"-3"},
					"customField_2":            {"text"},
					"customField_3":            {"2025-02-01"},
					"customField_4":            {"101"},
					"customField_4_otherValue": {"other"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Issue.SingleJSON), nil
			},
			want: &fixture.Issue.Single,
		},
		"success-clear-fields": {
			issueIDOrKey: "PRJ-1",
			opt:          o.WithoutAssignee(),
			opts: []backlog.RequestOption{
				o.WithoutParentIssue(),
				o.WithoutEstimatedHours(),
				o.WithoutActualHours(),
				o.WithoutStartDate(),
				o.WithoutDueDate(),
				o.WithoutCategories(),
				o.WithoutVersions(),
				o.WithoutMilestones(),
				o.WithoutResolution(),
				o.WithoutCustomField(1),
				o.WithoutCustomField(2),
			},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"assigneeId":     {""},
					"parentIssueId":  {""},
					"estimatedHours": {""},
					"actualHours":    {""},
					"startDate":      {""},
					"dueDate":        {""},
					"categoryId[]":   {""},
					"versionId[]":    {""},
					"milestoneId[]":  {""},
					"resolutionId":   {""},
					"customField_1":  {""},
					"customField_2":  {""},
				}, req.PostForm)
				return mock.NewResponse(fixture.Issue.SingleJSON), nil
			},
			want: &fixture.Issue.Single,
		},
		"success-hours-zero": {
			issueIDOrKey: "PRJ-1",
			opt:          o.WithEstimatedHours(0),
			opts:         []backlog.RequestOption{o.WithActualHours(0)},
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				require.NoError(t, req.ParseForm())
				assert.Equal(t, url.Values{
					"estimatedHours": {"0"},
					"actualHours":    {"0"},
				}, req.PostForm)
				return mock.NewResponse(fixture.Issue.SingleJSON), nil
			},
			want: &fixture.Issue.Single,
		},

		"error-validation-opt-no-parameter": {
			issueIDOrKey:          "PRJ-1",
			opt:                   oc.Option.CaptureHeader(&backlog.ResponseHeader{}),
			wantValidationTargets: []string{"opt"},
		},
		"error-validation-opt-no-parameter-empty-slices": {
			issueIDOrKey:          "PRJ-1",
			opt:                   o.WithAttachmentIDs(nil),
			opts:                  []backlog.RequestOption{o.WithNotifiedUserIDs([]int{})},
			wantValidationTargets: []string{"opt"},
		},
		"error-validation-opt-no-parameter-and-issueIDOrKey": {
			issueIDOrKey:          "",
			opt:                   oc.Option.CaptureHeader(&backlog.ResponseHeader{}),
			wantValidationTargets: []string{"issueIDOrKey", "opt"},
		},
		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			opt:                   o.WithSummary("x"),
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-issueIDOrKey-zero": {
			issueIDOrKey:          "0",
			opt:                   o.WithSummary("x"),
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-opt-fixed": {
			issueIDOrKey:          "PRJ-1",
			opt:                   o.WithAssigneeID(0),
			wantValidationTargets: []string{"id"},
		},
		"error-validation-opt-variadic": {
			issueIDOrKey:          "PRJ-1",
			opt:                   o.WithSummary("x"),
			opts:                  []backlog.RequestOption{o.WithStatusID(0)},
			wantValidationTargets: []string{"id"},
		},
		"error-validation-opt-empty-slices": {
			issueIDOrKey: "PRJ-1",
			opt:          o.WithCategoryIDs(nil),
			opts: []backlog.RequestOption{
				o.WithVersionIDs([]int{}),
				o.WithMilestoneIDs(nil),
				o.WithCustomFieldItems(1, nil),
			},
			wantValidationTargets: []string{"ids", "ids", "ids", "itemIDs"},
		},
		"error-validation-opt-clear-custom-field": {
			issueIDOrKey:          "PRJ-1",
			opt:                   o.WithoutCustomField(0),
			wantValidationTargets: []string{"id"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			opt:                   o.WithAssigneeID(0),
			opts:                  []backlog.RequestOption{o.WithStatusID(0)},
			wantValidationTargets: []string{"issueIDOrKey", "id", "id"},
		},

		"error-nil-fixed-option": {
			issueIDOrKey: "PRJ-1",
			opt:          nil,
			assertError:  mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-valid-values": {
			issueIDOrKey: "PRJ-1",
			opt:          o.WithSummary("x"),
			opts:         []backlog.RequestOption{nil},
			assertError:  mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-nil-option-with-invalid-values": {
			issueIDOrKey: "",
			opt:          o.WithSummary(""),
			opts:         []backlog.RequestOption{nil},
			assertError:  mock.ErrorAs[*backlog.InvalidOptionError](),
		},
		"error-option-not-allowed-with-valid-values": {
			issueIDOrKey: "PRJ-1",
			opt:          o.WithKeyword("foo"),
			assertError:  mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-not-allowed-with-invalid-values": {
			issueIDOrKey: "",
			opt:          o.WithKeyword("foo"),
			assertError:  mock.ErrorAs[*backlog.UnsupportedOptionError](),
		},
		"error-option-duplicate-set-and-clear": {
			issueIDOrKey: "PRJ-1",
			opt:          o.WithAssigneeID(5),
			opts:         []backlog.RequestOption{o.WithoutAssignee()},
			assertError: func(t assert.TestingT, err error, _ ...any) bool {
				var target *backlog.DuplicateOptionError
				return assert.ErrorAs(t, err, &target) &&
					assert.EqualError(t, err, "backlog: WithAssigneeID, WithoutAssignee: option is specified more than once")
			},
		},
		"error-option-duplicate-custom-field": {
			issueIDOrKey: "PRJ-1",
			opt:          o.WithCustomFieldText(2, "a"),
			opts:         []backlog.RequestOption{o.WithCustomFieldNumber(2, 1)},
			assertError:  mock.ErrorAs[*backlog.DuplicateOptionError](),
		},
		"error-option-duplicate-clear-and-set-custom-field": {
			issueIDOrKey: "PRJ-1",
			opt:          o.WithoutCustomField(2),
			opts:         []backlog.RequestOption{o.WithCustomFieldText(2, "a")},
			assertError: func(t assert.TestingT, err error, _ ...any) bool {
				var target *backlog.DuplicateOptionError
				return assert.ErrorAs(t, err, &target) &&
					assert.EqualError(t, err, "backlog: WithoutCustomField, WithCustomFieldText: option is specified more than once (customField_2)")
			},
		},
		"error-option-set-failed": {
			issueIDOrKey: "PRJ-1",
			opt:          &failingSetOption{key: option.ParamSummary.Value()},
			assertError:  mock.ErrorIs(mock.ErrSetFailed),
		},

		"error-client-network": {
			issueIDOrKey: "PRJ-1",
			opt:          o.WithSummary("x"),
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-api-error": {
			issueIDOrKey: "PRJ-1",
			opt:          o.WithSummary("x"),
			doFunc:       mock.IgnoreT(mock.NewNotFoundDoFunc()),
			assertError:  mock.ErrorAs[*backlog.APIError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
			opt:          o.WithSummary("x"),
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

			got, err := c.Issue.Update(ctx, tc.issueIDOrKey, tc.opt, tc.opts...)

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

func TestIssueService_Delete(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		issueIDOrKey string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  *backlog.Issue
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-by-key": {
			issueIDOrKey: "PRJ-1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodDelete, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				assert.Empty(t, body)
				return mock.NewResponse(fixture.Issue.SingleJSON), nil
			},
			want: &fixture.Issue.Single,
		},
		"success-by-id": {
			issueIDOrKey: "1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/issues/1", req.URL.Path)
				return mock.NewResponse(fixture.Issue.SingleJSON), nil
			},
			want: &fixture.Issue.Single,
		},
		"success-no-content": {
			issueIDOrKey: "PRJ-1",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewNoContentResponse(), nil
			},
			want: &backlog.Issue{},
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
			assertError:  mock.ErrorAs[*backlog.APIError](),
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

			got, err := c.Issue.Delete(ctx, tc.issueIDOrKey)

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

func TestIssueService_Delete_pathTraversal(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		issueIDOrKey string
	}{
		"parent-directory":  {issueIDOrKey: ".."},
		"current-directory": {issueIDOrKey: "."},
		"traversal":         {issueIDOrKey: "../projects/PRJ"},
		"sub-resource":      {issueIDOrKey: "PRJ-1/comments/1"},
		"backslash":         {issueIDOrKey: `..\projects\PRJ`},
		"control-character": {issueIDOrKey: "PRJ-1\r\n"},
		"encoded-traversal": {issueIDOrKey: "%2e%2e/projects/PRJ"},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// mock.NewUnexpectedDoFunc fails the test if any request is sent.
			c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, mock.NewUnexpectedDoFunc(t))))
			require.NoError(t, err)

			got, err := c.Issue.Delete(t.Context(), tc.issueIDOrKey)

			assert.Nil(t, got)
			var target *backlog.ValidationError
			if assert.ErrorAs(t, err, &target) {
				assert.Equal(t, []string{"issueIDOrKey"}, mock.JoinedValidationTargets(err))
				assert.Contains(t, target.Message(), "invalid issueIDOrKey")
			}
		})
	}
}

func TestIssueService_Participants(t *testing.T) {
	t.Parallel()

	type ctxKey struct{}

	cases := map[string]struct {
		issueIDOrKey string

		doFunc func(*testing.T, *http.Request) (*http.Response, error)

		want                  []*backlog.User
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-by-key": {
			issueIDOrKey: "PRJ-1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, http.MethodGet, req.Method)
				assert.Equal(t, "/api/v2/issues/PRJ-1/participants", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.User.ListJSON), nil
			},
			want: fixture.User.List,
		},
		"success-by-id": {
			issueIDOrKey: "1",
			doFunc: func(t *testing.T, req *http.Request) (*http.Response, error) {
				assert.Equal(t, "/api/v2/issues/1/participants", req.URL.Path)
				assert.Empty(t, req.URL.RawQuery)
				return mock.NewResponse(fixture.User.ListJSON), nil
			},
			want: fixture.User.List,
		},
		"success-empty": {
			issueIDOrKey: "PRJ-1",
			doFunc: func(*testing.T, *http.Request) (*http.Response, error) {
				return mock.NewResponse(`[]`), nil
			},
			want: []*backlog.User{},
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
			assertError:  mock.ErrorAs[*backlog.APIError](),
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

			got, err := c.Issue.Participants(ctx, tc.issueIDOrKey)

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

func TestIssueStarService(t *testing.T) {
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
				assert.Equal(t, "1", req.FormValue("issueId"))
				return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody}, nil
			},
			call: func(t *testing.T, c *backlog.Client) {
				err := c.Issue.Star.Add(ctx, 1)
				require.NoError(t, err)
			},
		},
		"Add/error": {
			doFunc: mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				err := c.Issue.Star.Add(ctx, 1)
				var target *backlog.APIError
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
				err := c.Issue.Star.Remove(ctx, 42)
				require.NoError(t, err)
			},
		},
		"Remove/error": {
			doFunc: mock.IgnoreT(mock.NewUnauthorizedDoFunc()),
			call: func(t *testing.T, c *backlog.Client) {
				err := c.Issue.Star.Remove(ctx, 42)
				var target *backlog.APIError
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

func TestIssueOptionService(t *testing.T) {
	t.Parallel()

	c, err := backlog.NewClient("https://example.backlog.com", "apiKey")
	require.NoError(t, err)
	s := c.Issue.Option

	date := "2024-01-01"

	cases := map[string]struct {
		option   backlog.RequestOption
		wantType string
		wantKey  string // the request key; empty means the same as wantType
	}{
		"WithActualHours":                {option: s.WithActualHours(1.0), wantType: option.ParamActualHours.Value()},
		"WithAssigneeID":                 {option: s.WithAssigneeID(1), wantType: option.ParamAssigneeID.Value()},
		"WithAssigneeIDs":                {option: s.WithAssigneeIDs([]int{1}), wantType: option.ParamAssigneeIDs.Value()},
		"WithAttachmentIDs":              {option: s.WithAttachmentIDs([]int{1}), wantType: option.ParamAttachmentIDs.Value()},
		"WithCategoryIDs":                {option: s.WithCategoryIDs([]int{1}), wantType: option.ParamCategoryIDs.Value()},
		"WithComment":                    {option: s.WithComment("comment"), wantType: option.ParamComment.Value()},
		"WithCount":                      {option: s.WithCount(20), wantType: option.ParamCount.Value()},
		"WithCreatedSince":               {option: s.WithCreatedSince(date), wantType: option.ParamCreatedSince.Value()},
		"WithCreatedUntil":               {option: s.WithCreatedUntil(date), wantType: option.ParamCreatedUntil.Value()},
		"WithCreatedUserIDs":             {option: s.WithCreatedUserIDs([]int{1}), wantType: option.ParamCreatedUserIDs.Value()},
		"WithCustomFieldDate":            {option: s.WithCustomFieldDate(1, date), wantType: "customField", wantKey: "customField_1"},
		"WithCustomFieldFilterDateSince": {option: s.WithCustomFieldFilterDateSince(1, date), wantType: option.FilterCustomField.Value(), wantKey: "customField_1_min"},
		"WithCustomFieldFilterDateUntil": {option: s.WithCustomFieldFilterDateUntil(1, date), wantType: option.FilterCustomField.Value(), wantKey: "customField_1_max"},
		"WithCustomFieldFilterItems":     {option: s.WithCustomFieldFilterItems(1, []int{10}), wantType: option.FilterCustomField.Value(), wantKey: "customField_1[]"},
		"WithCustomFieldFilterKeyword":   {option: s.WithCustomFieldFilterKeyword(1, "bug"), wantType: option.FilterCustomField.Value(), wantKey: "customField_1"},
		"WithCustomFieldFilterNumberMax": {option: s.WithCustomFieldFilterNumberMax(1, 3.0), wantType: option.FilterCustomField.Value(), wantKey: "customField_1_max"},
		"WithCustomFieldFilterNumberMin": {option: s.WithCustomFieldFilterNumberMin(1, 3.0), wantType: option.FilterCustomField.Value(), wantKey: "customField_1_min"},
		"WithCustomFieldItems":           {option: s.WithCustomFieldItems(1, []int{10}), wantType: "customField", wantKey: "customField_1"},
		"WithCustomFieldNumber":          {option: s.WithCustomFieldNumber(1, 3.0), wantType: "customField", wantKey: "customField_1"},
		"WithCustomFieldOtherValue":      {option: s.WithCustomFieldOtherValue(1, "other"), wantType: "customField", wantKey: "customField_1_otherValue"},
		"WithCustomFieldSort":            {option: s.WithCustomFieldSort(1), wantType: option.ParamSort.Value()},
		"WithCustomFieldText":            {option: s.WithCustomFieldText(1, "string"), wantType: "customField", wantKey: "customField_1"},
		"WithDescription":                {option: s.WithDescription("desc"), wantType: option.ParamDescription.Value()},
		"WithDueDate":                    {option: s.WithDueDate(date), wantType: option.ParamDueDate.Value()},
		"WithDueDateSince":               {option: s.WithDueDateSince(date), wantType: option.ParamDueDateSince.Value()},
		"WithDueDateUntil":               {option: s.WithDueDateUntil(date), wantType: option.ParamDueDateUntil.Value()},
		"WithEstimatedHours":             {option: s.WithEstimatedHours(1.0), wantType: option.ParamEstimatedHours.Value()},
		"WithExpand":                     {option: s.WithExpand([]backlog.IssueExpand{backlog.IssueExpandChildIssueSummary}), wantType: option.ParamExpand.Value()},
		"WithHasAttachment":              {option: s.WithHasAttachment(true), wantType: option.ParamAttachment.Value()},
		"WithHasNoDueDate":               {option: s.WithHasNoDueDate(), wantType: option.ParamHasDueDate.Value()},
		"WithHasSharedFile":              {option: s.WithHasSharedFile(true), wantType: option.ParamSharedFile.Value()},
		"WithIDs":                        {option: s.WithIDs([]int{1}), wantType: option.ParamIDs.Value()},
		"WithIssueTypeID":                {option: s.WithIssueTypeID(1), wantType: option.ParamIssueTypeID.Value()},
		"WithIssueTypeIDs":               {option: s.WithIssueTypeIDs([]int{1}), wantType: option.ParamIssueTypeIDs.Value()},
		"WithKeyword":                    {option: s.WithKeyword("bug"), wantType: option.ParamKeyword.Value()},
		"WithMilestoneIDs":               {option: s.WithMilestoneIDs([]int{1}), wantType: option.ParamMilestoneIDs.Value()},
		"WithNotifiedUserIDs":            {option: s.WithNotifiedUserIDs([]int{1}), wantType: option.ParamNotifiedUserIDs.Value()},
		"WithOffset":                     {option: s.WithOffset(0), wantType: option.ParamOffset.Value()},
		"WithOrder":                      {option: s.WithOrder(backlog.OrderAsc), wantType: option.ParamOrder.Value()},
		"WithParentChild":                {option: s.WithParentChild(backlog.IssueParentChildAll), wantType: option.ParamParentChild.Value()},
		"WithParentIssueID":              {option: s.WithParentIssueID(1), wantType: option.ParamParentIssueID.Value()},
		"WithParentIssueIDs":             {option: s.WithParentIssueIDs([]int{1}), wantType: option.ParamParentIssueIDs.Value()},
		"WithPriorityID":                 {option: s.WithPriorityID(1), wantType: option.ParamPriorityID.Value()},
		"WithPriorityIDs":                {option: s.WithPriorityIDs([]int{1}), wantType: option.ParamPriorityIDs.Value()},
		"WithProjectIDs":                 {option: s.WithProjectIDs([]int{1}), wantType: option.ParamProjectIDs.Value()},
		"WithResolutionID":               {option: s.WithResolutionID(1), wantType: option.ParamResolutionID.Value()},
		"WithResolutionIDs":              {option: s.WithResolutionIDs([]int{1}), wantType: option.ParamResolutionIDs.Value()},
		"WithSort":                       {option: s.WithSort(backlog.IssueSortCreated), wantType: option.ParamSort.Value()},
		"WithStartDate":                  {option: s.WithStartDate(date), wantType: option.ParamStartDate.Value()},
		"WithStartDateSince":             {option: s.WithStartDateSince(date), wantType: option.ParamStartDateSince.Value()},
		"WithStartDateUntil":             {option: s.WithStartDateUntil(date), wantType: option.ParamStartDateUntil.Value()},
		"WithStatusID":                   {option: s.WithStatusID(1), wantType: option.ParamStatusID.Value()},
		"WithStatusIDs":                  {option: s.WithStatusIDs([]int{backlog.IssueStatusOpen}), wantType: option.ParamStatusIDs.Value()},
		"WithSummary":                    {option: s.WithSummary("summary"), wantType: option.ParamSummary.Value()},
		"WithUpdatedSince":               {option: s.WithUpdatedSince(date), wantType: option.ParamUpdatedSince.Value()},
		"WithUpdatedUntil":               {option: s.WithUpdatedUntil(date), wantType: option.ParamUpdatedUntil.Value()},
		"WithVersionIDs":                 {option: s.WithVersionIDs([]int{1}), wantType: option.ParamVersionIDs.Value()},
		"WithoutActualHours":             {option: s.WithoutActualHours(), wantType: option.ClearActualHours.Value(), wantKey: "actualHours"},
		"WithoutAssignee":                {option: s.WithoutAssignee(), wantType: option.ClearAssigneeID.Value(), wantKey: "assigneeId"},
		"WithoutCategories":              {option: s.WithoutCategories(), wantType: option.ClearCategoryIDs.Value(), wantKey: "categoryId[]"},
		"WithoutCustomField":             {option: s.WithoutCustomField(1), wantType: option.ClearCustomField.Value(), wantKey: "customField_1"},
		"WithoutDueDate":                 {option: s.WithoutDueDate(), wantType: option.ClearDueDate.Value(), wantKey: "dueDate"},
		"WithoutEstimatedHours":          {option: s.WithoutEstimatedHours(), wantType: option.ClearEstimatedHours.Value(), wantKey: "estimatedHours"},
		"WithoutMilestones":              {option: s.WithoutMilestones(), wantType: option.ClearMilestoneIDs.Value(), wantKey: "milestoneId[]"},
		"WithoutParentIssue":             {option: s.WithoutParentIssue(), wantType: option.ClearParentIssueID.Value(), wantKey: "parentIssueId"},
		"WithoutResolution":              {option: s.WithoutResolution(), wantType: option.ClearResolutionID.Value(), wantKey: "resolutionId"},
		"WithoutStartDate":               {option: s.WithoutStartDate(), wantType: option.ClearStartDate.Value(), wantKey: "startDate"},
		"WithoutVersions":                {option: s.WithoutVersions(), wantType: option.ClearVersionIDs.Value(), wantKey: "versionId[]"},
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

func TestIssue_MarshalJSON(t *testing.T) {
	t.Parallel()

	t.Run("response", func(t *testing.T) {
		t.Parallel()

		c, err := backlog.NewClient("https://example.backlog.com", "apiKey", backlog.WithDoer(mock.NewDoer(t, func(*http.Request) (*http.Response, error) {
			return mock.NewResponse(fixture.Issue.SingleJSON), nil
		})))
		require.NoError(t, err)
		issue, err := c.Issue.One(context.Background(), "PRJ-1")
		require.NoError(t, err)

		got, err := json.Marshal(issue)
		require.NoError(t, err)
		assertAPIFormat(t, fixture.Issue.SingleJSON, string(got))
	})

	t.Run("error-time-out-of-range", func(t *testing.T) {
		t.Parallel()

		_, err := json.Marshal(backlog.Issue{Created: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)})
		assert.ErrorContains(t, err, "year outside of range [0,9999]")
	})

	t.Run("escape-html", func(t *testing.T) {
		t.Parallel()

		issue := backlog.Issue{Summary: "a < b"}
		escaped, err := json.Marshal(issue)
		require.NoError(t, err)
		assert.Contains(t, string(escaped), `"summary":"a \u003c b"`)

		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		require.NoError(t, enc.Encode(issue))
		assert.Contains(t, buf.String(), `"summary":"a < b"`)
	})
}

// TestIssue_MarshalJSON_zeroValue checks the keys of the issue and the models
// that it contains, their order, and how a field without a value is written.
func TestIssue_MarshalJSON_zeroValue(t *testing.T) {
	t.Parallel()

	const issueKeys = `"id":0,"projectId":0,"issueKey":"","keyId":0,"issueType":null,"summary":"","description":"",` +
		`"resolution":null,"priority":null,"status":null,"assignee":null,"category":null,"versions":null,"milestone":null,` +
		`"startDate":null,"dueDate":null,"estimatedHours":null,"actualHours":null,"parentIssueId":null,` +
		`"createdUser":null,"created":null,"updatedUser":null,"updated":null,"customFields":null,"attachments":null,` +
		`"sharedFiles":null,"externalFileLinks":null,"stars":null,"childIssueSummary":null`

	cases := map[string]struct {
		model any
		want  string
		// untagged is the fields that MarshalJSON writes under another key.
		untagged []string
	}{
		"Issue":        {model: backlog.Issue{}, want: `{` + issueKeys + `}`},
		"RelatedIssue": {model: backlog.RelatedIssue{}, want: `{` + issueKeys + `,"type":""}`, untagged: []string{"Issue"}},
		"IssueCustomField": {
			model:    backlog.IssueCustomField{},
			want:     `{"id":0,"fieldTypeId":0,"name":"","value":null,"otherValue":null}`,
			untagged: []string{"Text", "Number", "Date", "Items"},
		},
		"CustomFieldItem":   {model: backlog.CustomFieldItem{}, want: `{"id":0,"name":"","displayOrder":0}`},
		"ExternalFileLink":  {model: backlog.ExternalFileLink{}, want: `{"id":0,"serviceType":"","name":"","url":"","createdUser":null,"created":null,"updatedUser":null,"updated":null}`},
		"ChildIssueSummary": {model: backlog.ChildIssueSummary{}, want: `{"total":0,"closed":0}`},
		"IssueType":         {model: backlog.IssueType{}, want: `{"id":0,"projectId":0,"name":"","color":"","displayOrder":0,"templateSummary":"","templateDescription":""}`},
		"Priority":          {model: backlog.Priority{}, want: `{"id":0,"name":""}`},
		"Resolution":        {model: backlog.Resolution{}, want: `{"id":0,"name":""}`},
		"Status":            {model: backlog.Status{}, want: `{"id":0,"projectId":0,"name":"","color":"","displayOrder":0}`},
		"Category":          {model: backlog.Category{}, want: `{"id":0,"name":"","displayOrder":0,"projectId":0}`},
		"Version":           {model: backlog.Version{}, want: `{"id":0,"projectId":0,"name":"","description":"","startDate":null,"releaseDueDate":null,"archived":false,"displayOrder":0}`},
		"User":              {model: backlog.User{}, want: `{"id":0,"userId":"","name":"","roleType":0,"lang":"","mailAddress":"","nulabAccount":null,"keyword":"","icon":"","lastLoginTime":null}`},
		"NulabAccount":      {model: backlog.NulabAccount{}, want: `{"nulabId":"","name":"","uniqueId":"","iconUrl":""}`},
		"Attachment":        {model: backlog.Attachment{}, want: `{"id":0,"name":"","size":0,"createdUser":null,"created":null}`},
		"SharedFile":        {model: backlog.SharedFile{}, want: `{"id":0,"type":"","dir":"","name":"","size":0,"createdUser":null,"created":null,"updatedUser":null,"updated":null,"projectId":0}`},
		"Star":              {model: backlog.Star{}, want: `{"id":0,"comment":"","url":"","title":"","presenter":null,"created":null}`},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := json.Marshal(tc.model)
			require.NoError(t, err)
			assert.Equal(t, tc.want, string(got))

			// A field without a tag is not written, so a new one must not miss it.
			var untagged []string
			for f := range reflect.TypeOf(tc.model).Fields() {
				if f.Tag.Get("json") == "" {
					untagged = append(untagged, f.Name)
				}
			}
			assert.Equal(t, tc.untagged, untagged)
		})
	}
}

func TestIssueCustomField_MarshalJSON(t *testing.T) {
	t.Parallel()

	zero := 0.0
	itemA := &backlog.CustomFieldItem{ID: 1, Name: "A"}
	itemB := &backlog.CustomFieldItem{ID: 2, Name: "B", DisplayOrder: 1}
	const (
		jsonA = `{"id":1,"name":"A","displayOrder":0}`
		jsonB = `{"id":2,"name":"B","displayOrder":1}`
	)

	cases := map[string]struct {
		field     backlog.IssueCustomField
		wantValue string
		wantOther string
	}{
		"text":                {field: backlog.IssueCustomField{Type: backlog.CustomFieldTypeText, Text: "a"}, wantValue: `"a"`},
		"text-empty":          {field: backlog.IssueCustomField{Type: backlog.CustomFieldTypeText}, wantValue: `""`},
		"sentence":            {field: backlog.IssueCustomField{Type: backlog.CustomFieldTypeSentence, Text: "a\nb"}, wantValue: `"a\nb"`},
		"number-zero":         {field: backlog.IssueCustomField{Type: backlog.CustomFieldTypeNumber, Number: &zero}, wantValue: `0`},
		"number-empty":        {field: backlog.IssueCustomField{Type: backlog.CustomFieldTypeNumber}, wantValue: `null`},
		"date":                {field: backlog.IssueCustomField{Type: backlog.CustomFieldTypeDate, Date: time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)}, wantValue: `"2024-02-01T00:00:00Z"`},
		"date-empty":          {field: backlog.IssueCustomField{Type: backlog.CustomFieldTypeDate}, wantValue: `null`},
		"single-list":         {field: backlog.IssueCustomField{Type: backlog.CustomFieldTypeSingleList, Items: []*backlog.CustomFieldItem{itemA}}, wantValue: jsonA},
		"single-list-empty":   {field: backlog.IssueCustomField{Type: backlog.CustomFieldTypeSingleList}, wantValue: `null`},
		"multiple-list":       {field: backlog.IssueCustomField{Type: backlog.CustomFieldTypeMultipleList, Items: []*backlog.CustomFieldItem{itemA, itemB}}, wantValue: `[` + jsonA + `,` + jsonB + `]`},
		"multiple-list-empty": {field: backlog.IssueCustomField{Type: backlog.CustomFieldTypeMultipleList}, wantValue: `[]`},
		"checkbox":            {field: backlog.IssueCustomField{Type: backlog.CustomFieldTypeCheckbox, Items: []*backlog.CustomFieldItem{itemA}, OtherValue: "other"}, wantValue: `[` + jsonA + `]`, wantOther: `"other"`},
		"radio":               {field: backlog.IssueCustomField{Type: backlog.CustomFieldTypeRadio, Items: []*backlog.CustomFieldItem{itemB}}, wantValue: jsonB},
		"radio-other":         {field: backlog.IssueCustomField{Type: backlog.CustomFieldTypeRadio, OtherValue: "other"}, wantValue: `null`, wantOther: `"other"`},
		"unknown-type":        {field: backlog.IssueCustomField{Type: 99, Text: "a"}, wantValue: `null`},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := json.Marshal(tc.field)
			require.NoError(t, err)

			var fields map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(got, &fields))
			assert.Equal(t, tc.wantValue, string(fields["value"]))
			assert.Equal(t, cmp.Or(tc.wantOther, "null"), string(fields["otherValue"]))
		})
	}
}

// assertAPIFormat checks that got, which is the JSON of a public model, has the
// keys and values of response, which is the JSON that the model was decoded
// from. The model does not keep these differences, so they are allowed:
//   - a string that is null in the response is empty
//   - a key that is not in the response is null or an empty string
func assertAPIFormat(t *testing.T, response, got string) {
	t.Helper()

	var want, have any
	require.NoError(t, json.Unmarshal([]byte(response), &want))
	require.NoError(t, json.Unmarshal([]byte(got), &have))
	assert.Equal(t, want, alignToResponse(want, have))
}

// alignToResponse returns have without the differences from want that
// assertAPIFormat allows.
func alignToResponse(want, have any) any {
	switch have := have.(type) {
	case map[string]any:
		object, _ := want.(map[string]any)
		out := map[string]any{}
		for key, value := range have {
			wantValue, ok := object[key]
			if !ok && (value == nil || value == "") {
				continue
			}
			out[key] = alignToResponse(wantValue, value)
		}
		return out
	case []any:
		array, _ := want.([]any)
		out := make([]any, len(have))
		for i, value := range have {
			var wantValue any
			if i < len(array) {
				wantValue = array[i]
			}
			out[i] = alignToResponse(wantValue, value)
		}
		return out
	case string:
		if have == "" && want == nil {
			return nil
		}
	}
	return have
}
