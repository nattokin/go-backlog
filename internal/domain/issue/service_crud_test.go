package issue_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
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

func TestService_One(t *testing.T) {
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
				assert.Error(t, err)
				assert.Nil(t, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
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
				assert.Error(t, err)
				assert.Nil(t, got)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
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
				assert.Error(t, err)
				assert.Nil(t, got)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Nil(t, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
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
				assert.Error(t, err)
				assert.Nil(t, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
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
