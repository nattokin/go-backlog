package issue_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/domain/issue"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestService_List(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}

	cases := map[string]struct {
		opts []*option.APIParamOption

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
		wantIDs                []int
	}{
		"success-no-options": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			wantIDs: []int{1, 2},
		},
		"success-with-all-options": {
			opts: []*option.APIParamOption{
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
				o.WithParentChild(0),
				o.WithAttachment(true),
				o.WithSharedFile(true),
				o.WithCreatedSince("2024-01-01"),
				o.WithCreatedUntil("2024-12-31"),
				o.WithUpdatedSince("2024-02-01"),
				o.WithUpdatedUntil("2024-11-30"),
				o.WithStartDateSince("2024-03-01"),
				o.WithStartDateUntil("2024-10-31"),
				o.WithDueDateSince("2024-04-01"),
				o.WithDueDateUntil("2024-09-30"),
				o.WithHasDueDate(false),
				o.WithIDs([]int{100}),
				o.WithParentIssueIDs([]int{200}),
				o.WithKeyword("test"),
				o.WithIssueSort("created"),
				o.WithOrder("asc"),
				o.WithIssueExpand([]string{"childIssueSummary"}),
				o.WithOffset(10),
				o.WithCount(50),
			},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues", spath)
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
				}, query)
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			wantIDs: []int{1, 2},
		},
		"success-with-projectIDs": {
			opts: []*option.APIParamOption{o.WithProjectIDs([]int{10, 20})},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues", spath)
				assert.Equal(t, url.Values{
					"projectId[]": {"10", "20"},
				}, query)
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			wantIDs: []int{1, 2},
		},
		"success-with-keyword": {
			opts: []*option.APIParamOption{o.WithKeyword("bug")},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues", spath)
				assert.Equal(t, url.Values{
					"keyword": {"bug"},
				}, query)
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			wantIDs: []int{1, 2},
		},
		"success-with-sort-and-order": {
			opts: []*option.APIParamOption{
				o.WithIssueSort("created"),
				o.WithOrder("asc"),
			},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues", spath)
				assert.Equal(t, url.Values{
					"sort":  {"created"},
					"order": {"asc"},
				}, query)
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			wantIDs: []int{1, 2},
		},
		"success-with-count-and-offset": {
			opts: []*option.APIParamOption{
				o.WithCount(50),
				o.WithOffset(100),
			},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues", spath)
				assert.Equal(t, url.Values{
					"count":  {"50"},
					"offset": {"100"},
				}, query)
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			wantIDs: []int{1, 2},
		},
		"success-with-date-filters": {
			opts: []*option.APIParamOption{
				o.WithCreatedSince("2024-01-01"),
				o.WithCreatedUntil("2024-12-31"),
			},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues", spath)
				assert.Equal(t, url.Values{
					"createdSince": {"2024-01-01"},
					"createdUntil": {"2024-12-31"},
				}, query)
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			wantIDs: []int{1, 2},
		},
		"success-with-parentChild": {
			opts: []*option.APIParamOption{o.WithParentChild(1)},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues", spath)
				assert.Equal(t, url.Values{
					"parentChild": {"1"},
				}, query)
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			wantIDs: []int{1, 2},
		},

		"error-validation-opt-invalid-projectID": {
			opts:                  []*option.APIParamOption{o.WithProjectIDs([]int{0})},
			wantValidationTargets: []string{"projectId"},
		},
		"error-validation-opt-invalid-sort": {
			opts:                  []*option.APIParamOption{o.WithIssueSort("")},
			wantValidationTargets: []string{"sort"},
		},
		"error-validation-opt-invalid-parentChild": {
			opts:                  []*option.APIParamOption{o.WithParentChild(-1)},
			wantValidationTargets: []string{"parentChild"},
		},
		"error-validation-opt-invalid-count": {
			opts:                  []*option.APIParamOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-opt-invalid-offset": {
			opts:                  []*option.APIParamOption{o.WithOffset(-1)},
			wantValidationTargets: []string{"offset"},
		},
		"error-validation-opt-multiple": {
			opts:                  []*option.APIParamOption{o.WithProjectIDs([]int{0}), o.WithCount(0)},
			wantValidationTargets: []string{"projectId", "count"},
		},

		"error-nil-option-with-valid-values": {
			opts:                   []*option.APIParamOption{o.WithProjectIDs([]int{1}), nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			opts:                   []*option.APIParamOption{o.WithProjectIDs([]int{0}), nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type": {
			opts:        []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-option-set-failed": {
			opts:        []*option.APIParamOption{mock.NewFailingSetOption(option.ParamKeyword)},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},
		"error-client-network": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockGetFn != nil {
				method.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
					return tc.mockGetFn(t, ctx, spath, query)
				}
			}
			s := issue.NewService(method)
			issues, err := s.List(context.Background(), tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Nil(t, issues)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, issues)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				assert.Nil(t, issues)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, issues)
			assert.Len(t, issues, len(tc.wantIDs))
			for i := range issues {
				assert.Equal(t, tc.wantIDs[i], issues[i].ID)
			}
		})
	}
}

