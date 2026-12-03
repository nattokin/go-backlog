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

func TestService_Count(t *testing.T) {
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
				assert.Error(t, err)
				assert.Zero(t, count)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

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

func TestService_Participants(t *testing.T) {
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
