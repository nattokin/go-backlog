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

func TestCommentService_List(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}

	cases := map[string]struct {
		issueIDOrKey string
		opts         []*option.APIParamOption

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
		wantIDs                []int
	}{
		"success-no-options": {
			issueIDOrKey: "PRJ-1",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/PRJ-1/comments", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Comment.ListJSON), nil
			},
			wantIDs: []int{1, 2},
		},
		"success-by-numeric-id": {
			issueIDOrKey: "1",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/1/comments", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Comment.ListJSON), nil
			},
			wantIDs: []int{1, 2},
		},
		"success-with-count-and-order": {
			issueIDOrKey: "PRJ-1",
			opts: []*option.APIParamOption{
				o.WithCount(20),
				o.WithOrder("asc"),
			},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"count": {"20"},
					"order": {"asc"},
				}, query)
				return mock.NewResponse(fixture.Comment.ListJSON), nil
			},
			wantIDs: []int{1, 2},
		},
		"success-with-minID-maxID": {
			issueIDOrKey: "PRJ-1",
			opts: []*option.APIParamOption{
				o.WithMinID(10),
				o.WithMaxID(100),
			},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"minId": {"10"},
					"maxId": {"100"},
				}, query)
				return mock.NewResponse(fixture.Comment.ListJSON), nil
			},
			wantIDs: []int{1, 2},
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
			opts:                  []*option.APIParamOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			opts:                  []*option.APIParamOption{o.WithCount(0)},
			wantValidationTargets: []string{"issueIDOrKey", "count"},
		},

		"error-nil-option-with-valid-values": {
			issueIDOrKey:           "PRJ-1",
			opts:                   []*option.APIParamOption{o.WithCount(10), nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			issueIDOrKey:           "",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type": {
			issueIDOrKey: "PRJ-1",
			opts:         []*option.APIParamOption{mock.NewInvalidTypeOption()},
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
			s := issue.NewCommentService(method)
			got, err := s.List(context.Background(), tc.issueIDOrKey, tc.opts...)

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
			assert.Len(t, got, len(tc.wantIDs))
			for i := range got {
				assert.Equal(t, tc.wantIDs[i], got[i].ID)
			}
		})
	}
}