func TestService_All(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("multi-page", func(t *testing.T) {
		t.Parallel()

		var callCount atomic.Int32
		method := mock.NewMethod(t)
		method.Get = func(_ context.Context, _ string, query url.Values) (*http.Response, error) {
			n := callCount.Add(1)
			switch n {
			case 1:
				assert.Equal(t, url.Values{
					"offset": {"0"},
					"count":  {"2"},
				}, query)
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewBufferString(fixture.Issue.ListJSON)),
				}, nil
			case 2:
				assert.Equal(t, url.Values{
					"offset": {"2"},
					"count":  {"2"},
				}, query)
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewBufferString(fixture.Issue.LastPageJSON)),
				}, nil
			default:
				t.Errorf("unexpected request #%d", n)
				return nil, nil
			}
		}

		s := issue.NewService(method)
		seq, err := s.All(ctx, 2)
		require.NoError(t, err)
		var got []int
		for iss, err := range seq {
			require.NoError(t, err)
			got = append(got, iss.ID)
		}

		assert.Equal(t, int32(2), callCount.Load())
		assert.Equal(t, []int{1, 2, 3}, got)
	})

	t.Run("exact-multiple-of-perPage", func(t *testing.T) {
		t.Parallel()

		var callCount atomic.Int32
		method := mock.NewMethod(t)
		method.Get = func(_ context.Context, _ string, query url.Values) (*http.Response, error) {
			n := callCount.Add(1)
			switch n {
			case 1:
				assert.Equal(t, url.Values{
					"offset": {"0"},
					"count":  {"2"},
				}, query)
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewBufferString(fixture.Issue.ListJSON)),
				}, nil
			case 2:
				assert.Equal(t, url.Values{
					"offset": {"2"},
					"count":  {"2"},
				}, query)
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewBufferString(`[]`)),
				}, nil
			default:
				t.Errorf("unexpected request #%d", n)
				return nil, nil
			}
		}

		s := issue.NewService(method)
		seq, err := s.All(ctx, 2)
		require.NoError(t, err)
		var got []int
		for iss, err := range seq {
			require.NoError(t, err)
			got = append(got, iss.ID)
		}

		assert.Equal(t, int32(2), callCount.Load())
		assert.Equal(t, []int{1, 2}, got)
	})

	t.Run("success-with-all-options", func(t *testing.T) {
		t.Parallel()

		o := &option.OptionService{}
		method := mock.NewMethod(t)
		method.Get = func(_ context.Context, _ string, query url.Values) (*http.Response, error) {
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
			}, query)
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(fixture.Issue.LastPageJSON)),
			}, nil
		}

		s := issue.NewService(method)
		seq, err := s.All(ctx, 10,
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
			o.WithParentChild(0),
			o.WithAttachment(true),
			o.WithSharedFile(true),
			o.WithCreatedSince("2024-01-01"),
			o.WithCreatedUntil("2024-12-31"),
			o.WithUpdatedSince("2024-02-01"),
			o.WithUpdatedUntil("2024-11-30"),
			o.WithStartDateSince("2024-03-01"),
			o.WithStartDateUntil("2024-10-31"),
			o.WithDueDateSince("2024-04-01"),
			o.WithDueDateUntil("2024-09-30"),
			o.WithHasDueDate(false),
			o.WithIDs([]int{100}),
			o.WithParentIssueIDs([]int{200}),
			o.WithKeyword("test"),
			o.WithIssueSort("created"),
			o.WithOrder("asc"),
		)
		require.NoError(t, err)
		for iss, err := range seq {
			require.NoError(t, err)
			assert.NotNil(t, iss)
			break
		}
	})

	t.Run("break", func(t *testing.T) {
		t.Parallel()

		var callCount atomic.Int32
		method := mock.NewMethod(t)
		method.Get = func(_ context.Context, _ string, _ url.Values) (*http.Response, error) {
			n := callCount.Add(1)
			if n > 1 {
				t.Errorf("unexpected request #%d after break", n)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(fixture.Issue.ListJSON)),
			}, nil
		}

		s := issue.NewService(method)
		seq, err := s.All(ctx, 2)
		require.NoError(t, err)
		var got []int
		for iss, err := range seq {
			require.NoError(t, err)
			got = append(got, iss.ID)
			break
		}

		assert.Equal(t, int32(1), callCount.Load())
		assert.Len(t, got, 1)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()

		method := mock.NewMethod(t)
		method.Get = func(_ context.Context, _ string, _ url.Values) (*http.Response, error) {
			return nil, mock.ErrNetwork
		}

		s := issue.NewService(method)
		seq, err := s.All(ctx, 10)
		require.NoError(t, err)
		for iss, err := range seq {
			assert.Nil(t, iss)
			require.Error(t, err)
			break
		}
	})

	t.Run("error-api-error", func(t *testing.T) {
		t.Parallel()

		method := mock.NewMethod(t)
		method.Get = func(_ context.Context, _ string, _ url.Values) (*http.Response, error) {
			return nil, &client.APIResponseError{}
		}

		s := issue.NewService(method)
		seq, err := s.All(ctx, 10)
		require.NoError(t, err)
		for iss, err := range seq {
			assert.Nil(t, iss)
			var target *client.APIResponseError
			assert.ErrorAs(t, err, &target)
			break
		}
	})

	t.Run("error-invalid-count", func(t *testing.T) {
		t.Parallel()

		s := issue.NewService(mock.NewMethod(t))
		_, err := s.All(ctx, 0)
		var ves validation.Errors
		if assert.ErrorAs(t, err, &ves) {
			assert.Equal(t, []string{"count"}, mock.ValidationTargets(ves))
		}
	})

	t.Run("error-validation-all", func(t *testing.T) {
		t.Parallel()

		o := &option.OptionService{}
		s := issue.NewService(mock.NewMethod(t))
		_, err := s.All(ctx, 0, o.WithProjectIDs([]int{0}))
		var ves validation.Errors
		require.ErrorAs(t, err, &ves)
		assert.Equal(t, []string{"count", "projectId"}, mock.ValidationTargets(ves))
	})

	t.Run("error-invalid-option", func(t *testing.T) {
		t.Parallel()

		s := issue.NewService(mock.NewMethod(t))
		_, err := s.All(ctx, 10, mock.NewInvalidTypeOption())
		var target *option.InvalidOptionKeyError
		assert.ErrorAs(t, err, &target)
	})

	t.Run("error-offset-passed-to-all", func(t *testing.T) {
		t.Parallel()

		o := &option.OptionService{}
		s := issue.NewService(mock.NewMethod(t))
		_, err := s.All(ctx, 10, o.WithOffset(5))
		var target *option.InvalidOptionKeyError
		assert.ErrorAs(t, err, &target)
	})

	t.Run("error-count-passed-to-all", func(t *testing.T) {
		t.Parallel()

		o := &option.OptionService{}
		s := issue.NewService(mock.NewMethod(t))
		_, err := s.All(ctx, 10, o.WithCount(50))
		var target *option.InvalidOptionKeyError
		assert.ErrorAs(t, err, &target)
	})
}

