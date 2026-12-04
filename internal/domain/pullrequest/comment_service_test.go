package pullrequest_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/domain/pullrequest"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestCommentService_List(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		prNumber           int
		opts               []*option.APIParamOption

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
		wantIDs                []int
	}{
		"success-no-options": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo",
			prNumber:           1,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/PRJ/git/repositories/repo/pullRequests/1/comments", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Comment.ListJSON), nil
			},
			wantIDs: []int{1, 2},
		},
		"success-with-count-and-order": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo",
			prNumber:           1,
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
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo",
			prNumber:           1,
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

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "",
			prNumber:              1,
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-repositoryIDOrName-zero": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "0",
			prNumber:              1,
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-prNumber-zero": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo",
			prNumber:              0,
			wantValidationTargets: []string{"prNumber"},
		},
		"error-validation-opt": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			opts:                  []*option.APIParamOption{mock.NewFailingCheckOption(option.ParamCount)},
			wantValidationTargets: []string{"test"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			prNumber:              0,
			opts:                  []*option.APIParamOption{mock.NewFailingCheckOption(option.ParamCount)},
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "prNumber", "test"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:         "PRJ",
			repositoryIDOrName:     "repo",
			prNumber:               1,
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:         "",
			repositoryIDOrName:     "",
			prNumber:               0,
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo",
			prNumber:           1,
			opts:               []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError:        mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo",
			prNumber:           1,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo",
			prNumber:           1,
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
			s := pullrequest.NewCommentService(method)
			got, err := s.List(context.Background(), tc.projectIDOrKey, tc.repositoryIDOrName, tc.prNumber, tc.opts...)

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
			assert.Len(t, got, len(tc.wantIDs))
			for i := range got {
				assert.Equal(t, tc.wantIDs[i], got[i].ID)
			}
		})
	}
}

func TestCommentService_Add(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		prNumber           int
		content            string
		opts               []*option.APIParamOption

		mockPostFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
		wantID                 int
	}{
		"success-required-only": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo",
			prNumber:           1,
			content:            "This is a comment.",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/PRJ/git/repositories/repo/pullRequests/1/comments", spath)
				assert.Equal(t, url.Values{
					"content": {"This is a comment."},
				}, form)
				return mock.NewCreatedResponse(fixture.Comment.SingleJSON), nil
			},
			wantID: 1,
		},
		"success-with-notifiedUserIDs": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo",
			prNumber:           1,
			content:            "Notifying users.",
			opts:               []*option.APIParamOption{o.WithNotifiedUserIDs([]int{5, 6})},
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"content":          {"Notifying users."},
					"notifiedUserId[]": {"5", "6"},
				}, form)
				return mock.NewCreatedResponse(fixture.Comment.SingleJSON), nil
			},
			wantID: 1,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			content:               "x",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "",
			prNumber:              1,
			content:               "x",
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-prNumber-zero": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo",
			prNumber:              0,
			content:               "x",
			wantValidationTargets: []string{"prNumber"},
		},
		"error-validation-content-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			content:               "",
			wantValidationTargets: []string{"content"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			prNumber:              0,
			content:               "",
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "prNumber", "content"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:         "PRJ",
			repositoryIDOrName:     "repo",
			prNumber:               1,
			content:                "x",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:         "",
			repositoryIDOrName:     "",
			prNumber:               0,
			content:                "",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo",
			prNumber:           1,
			content:            "x",
			opts:               []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError:        mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo",
			prNumber:           1,
			content:            "x",
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo",
			prNumber:           1,
			content:            "x",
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
			s := pullrequest.NewCommentService(method)
			got, err := s.Add(context.Background(), tc.projectIDOrKey, tc.repositoryIDOrName, tc.prNumber, tc.content, tc.opts...)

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

func TestCommentService_Count(t *testing.T) {
	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		prNumber           int

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantCount             int
	}{
		"success": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo",
			prNumber:           1,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/PRJ/git/repositories/repo/pullRequests/1/comments/count", spath)
				assert.Empty(t, query)
				return mock.NewResponse(`{"count":7}`), nil
			},
			wantCount: 7,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "",
			prNumber:              1,
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-repositoryIDOrName-zero": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "0",
			prNumber:              1,
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-prNumber-zero": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo",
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
			repositoryIDOrName: "repo",
			prNumber:           1,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo",
			prNumber:           1,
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
			s := pullrequest.NewCommentService(method)
			count, err := s.Count(context.Background(), tc.projectIDOrKey, tc.repositoryIDOrName, tc.prNumber)

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Zero(t, count)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				assert.Zero(t, count)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantCount, count)
		})
	}
}

func TestCommentService_Update(t *testing.T) {
	cases := map[string]struct {
		projectIDOrKey     string
		repositoryIDOrName string
		prNumber           int
		commentID          int
		content            string

		mockPatchFn func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error)

		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
		wantID                int
	}{
		"success": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo",
			prNumber:           1,
			commentID:          42,
			content:            "Updated content.",
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/PRJ/git/repositories/repo/pullRequests/1/comments/42", spath)
				assert.Equal(t, url.Values{
					"content": {"Updated content."},
				}, form)
				return mock.NewResponse(fixture.Comment.SingleJSON), nil
			},
			wantID: 1,
		},

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			commentID:             1,
			content:               "x",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-repositoryIDOrName-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "",
			prNumber:              1,
			commentID:             1,
			content:               "x",
			wantValidationTargets: []string{"repositoryIDOrName"},
		},
		"error-validation-prNumber-zero": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo",
			prNumber:              0,
			commentID:             1,
			content:               "x",
			wantValidationTargets: []string{"prNumber"},
		},
		"error-validation-commentID-zero": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			commentID:             0,
			content:               "x",
			wantValidationTargets: []string{"commentID"},
		},
		"error-validation-content-empty": {
			projectIDOrKey:        "PRJ",
			repositoryIDOrName:    "repo",
			prNumber:              1,
			commentID:             1,
			content:               "",
			wantValidationTargets: []string{"content"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			repositoryIDOrName:    "",
			prNumber:              0,
			commentID:             0,
			content:               "",
			wantValidationTargets: []string{"projectIDOrKey", "repositoryIDOrName", "prNumber", "commentID", "content"},
		},

		"error-client-network": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo",
			prNumber:           1,
			commentID:          42,
			content:            "x",
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey:     "PRJ",
			repositoryIDOrName: "repo",
			prNumber:           1,
			commentID:          42,
			content:            "x",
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
			s := pullrequest.NewCommentService(method)
			got, err := s.Update(context.Background(), tc.projectIDOrKey, tc.repositoryIDOrName, tc.prNumber, tc.commentID, tc.content)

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
