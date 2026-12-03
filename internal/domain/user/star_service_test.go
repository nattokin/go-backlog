package user_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/domain/user"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestUserStarService_List(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		userID int
		opts   []*option.APIParamOption

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
		wantLen                int
	}{
		"success-no-options": {
			userID: 1,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "users/1/stars", spath)
				assert.Empty(t, query)
				return mock.NewResponse(`[{"id":10},{"id":20}]`), nil
			},
			wantLen: 2,
		},
		"success-with-count": {
			userID: 2,
			opts:   []*option.APIParamOption{o.WithCount(5)},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"count": {"5"},
				}, query)
				return mock.NewResponse(`[{"id":1}]`), nil
			},
			wantLen: 1,
		},

		"error-validation-userID-zero": {
			userID:                0,
			wantValidationTargets: []string{"userID"},
		},
		"error-validation-userID-negative": {
			userID:                -1,
			wantValidationTargets: []string{"userID"},
		},
		"error-validation-opt-single": {
			userID:                1,
			opts:                  []*option.APIParamOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-all": {
			userID:                0,
			opts:                  []*option.APIParamOption{o.WithCount(0)},
			wantValidationTargets: []string{"userID", "count"},
		},

		"error-nil-option-with-valid-values": {
			userID:                 1,
			opts:                   []*option.APIParamOption{o.WithCount(5), nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			userID:                 0,
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type": {
			userID:      1,
			opts:        []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			userID: 1,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-json-decode": {
			userID: 1,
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
			s := user.NewStarService(method)
			got, err := s.List(context.Background(), tc.userID, tc.opts...)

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
			assert.Len(t, got, tc.wantLen)
		})
	}
}

func TestUserStarService_Count(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		userID int
		opts   []*option.APIParamOption

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
		wantCount              int
	}{
		"success": {
			userID: 1,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "users/1/stars/count", spath)
				assert.Empty(t, query)
				return mock.NewResponse(`{"count":42}`), nil
			},
			wantCount: 42,
		},
		"success-with-options": {
			userID: 1,
			opts: []*option.APIParamOption{
				o.WithSince("2024-01-01"),
				o.WithUntil("2024-12-31"),
			},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "users/1/stars/count", spath)
				assert.Equal(t, url.Values{
					"since": {"2024-01-01"},
					"until": {"2024-12-31"},
				}, query)
				return mock.NewResponse(`{"count":42}`), nil
			},
			wantCount: 42,
		},

		"error-validation-userID-zero": {
			userID:                0,
			wantValidationTargets: []string{"userID"},
		},
		"error-validation-userID-negative": {
			userID:                -1,
			wantValidationTargets: []string{"userID"},
		},
		"error-validation-opt-single": {
			userID:                1,
			opts:                  []*option.APIParamOption{o.WithSince("2024/01/01")},
			wantValidationTargets: []string{"since"},
		},
		"error-validation-all": {
			userID:                0,
			opts:                  []*option.APIParamOption{o.WithSince("2024/01/01"), o.WithUntil("20241231")},
			wantValidationTargets: []string{"userID", "since", "until"},
		},

		"error-nil-option-with-valid-values": {
			userID:                 1,
			opts:                   []*option.APIParamOption{o.WithSince("2024-01-01"), nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			userID:                 0,
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type": {
			userID:      1,
			opts:        []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-client-network": {
			userID: 1,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-json-decode": {
			userID: 1,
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
			s := user.NewStarService(method)
			got, err := s.Count(context.Background(), tc.userID, tc.opts...)

			if tc.wantInvalidOptionError {
				assert.Error(t, err)
				assert.Equal(t, 0, got)
				var target *option.InvalidOptionError
				assert.ErrorAs(t, err, &target)
				return
			}

			if len(tc.wantValidationTargets) > 0 {
				assert.Error(t, err)
				assert.Equal(t, 0, got)
				var ves validation.Errors
				if assert.ErrorAs(t, err, &ves) {
					assert.Equal(t, tc.wantValidationTargets, mock.ValidationTargets(ves))
				}
				return
			}

			if tc.assertError != nil {
				assert.Error(t, err)
				assert.Equal(t, 0, got)
				tc.assertError(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantCount, got)
		})
	}
}