func TestService_Count(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}

	cases := map[string]struct {
		opts []*option.APIParamOption

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
		wantCount              int
	}{
		"success-no-options": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/count", spath)
				assert.Empty(t, query)
				return mock.NewResponse(`{"count":42}`), nil
			},
			wantCount: 42,
		},
		"success-with-projectIDs": {
			opts: []*option.APIParamOption{o.WithProjectIDs([]int{10, 20})},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"projectId[]": {"10", "20"},
				}, query)
				return mock.NewResponse(`{"count":5}`), nil
			},
			wantCount: 5,
		},
		"success-with-keyword": {
			opts: []*option.APIParamOption{o.WithKeyword("bug")},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"keyword": {"bug"},
				}, query)
				return mock.NewResponse(`{"count":3}`), nil
			},
			wantCount: 3,
		},

		"error-validation-opt-single": {
			opts:                  []*option.APIParamOption{o.WithProjectIDs([]int{0})},
			wantValidationTargets: []string{"projectId"},
		},
		// WithCount is not in the valid types for Count — results in InvalidOptionKeyError
		"error-validation-opt-multiple": {
			opts:        []*option.APIParamOption{o.WithProjectIDs([]int{0}), o.WithCount(0)},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-nil-option-with-valid-values": {
			opts:                   []*option.APIParamOption{o.WithProjectIDs([]int{1}), nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			opts:                   []*option.APIParamOption{o.WithProjectIDs([]int{0}), nil},
			wantInvalidOptionError: true,
		},

		// Count Issue does not document expand[], so it is not in the valid types for Count
		"error-option-expand": {
			opts:        []*option.APIParamOption{o.WithIssueExpand([]string{"childIssueSummary"})},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-invalid-type": {
			opts:        []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockGetFn != nil {
				method.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
					return tc.mockGetFn(t, ctx, spath, query)
				}
			}
			s := issue.NewService(method)
			count, err := s.Count(context.Background(), tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Zero(t, count)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Zero(t, count)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				assert.Zero(t, count)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantCount, count)
		})
	}
}

