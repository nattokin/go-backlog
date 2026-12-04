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

func TestUserActivityService_List(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		userID int
		opts   []*option.APIParamOption

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
	}{
		"success-no-option": {
			userID: 1234,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "users/1234/activities", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
		},
		"success-withActivityTypeIDs": {
			userID: 1234,
			opts:   []*option.APIParamOption{o.WithActivityTypeIDs([]int{1})},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"activityTypeId[]": {"1"},
				}, query)
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
		},
		"success-withMinID": {
			userID: 1234,
			opts:   []*option.APIParamOption{o.WithMinID(1)},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"minId": {"1"},
				}, query)
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
		},
		"success-withMaxID": {
			userID: 1234,
			opts:   []*option.APIParamOption{o.WithMaxID(1)},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"maxId": {"1"},
				}, query)
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
		},
		"success-withCount": {
			userID: 1234,
			opts:   []*option.APIParamOption{o.WithCount(1)},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"count": {"1"},
				}, query)
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
		},
		"success-withOrder": {
			userID: 1234,
			opts:   []*option.APIParamOption{o.WithOrder("asc")},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"order": {"asc"},
				}, query)
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
		},
		"success-multiple-options": {
			userID: 1234,
			opts: []*option.APIParamOption{
				o.WithActivityTypeIDs([]int{1, 2}),
				o.WithMinID(1),
				o.WithMaxID(26),
				o.WithCount(20),
				o.WithOrder("asc"),
			},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"activityTypeId[]": {"1", "2"},
					"minId":            {"1"},
					"maxId":            {"26"},
					"count":            {"20"},
					"order":            {"asc"},
				}, query)
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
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
			userID:                1234,
			opts:                  []*option.APIParamOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-all": {
			userID:                0,
			opts:                  []*option.APIParamOption{o.WithCount(0)},
			wantValidationTargets: []string{"userID", "count"},
		},

		"error-nil-option-with-valid-values": {
			userID:                 1234,
			opts:                   []*option.APIParamOption{o.WithCount(10), nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			userID:                 0,
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type-with-valid-values": {
			userID:      1234,
			opts:        []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-invalid-type-with-invalid-values": {
			userID:      0,
			opts:        []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError: mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-option-set-failed": {
			userID:      1234,
			opts:        []*option.APIParamOption{mock.NewFailingSetOption(option.ParamCount)},
			assertError: mock.ErrorIs(mock.ErrSetFailed),
		},
		"error-client-network": {
			userID: 1234,
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			userID: 1234,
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
			s := user.NewActivityService(method)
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
			require.NotNil(t, got)
		})
	}
}
