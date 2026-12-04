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
				assert.Error(t, err)
				assert.Nil(t, issues)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, issues)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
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
					Body:       io.NopCloser(bytes.NewBufferString(issueLastPageJSON)),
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
				Body:       io.NopCloser(bytes.NewBufferString(issueLastPageJSON)),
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
			require.Error(t, err)
			var target *client.APIResponseError
			assert.ErrorAs(t, err, &target)
			break
		}
	})

	t.Run("error-invalid-count", func(t *testing.T) {
		t.Parallel()

		s := issue.NewService(mock.NewMethod(t))
		_, err := s.All(ctx, 0)
		require.Error(t, err)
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
		require.Error(t, err)
		var ves validation.Errors
		require.ErrorAs(t, err, &ves)
		assert.Equal(t, []string{"count", "projectId"}, mock.ValidationTargets(ves))
	})

	t.Run("error-invalid-option", func(t *testing.T) {
		t.Parallel()

		s := issue.NewService(mock.NewMethod(t))
		_, err := s.All(ctx, 10, mock.NewInvalidTypeOption())
		require.Error(t, err)
		var target *option.InvalidOptionKeyError
		assert.ErrorAs(t, err, &target)
	})

	t.Run("error-offset-passed-to-all", func(t *testing.T) {
		t.Parallel()

		o := &option.OptionService{}
		s := issue.NewService(mock.NewMethod(t))
		_, err := s.All(ctx, 10, o.WithOffset(5))
		require.Error(t, err)
		var target *option.InvalidOptionKeyError
		assert.ErrorAs(t, err, &target)
	})

	t.Run("error-count-passed-to-all", func(t *testing.T) {
		t.Parallel()

		o := &option.OptionService{}
		s := issue.NewService(mock.NewMethod(t))
		_, err := s.All(ctx, 10, o.WithCount(50))
		require.Error(t, err)
		var target *option.InvalidOptionKeyError
		assert.ErrorAs(t, err, &target)
	})
}