func TestService_One(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}

	cases := map[string]struct {
		issueIDOrKey string
		opts         []*option.APIParamOption

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantID                int
	}{
		"success-by-key": {
			issueIDOrKey: "PRJ-1",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/PRJ-1", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Issue.SingleJSON), nil
			},
			wantID: 1,
		},
		"success-by-id": {
			issueIDOrKey: "1",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/1", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Issue.SingleJSON), nil
			},
			wantID: 1,
		},
		"success-with-expand": {
			issueIDOrKey: "PRJ-1",
			opts:         []*option.APIParamOption{o.WithIssueExpand([]string{"childIssueSummary"})},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/PRJ-1", spath)
				assert.Equal(t, []string{"childIssueSummary"}, query[option.ParamExpand.Value()])
				return mock.NewResponse(fixture.Issue.SingleJSON), nil
			},
			wantID: 1,
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-issueIDOrKey-zero": {
			issueIDOrKey:          "0",
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-expand-invalid": {
			issueIDOrKey:          "PRJ-1",
			opts:                  []*option.APIParamOption{o.WithIssueExpand([]string{""})},
			wantValidationTargets: []string{"expand[]"},
		},
		"error-validation-issueIDOrKey-and-expand": {
			issueIDOrKey:          "",
			opts:                  []*option.APIParamOption{o.WithIssueExpand([]string{""})},
			wantValidationTargets: []string{"issueIDOrKey", "expand[]"},
		},
		"error-option-invalid-type": {
			issueIDOrKey: "PRJ-1",
			opts:         []*option.APIParamOption{o.WithKeyword("foo")},
			assertError:  mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			issueIDOrKey: "PRJ-1",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			issueIDOrKey: "PRJ-1",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockGetFn != nil {
				method.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
					return tc.mockGetFn(t, ctx, spath, query)
				}
			}
			s := issue.NewService(method)
			got, err := s.One(context.Background(), tc.issueIDOrKey, tc.opts...)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tc.wantID, got.ID)
		})
	}
}

