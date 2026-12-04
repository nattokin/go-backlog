package comment_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/shared/comment"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestService_ApplyListOptions(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}

	cases := map[string]struct {
		opts []*option.APIParamOption

		wantQuery             url.Values
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-no-options": {
			wantQuery: url.Values{},
		},
		"success-all-options": {
			opts: []*option.APIParamOption{
				o.WithMinID(10),
				o.WithMaxID(20),
				o.WithCount(30),
				o.WithOrder("desc"),
			},
			wantQuery: url.Values{
				"minId": {"10"},
				"maxId": {"20"},
				"count": {"30"},
				"order": {"desc"},
			},
		},
		"error-validation-count": {
			opts:                  []*option.APIParamOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-option-not-allowed": {
			opts:        []*option.APIParamOption{o.WithName("name")},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := comment.NewService(mock.NewMethod(t))
			query := url.Values{}
			err := s.ApplyListOptions(query, tc.opts...)

			if len(tc.wantValidationTargets) > 0 {
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantQuery, query)
		})
	}
}

func TestService_FetchList(t *testing.T) {
	t.Parallel()

	query := url.Values{"count": {"10"}}

	cases := map[string]struct {
		mockGetFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		wantFirstID int
		assertError assert.ErrorAssertionFunc
	}{
		"success": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, q url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/TEST-1/comments", spath)
				assert.Equal(t, query, q)
				return mock.NewResponse(fixture.Comment.ListJSON), nil
			},
			wantFirstID: 1,
		},
		"error-client-network": {
			mockGetFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			mockGetFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			mockGetFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := mock.NewMethod(t)
			m.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return tc.mockGetFn(t, ctx, spath, query)
			}
			s := comment.NewService(m)
			got, err := s.FetchList(context.Background(), "issues/TEST-1/comments", query)

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			require.NotEmpty(t, got)
			assert.Equal(t, tc.wantFirstID, got[0].ID)
		})
	}
}

func TestService_ApplyAddOptions(t *testing.T) {
	t.Parallel()

	o := &option.OptionService{}
	validTypes := []option.APIParamOptionType{option.ParamContent, option.ParamNotifiedUserIDs}

	cases := map[string]struct {
		content string
		opts    []*option.APIParamOption

		wantForm              url.Values
		assertError           assert.ErrorAssertionFunc
		wantValidationTargets []string
	}{
		"success-content-only": {
			content:  "comment",
			wantForm: url.Values{"content": {"comment"}},
		},
		"success-with-options": {
			content: "comment",
			opts:    []*option.APIParamOption{o.WithNotifiedUserIDs([]int{1, 2})},
			wantForm: url.Values{
				"content":          {"comment"},
				"notifiedUserId[]": {"1", "2"},
			},
		},
		"error-validation-content-empty": {
			content:               "",
			wantValidationTargets: []string{"content"},
		},
		"error-validation-all": {
			content:               "",
			opts:                  []*option.APIParamOption{o.WithNotifiedUserIDs([]int{0})},
			wantValidationTargets: []string{"content", "notifiedUserId"},
		},
		"error-option-not-allowed": {
			content:     "comment",
			opts:        []*option.APIParamOption{o.WithName("name")},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := comment.NewService(mock.NewMethod(t))
			form := url.Values{}
			err := s.ApplyAddOptions(form, validTypes, tc.content, tc.opts...)

			if len(tc.wantValidationTargets) > 0 {
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantForm, form)
		})
	}
}

func TestService_FetchAdd(t *testing.T) {
	t.Parallel()

	form := url.Values{"content": {"comment"}}

	cases := map[string]struct {
		mockPostFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		wantID      int
		assertError assert.ErrorAssertionFunc
	}{
		"success": {
			mockPostFn: func(t *testing.T, ctx context.Context, spath string, f url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/TEST-1/comments", spath)
				assert.Equal(t, form, f)
				return mock.NewResponse(fixture.Comment.SingleJSON), nil
			},
			wantID: 1,
		},
		"error-client-network": {
			mockPostFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			mockPostFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			mockPostFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := mock.NewMethod(t)
			m.Post = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return tc.mockPostFn(t, ctx, spath, form)
			}
			s := comment.NewService(m)
			got, err := s.FetchAdd(context.Background(), "issues/TEST-1/comments", form)

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantID, got.ID)
		})
	}
}

