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

		mockGetFn func(ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationErrCount int
		wantInvalidOptionError bool
		wantIDs                []int
	}{
		"success-no-options": {
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues", spath)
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
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues", spath)
				assert.Equal(t, []string{"1"}, query["projectId[]"])
				assert.Equal(t, []string{"2"}, query["issueTypeId[]"])
				assert.Equal(t, []string{"3"}, query["categoryId[]"])
				assert.Equal(t, []string{"4"}, query["versionId[]"])
				assert.Equal(t, []string{"5"}, query["milestoneId[]"])
				assert.Equal(t, []string{"1"}, query["statusId[]"])
				assert.Equal(t, []string{"2"}, query["priorityId[]"])
				assert.Equal(t, []string{"10"}, query["assigneeId[]"])
				assert.Equal(t, []string{"11"}, query["createdUserId[]"])
				assert.Equal(t, []string{"1"}, query["resolutionId[]"])
				assert.Equal(t, "0", query.Get("parentChild"))
				assert.Equal(t, "true", query.Get("attachment"))
				assert.Equal(t, "true", query.Get("sharedFile"))
				assert.Equal(t, "2024-01-01", query.Get("createdSince"))
				assert.Equal(t, "2024-12-31", query.Get("createdUntil"))
				assert.Equal(t, "2024-02-01", query.Get("updatedSince"))
				assert.Equal(t, "2024-11-30", query.Get("updatedUntil"))
				assert.Equal(t, "2024-03-01", query.Get("startDateSince"))
				assert.Equal(t, "2024-10-31", query.Get("startDateUntil"))
				assert.Equal(t, "2024-04-01", query.Get("dueDateSince"))
				assert.Equal(t, "2024-09-30", query.Get("dueDateUntil"))
				assert.Equal(t, "false", query.Get("hasDueDate"))
				assert.Equal(t, []string{"100"}, query["id[]"])
				assert.Equal(t, []string{"200"}, query["parentIssueId[]"])
				assert.Equal(t, "test", query.Get("keyword"))
				assert.Equal(t, "created", query.Get("sort"))
				assert.Equal(t, "asc", query.Get("order"))
				assert.Equal(t, []string{"childIssueSummary"}, query["expand[]"])
				assert.Equal(t, "10", query.Get("offset"))
				assert.Equal(t, "50", query.Get("count"))
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			wantIDs: []int{1, 2},
		},
		"success-with-projectIDs": {
			opts: []*option.APIParamOption{o.WithProjectIDs([]int{10, 20})},
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues", spath)
				assert.Equal(t, []string{"10", "20"}, query["projectId[]"])
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			wantIDs: []int{1, 2},
		},
		"success-with-keyword": {
			opts: []*option.APIParamOption{o.WithKeyword("bug")},
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues", spath)
				assert.Equal(t, "bug", query.Get("keyword"))
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			wantIDs: []int{1, 2},
		},
		"success-with-sort-and-order": {
			opts: []*option.APIParamOption{
				o.WithIssueSort("created"),
				o.WithOrder("asc"),
			},
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues", spath)
				assert.Equal(t, "created", query.Get("sort"))
				assert.Equal(t, "asc", query.Get("order"))
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			wantIDs: []int{1, 2},
		},
		"success-with-count-and-offset": {
			opts: []*option.APIParamOption{
				o.WithCount(50),
				o.WithOffset(100),
			},
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues", spath)
				assert.Equal(t, "50", query.Get("count"))
				assert.Equal(t, "100", query.Get("offset"))
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			wantIDs: []int{1, 2},
		},
		"success-with-date-filters": {
			opts: []*option.APIParamOption{
				o.WithCreatedSince("2024-01-01"),
				o.WithCreatedUntil("2024-12-31"),
			},
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues", spath)
				assert.Equal(t, "2024-01-01", query.Get("createdSince"))
				assert.Equal(t, "2024-12-31", query.Get("createdUntil"))
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			wantIDs: []int{1, 2},
		},
		"success-with-parentChild": {
			opts: []*option.APIParamOption{o.WithParentChild(1)},
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues", spath)
				assert.Equal(t, "1", query.Get("parentChild"))
				return mock.NewResponse(fixture.Issue.ListJSON), nil
			},
			wantIDs: []int{1, 2},
		},

		"error-validation-opt-invalid-projectID": {
			opts:                   []*option.APIParamOption{o.WithProjectIDs([]int{0})},
			wantValidationErrCount: 1,
		},
		"error-validation-opt-invalid-sort": {
			opts:                   []*option.APIParamOption{o.WithIssueSort("")},
			wantValidationErrCount: 1,
		},
		"error-validation-opt-invalid-parentChild": {
			opts:                   []*option.APIParamOption{o.WithParentChild(-1)},
			wantValidationErrCount: 1,
		},
		"error-validation-opt-invalid-count": {
			opts:                   []*option.APIParamOption{o.WithCount(0)},
			wantValidationErrCount: 1,
		},
		"error-validation-opt-invalid-offset": {
			opts:                   []*option.APIParamOption{o.WithOffset(-1)},
			wantValidationErrCount: 1,
		},
		"error-validation-opt-multiple": {
			opts:                   []*option.APIParamOption{o.WithProjectIDs([]int{0}), o.WithCount(0)},
			wantValidationErrCount: 2,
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
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			mockGetFn: func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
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
				method.Get = tc.mockGetFn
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

			if tc.wantValidationErrCount > 0 {
				assert.Error(t, err)
				assert.Nil(t, issues)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Len(t, ves, tc.wantValidationErrCount)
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
			assert.Equal(t, "2", query.Get("count"))
			switch n {
			case 1:
				assert.Equal(t, "0", query.Get("offset"))
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewBufferString(fixture.Issue.ListJSON)),
				}, nil
			case 2:
				assert.Equal(t, "2", query.Get("offset"))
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
			assert.Equal(t, []string{"1"}, query["projectId[]"])
			assert.Equal(t, []string{"2"}, query["issueTypeId[]"])
			assert.Equal(t, []string{"3"}, query["categoryId[]"])
			assert.Equal(t, []string{"4"}, query["versionId[]"])
			assert.Equal(t, []string{"5"}, query["milestoneId[]"])
			assert.Equal(t, []string{"1"}, query["statusId[]"])
			assert.Equal(t, []string{"2"}, query["priorityId[]"])
			assert.Equal(t, []string{"10"}, query["assigneeId[]"])
			assert.Equal(t, []string{"11"}, query["createdUserId[]"])
			assert.Equal(t, []string{"1"}, query["resolutionId[]"])
			assert.Equal(t, "0", query.Get("parentChild"))
			assert.Equal(t, "true", query.Get("attachment"))
			assert.Equal(t, "true", query.Get("sharedFile"))
			assert.Equal(t, "2024-01-01", query.Get("createdSince"))
			assert.Equal(t, "2024-12-31", query.Get("createdUntil"))
			assert.Equal(t, "2024-02-01", query.Get("updatedSince"))
			assert.Equal(t, "2024-11-30", query.Get("updatedUntil"))
			assert.Equal(t, "2024-03-01", query.Get("startDateSince"))
			assert.Equal(t, "2024-10-31", query.Get("startDateUntil"))
			assert.Equal(t, "2024-04-01", query.Get("dueDateSince"))
			assert.Equal(t, "2024-09-30", query.Get("dueDateUntil"))
			assert.Equal(t, "false", query.Get("hasDueDate"))
			assert.Equal(t, []string{"100"}, query["id[]"])
			assert.Equal(t, []string{"200"}, query["parentIssueId[]"])
			assert.Equal(t, "test", query.Get("keyword"))
			assert.Equal(t, "created", query.Get("sort"))
			assert.Equal(t, "asc", query.Get("order"))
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
		assert.ErrorAs(t, err, &ves)
	})

	t.Run("error-validation-all", func(t *testing.T) {
		t.Parallel()

		o := &option.OptionService{}
		s := issue.NewService(mock.NewMethod(t))
		_, err := s.All(ctx, 0, o.WithProjectIDs([]int{0}))
		require.Error(t, err)
		var ves validation.Errors
		require.ErrorAs(t, err, &ves)
		assert.Len(t, ves, 2)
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