func TestService_Create(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}

	cases := map[string]struct {
		projectID   int
		summary     string
		issueTypeID int
		priorityID  int
		opts        []*option.APIParamOption

		mockPostFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
		wantID                 int
	}{
		"success-required-only": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "issues", spath)
				assert.Equal(t, url.Values{
					"projectId":   {"10"},
					"summary":     {"New issue"},
					"issueTypeId": {"2"},
					"priorityId":  {"3"},
				}, form)
				return mock.NewCreatedResponse(fixture.Issue.SingleJSON), nil
			},
			wantID: 1,
		},
		"success-with-options": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			opts: []*option.APIParamOption{
				o.WithDescription("some description"),
				o.WithAssigneeID(5),
			},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"issueTypeId": {"2"},
					"priorityId":  {"3"},
					"projectId":   {"10"},
					"summary":     {"New issue"},
					"description": {"some description"},
					"assigneeId":  {"5"},
				}, form)
				return mock.NewCreatedResponse(fixture.Issue.SingleJSON), nil
			},
			wantID: 1,
		},
		"success-with-schedule-and-attachments": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			opts: []*option.APIParamOption{
				o.WithStartDate("2025-01-01"),
				o.WithDueDate("2025-01-31"),
				o.WithEstimatedHours(1.5),
				o.WithActualHours(2),
				o.WithParentIssueID(7),
				o.WithAttachmentIDs([]int{3, 4}),
			},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"issueTypeId":    {"2"},
					"priorityId":     {"3"},
					"projectId":      {"10"},
					"summary":        {"New issue"},
					"startDate":      {"2025-01-01"},
					"dueDate":        {"2025-01-31"},
					"estimatedHours": {"1.5"},
					"actualHours":    {"2"},
					"parentIssueId":  {"7"},
					"attachmentId[]": {"3", "4"},
				}, form)
				return mock.NewCreatedResponse(fixture.Issue.SingleJSON), nil
			},
			wantID: 1,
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
			wantValidationTargets: []string{"issueTypeId"},
		},
		"error-validation-priorityID-zero": {
			projectID:             10,
			summary:               "New issue",
			issueTypeID:           2,
			priorityID:            0,
			wantValidationTargets: []string{"priorityId"},
		},
		"error-validation-all": {
			projectID:             0,
			summary:               "",
			issueTypeID:           0,
			priorityID:            0,
			wantValidationTargets: []string{"projectID", "summary", "issueTypeId", "priorityId"},
		},

		"error-nil-option-with-valid-values": {
			projectID:              10,
			summary:                "New issue",
			issueTypeID:            2,
			priorityID:             3,
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			projectID:              0,
			summary:                "",
			issueTypeID:            0,
			priorityID:             0,
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type-with-valid-values": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			opts:        []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-invalid-type-with-invalid-values": {
			projectID:   0,
			summary:     "",
			issueTypeID: 0,
			priorityID:  0,
			opts:        []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			projectID:   10,
			summary:     "New issue",
			issueTypeID: 2,
			priorityID:  3,
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockPostFn != nil {
				method.Post = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockPostFn(t, ctx, spath, form)
				}
			}
			s := issue.NewService(method)
			got, err := s.Create(context.Background(), tc.projectID, tc.summary, tc.issueTypeID, tc.priorityID, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Nil(t, got)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tc.wantID, got.ID)
		})
	}
}

func TestService_Update(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}

	cases := map[string]struct {
		issueIDOrKey string
		option       *option.APIParamOption
		opts         []*option.APIParamOption

		mockPatchFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
		wantID                 int
	}{
		"success-summary": {
			issueIDOrKey: "PRJ-1",
			option:       o.WithSummary("Updated summary"),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/PRJ-1", spath)
				assert.Equal(t, url.Values{
					"summary": {"Updated summary"},
				}, form)
				return mock.NewResponse(fixture.Issue.SingleJSON), nil
			},
			wantID: 1,
		},
		"success-with-extra-options": {
			issueIDOrKey: "PRJ-1",
			option:       o.WithSummary("Updated summary"),
			opts: []*option.APIParamOption{
				o.WithStatusID(2),
				o.WithResolutionID(1),
				o.WithAssigneeID(5),
			},
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/PRJ-1", spath)
				assert.Equal(t, url.Values{
					"summary":      {"Updated summary"},
					"statusId":     {"2"},
					"resolutionId": {"1"},
					"assigneeId":   {"5"},
				}, form)
				return mock.NewResponse(fixture.Issue.SingleJSON), nil
			},
			wantID: 1,
		},
		"success-with-comment-and-attachments": {
			issueIDOrKey: "PRJ-1",
			option:       o.WithComment("fixed"),
			opts:         []*option.APIParamOption{o.WithAttachmentIDs([]int{3, 4})},
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"comment":        {"fixed"},
					"attachmentId[]": {"3", "4"},
				}, form)
				return mock.NewResponse(fixture.Issue.SingleJSON), nil
			},
			wantID: 1,
		},
		"success-by-numeric-id": {
			issueIDOrKey: "1",
			option:       o.WithDescription("updated desc"),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/1", spath)
				assert.Equal(t, url.Values{
					"description": {"updated desc"},
				}, form)
				return mock.NewResponse(fixture.Issue.SingleJSON), nil
			},
			wantID: 1,
		},

		"error-validation-issueIDOrKey-empty": {
			issueIDOrKey:          "",
			option:                o.WithSummary("x"),
			wantValidationTargets: []string{"issueIDOrKey"},
		},
		"error-validation-issueIDOrKey-zero": {
			issueIDOrKey:          "0",
			option:                o.WithSummary("x"),
			wantValidationTargets: []string{"issueIDOrKey"},
		},

		"error-validation-fixed-option": {
			issueIDOrKey:          "PRJ-1",
			option:                o.WithAssigneeID(0),
			wantValidationTargets: []string{"assigneeId"},
		},

		"error-validation-all": {
			issueIDOrKey:          "",
			option:                o.WithAssigneeID(0),
			wantValidationTargets: []string{"issueIDOrKey", "assigneeId"},
		},

		"error-nil-option-with-valid-values": {
			issueIDOrKey:           "PRJ-1",
			option:                 o.WithSummary("x"),
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			issueIDOrKey:           "",
			option:                 o.WithSummary(""),
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type": {
			issueIDOrKey: "PRJ-1",
			option:       mock.NewInvalidTypeOption(),
			assertError:  mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			issueIDOrKey: "PRJ-1",
			option:       o.WithSummary("x"),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			issueIDOrKey: "PRJ-1",
			option:       o.WithSummary("x"),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
			option:       o.WithSummary("x"),
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockPatchFn != nil {
				method.Patch = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockPatchFn(t, ctx, spath, form)
				}
			}
			s := issue.NewService(method)
			got, err := s.Update(context.Background(), tc.issueIDOrKey, tc.option, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Nil(t, got)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tc.wantID, got.ID)
		})
	}
}