func TestCommentService_Add(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}

	cases := map[string]struct {
		issueIDOrKey string
		content      string
		opts         []*option.APIParamOption

		mockPostFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
		wantID                 int
	}{
		"success-required-only": {
			issueIDOrKey: "PRJ-1",
			content:      "This is a comment.",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/PRJ-1/comments", spath)
				assert.Equal(t, url.Values{
					"content": {"This is a comment."},
				}, form)
				return mock.NewCreatedResponse(fixture.Comment.SingleJSON), nil
			},
			wantID: 1,
		},
		"success-with-notifiedUserIDs": {
			issueIDOrKey: "PRJ-1",
			content:      "Notifying users.",
			opts:         []*option.APIParamOption{o.WithNotifiedUserIDs([]int{5, 6})},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"content":          {"Notifying users."},
					"notifiedUserId[]": {"5", "6"},
				}, form)
				return mock.NewCreatedResponse(fixture.Comment.SingleJSON), nil
			},
			wantID: 1,
		},
		"success-with-attachmentIDs": {
			issueIDOrKey: "PRJ-1",
			content:      "With attachments.",
			opts:         []*option.APIParamOption{o.WithAttachmentIDs([]int{7, 8})},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"content":        {"With attachments."},
					"attachmentId[]": {"7", "8"},
				}, form)
				return mock.NewCreatedResponse(fixture.Comment.SingleJSON), nil
			},
			wantID: 1,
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
			wantValidationTargets: []string{"issueIDOrKey", "content"},
		},

		"error-nil-option-with-valid-values": {
			issueIDOrKey:           "PRJ-1",
			content:                "x",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			issueIDOrKey:           "",
			content:                "",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type": {
			issueIDOrKey: "PRJ-1",
			content:      "x",
			opts:         []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError:  mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			issueIDOrKey: "PRJ-1",
			content:      "x",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			issueIDOrKey: "PRJ-1",
			content:      "x",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
			content:      "x",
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
			s := issue.NewCommentService(method)
			got, err := s.Add(context.Background(), tc.issueIDOrKey, tc.content, tc.opts...)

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

func TestCommentService_Count(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		issueIDOrKey string

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantCount             int
	}{
		"success": {
			issueIDOrKey: "PRJ-1",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/PRJ-1/comments/count", spath)
				assert.Empty(t, query)
				return mock.NewResponse(`{"count":7}`), nil
			},
			wantCount: 7,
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
			s := issue.NewCommentService(method)
			count, err := s.Count(context.Background(), tc.issueIDOrKey)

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

func TestCommentService_One(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		issueIDOrKey string
		commentID    int

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantID                int
	}{
		"success": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/PRJ-1/comments/42", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Comment.SingleJSON), nil
			},
			wantID: 1,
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
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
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
			s := issue.NewCommentService(method)
			got, err := s.One(context.Background(), tc.issueIDOrKey, tc.commentID)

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

func TestCommentService_Delete(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		issueIDOrKey string
		commentID    int

		mockDeleteFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantID                int
	}{
		"success": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/PRJ-1/comments/42", spath)
				assert.Empty(t, form)
				return mock.NewResponse(fixture.Comment.SingleJSON), nil
			},
			wantID: 1,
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
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			mockDeleteFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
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
			s := issue.NewCommentService(method)
			got, err := s.Delete(context.Background(), tc.issueIDOrKey, tc.commentID)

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

func TestCommentService_Update(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		issueIDOrKey string
		commentID    int
		content      string

		mockPatchFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantID                int
	}{
		"success": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			content:      "Updated content.",
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/PRJ-1/comments/42", spath)
				assert.Equal(t, url.Values{
					"content": {"Updated content."},
				}, form)
				return mock.NewResponse(fixture.Comment.SingleJSON), nil
			},
			wantID: 1,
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
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			content:      "x",
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			content:      "x",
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
			s := issue.NewCommentService(method)
			got, err := s.Update(context.Background(), tc.issueIDOrKey, tc.commentID, tc.content)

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

func TestCommentService_Notifications(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		issueIDOrKey string
		commentID    int

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantLen               int
	}{
		"success": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/PRJ-1/comments/42/notifications", spath)
				assert.Empty(t, query)
				return mock.NewResponse(`[{"id":1},{"id":2}]`), nil
			},
			wantLen: 2,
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
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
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
			s := issue.NewCommentService(method)
			got, err := s.Notifications(context.Background(), tc.issueIDOrKey, tc.commentID)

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
			assert.Len(t, got, tc.wantLen)
		})
	}
}

func TestCommentService_Notify(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		issueIDOrKey string
		commentID    int
		userIDs      []int

		mockPostFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantID                int
	}{
		"success": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			userIDs:      []int{5, 6},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/PRJ-1/comments/42/notifications", spath)
				assert.Equal(t, url.Values{
					"notifiedUserId[]": {"5", "6"},
				}, form)
				return mock.NewResponse(fixture.Comment.SingleJSON), nil
			},
			wantID: 1,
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
			wantValidationTargets: []string{"notifiedUserId"},
		},
		"error-validation-all": {
			issueIDOrKey:          "",
			commentID:             0,
			userIDs:               []int{0},
			wantValidationTargets: []string{"issueIDOrKey", "commentID", "notifiedUserId"},
		},

		"error-client-network": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			userIDs:      []int{5},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			userIDs:      []int{5},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			issueIDOrKey: "PRJ-1",
			commentID:    42,
			userIDs:      []int{5},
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
			s := issue.NewCommentService(method)
			got, err := s.Notify(context.Background(), tc.issueIDOrKey, tc.commentID, tc.userIDs)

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
