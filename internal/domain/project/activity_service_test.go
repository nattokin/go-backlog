package project_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nattokin/go-backlog/internal/domain/project"
	"github.com/nattokin/go-backlog/internal/option"
	"github.com/nattokin/go-backlog/internal/testutil/fixture"
	"github.com/nattokin/go-backlog/internal/testutil/mock"
	"github.com/nattokin/go-backlog/internal/validation"
)

func TestActivityService_List(t *testing.T) {
	o := &option.OptionService{}

	cases := map[string]struct {
		projectIDOrKey string
		opts           []*option.APIParamOption

		mockGetFn func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error)

		assertError            assert.ErrorAssertionFunc
		wantValidationTargets  []string
		wantInvalidOptionError bool
	}{
		"success-no-option": {
			projectIDOrKey: "TEST",
			opts:           []*option.APIParamOption{},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, "projects/TEST/activities", spath)
				assert.Empty(t, query)
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
		},
		"success-withActivityTypeIDs": {
			projectIDOrKey: "TEST",
			opts: []*option.APIParamOption{
				o.WithActivityTypeIDs([]int{1}),
			},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"activityTypeId[]": {"1"},
				}, query)
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
		},
		"success-withMinID": {
			projectIDOrKey: "TEST",
			opts: []*option.APIParamOption{
				o.WithMinID(1),
			},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"minId": {"1"},
				}, query)
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
		},
		"success-withMaxID": {
			projectIDOrKey: "TEST",
			opts: []*option.APIParamOption{
				o.WithMaxID(1),
			},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"maxId": {"1"},
				}, query)
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
		},
		"success-withCount": {
			projectIDOrKey: "TEST",
			opts: []*option.APIParamOption{
				o.WithCount(1),
			},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"count": {"1"},
				}, query)
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
		},
		"success-withOrder": {
			projectIDOrKey: "TEST",
			opts: []*option.APIParamOption{
				o.WithOrder("asc"),
			},
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				assert.Equal(t, url.Values{
					"order": {"asc"},
				}, query)
				return mock.NewResponse(fixture.Activity.ListJSON), nil
			},
		},
		"success-multiple-options": {
			projectIDOrKey: "TEST",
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

		"error-validation-projectIDOrKey-empty": {
			projectIDOrKey:        "",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-projectIDOrKey-zero": {
			projectIDOrKey:        "0",
			wantValidationTargets: []string{"projectIDOrKey"},
		},
		"error-validation-opt-single": {
			projectIDOrKey:        "TEST",
			opts:                  []*option.APIParamOption{o.WithCount(0)},
			wantValidationTargets: []string{"count"},
		},
		"error-validation-all": {
			projectIDOrKey:        "",
			opts:                  []*option.APIParamOption{o.WithCount(0)},
			wantValidationTargets: []string{"projectIDOrKey", "count"},
		},

		"error-nil-option-with-valid-values": {
			projectIDOrKey:         "TEST",
			opts:                   []*option.APIParamOption{o.WithCount(10), nil},
			wantInvalidOptionError: true,
		},
		"error-nil-option-with-invalid-values": {
			projectIDOrKey:         "",
			opts:                   []*option.APIParamOption{nil},
			wantInvalidOptionError: true,
		},

		"error-option-invalid-type-with-valid-values": {
			projectIDOrKey: "TEST",
			opts:           []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},
		"error-option-invalid-type-with-invalid-values": {
			projectIDOrKey: "",
			opts:           []*option.APIParamOption{mock.NewInvalidTypeOption()},
			assertError:    mock.ErrorAs[*option.InvalidOptionKeyError](),
		},

		"error-option-set-failed": {
			projectIDOrKey: "TEST",
			opts:           []*option.APIParamOption{mock.NewFailingSetOption(option.ParamCount)},
			assertError:    mock.ErrorIs(mock.ErrSetFailed),
		},
		"error-client-network": {
			projectIDOrKey: "TEST",
			mockGetFn: func(t *testing.T, ctx context.Context, spath string, query url.Values) (*http.Response, error) {
				return nil, mock.ErrNetwork
			},
			assertError: mock.ErrorIs(mock.ErrNetwork),
		},
		"error-response-invalid-json": {
			projectIDOrKey: "TEST",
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
			s := project.NewActivityService(method)
			got, err := s.List(context.Background(), tc.projectIDOrKey, tc.opts...)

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