func TestService_Delete(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		issueIDOrKey string

		mockDeleteFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantID                int
	}{
		"success-by-key": {
			issueIDOrKey: "PRJ-1",
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/PRJ-1", spath)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.Issue.SingleJSON), nil
			},
			wantID: 1,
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
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			issueIDOrKey: "PRJ-1",
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockDeleteFn != nil {
				method.Delete = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
					return tc.mockDeleteFn(t, ctx, spath, form)
				}
			}
			s := issue.NewService(method)
			got, err := s.Delete(context.Background(), tc.issueIDOrKey)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tc.wantID, got.ID)
		})
	}
}

func TestService_Delete_pathTraversal(t *testing.T) {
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

			// mock.NewMethod fails the test if any request is sent.
			s := issue.NewService(mock.NewMethod(t))
			got, err := s.Delete(context.Background(), tc.issueIDOrKey)

			assert.Nil(t, got)
			var ves validation.Errors
			if assert.ErrorAs(t, err, &ves) && assert.Len(t, ves, 1) {
				assert.Equal(t, "issueIDOrKey", ves[0].Target())
				assert.Contains(t, ves[0].Message(), "invalid issueIDOrKey")
			}
		})
	}
}

func TestService_Participants(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		issueIDOrKey string

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantIDs               []int
	}{
		"success-by-key": {
			issueIDOrKey: "PRJ-1",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/PRJ-1/participants", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.User.ListJSON), nil
			},
			wantIDs: []int{1, 2, 3, 4},
		},
		"success-by-id": {
			issueIDOrKey: "1",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/1/participants", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.User.ListJSON), nil
			},
			wantIDs: []int{1, 2, 3, 4},
		},
		"success-empty-list": {
			issueIDOrKey: "PRJ-1",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/PRJ-1/participants", spath)
				assert.Empty(t, query)
				return mock.NewResponse(`[]`), nil
			},
			wantIDs: []int{},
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
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			issueIDOrKey: "PRJ-1",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			method := mock.NewMethod(t)
			if tc.mockGetFn != nil {
				method.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
					return tc.mockGetFn(t, ctx, spath, query)
				}
			}
			s := issue.NewService(method)
			got, err := s.Participants(context.Background(), tc.issueIDOrKey)

			if len(tc.wantValidationTargets) > 0 {
				assert.Nil(t, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				require.Error(t, err)
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Len(t, got, len(tc.wantIDs))
			for i := range got {
				assert.Equal(t, tc.wantIDs[i], got[i].ID)
			}
		})
	}
}