func TestService_Count(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		mockGetFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		wantCount   int
		assertError assert.ErrorAssertionFunc
	}{
		"success": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/TEST-1/comments/count", spath)
				assert.Nil(t, query)
				return mock.NewResponse(`{"count": 10}`), nil
			},
			wantCount: 10,
		},
		"error-client-network": {
			mockGetFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			mockGetFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			mockGetFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := mock.NewMethod(t)
			m.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return tc.mockGetFn(t, ctx, spath, query)
			}
			s := comment.NewService(m)
			got, err := s.Count(context.Background(), "issues/TEST-1/comments/count")

			if tc.assertError != nil {
				assert.Zero(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantCount, got)
		})
	}
}

func TestService_One(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		mockGetFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		wantID      int
		assertError assert.ErrorAssertionFunc
	}{
		"success": {
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/TEST-1/comments/1", spath)
				assert.Nil(t, query)
				return mock.NewResponse(fixture.Comment.SingleJSON), nil
			},
			wantID: 1,
		},
		"error-client-network": {
			mockGetFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			mockGetFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			mockGetFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := mock.NewMethod(t)
			m.Get = func(ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return tc.mockGetFn(t, ctx, spath, query)
			}
			s := comment.NewService(m)
			got, err := s.One(context.Background(), "issues/TEST-1/comments/1")

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantID, got.ID)
		})
	}
}

func TestService_ApplyUpdateOptions(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		content string

		wantForm   url.Values
		wantErrMsg string
	}{
		"success": {
			content:  "updated",
			wantForm: url.Values{"content": {"updated"}},
		},
		"error-validation-content-empty": {
			content:    "",
			wantErrMsg: "invalid content: must not be empty",
		},
		"error-validation-content-whitespace": {
			content:    " \t\n ",
			wantErrMsg: "invalid content: must not be empty",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := comment.NewService(mock.NewMethod(t))
			form := url.Values{}
			ve := s.ApplyUpdateOptions(form, tc.content)

			if tc.wantErrMsg != "" {
				if assert.NotNil(t, ve) {
					assert.Equal(t, "content", ve.Target())
					assert.Equal(t, tc.wantErrMsg, ve.Message())
				}
				assert.Empty(t, form)
				return
			}

			assert.Nil(t, ve)
			assert.Equal(t, tc.wantForm, form)
		})
	}
}

func TestService_FetchUpdate(t *testing.T) {
	t.Parallel()

	form := url.Values{"content": {"updated"}}

	cases := map[string]struct {
		mockPatchFn func(*testing.T, context.Context, string, url.Values) (*http.Response, error)

		wantID      int
		assertError assert.ErrorAssertionFunc
	}{
		"success": {
			mockPatchFn: func(t *testing.T, ctx context.Context, spath string, f url.Values) (*http.Response, error) {
				assert.Equal(t, "issues/TEST-1/comments/1", spath)
				assert.Equal(t, form, f)
				return mock.NewResponse(fixture.Comment.SingleJSON), nil
			},
			wantID: 1,
		},
		"error-client-network": {
			mockPatchFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-client-api-error": {
			mockPatchFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return nil, &client.APIResponseError{}
			},
			assertError: mock.ErrorAs[*client.APIResponseError](),
		},
		"error-response-invalid-json": {
			mockPatchFn: func(*testing.T, context.Context, string, url.Values) (*http.Response, error) {
				return mock.NewResponse(fixture.InvalidJSON), nil
			},
			assertError: mock.ErrorAs[*json.SyntaxError](),
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := mock.NewMethod(t)
			m.Patch = func(ctx context.Context, spath string, form url.Values) (*http.Response, error) {
				return tc.mockPatchFn(t, ctx, spath, form)
			}
			s := comment.NewService(m)
			got, err := s.FetchUpdate(context.Background(), "issues/TEST-1/comments/1", form)

			if tc.assertError != nil {
				assert.Nil(t, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantID, got.ID)
		})
	}
}
